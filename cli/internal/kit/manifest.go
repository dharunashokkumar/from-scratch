package kit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"gopkg.in/yaml.v3"
)

// ManifestFile is the kit's machine-readable rename table.
const ManifestFile = "manifest.yaml"

// File modes in the manifest.
const (
	ModeCopy   = "copy"   // written on init, overwritten by update-kit
	ModeRender = "render" // placeholders substituted on init; never touched by update-kit
	ModeSeed   = "seed"   // written only when the target does not exist yet
)

// DefaultSettingsLocal is written to .claude/settings.local.json when the
// manifest names no after_init.settings_local.
var DefaultSettingsLocal = map[string]any{"enabledMcpjsonServers": []any{ServerKey}}

const defaultSettingsLocalPath = ".claude/settings.local.json"

// Manifest mirrors learner-kit/manifest.yaml.
type Manifest struct {
	Version          int               `yaml:"version"`
	KitVersion       string            `yaml:"kit_version"`
	DefaultWorkspace string            `yaml:"default_workspace"`
	Files            []FileRule        `yaml:"files"`
	Mkdirs           []string          `yaml:"mkdirs"`
	Skip             []string          `yaml:"skip"`
	Render           map[string]string `yaml:"render"` // placeholder -> description
	AfterInit        struct {
		SettingsLocal *struct {
			Path    string         `yaml:"path"`
			Content map[string]any `yaml:"content"`
		} `yaml:"settings_local"`
	} `yaml:"after_init"`
}

// FileRule is one row of manifest.files. Src ending in "/" is a tree.
type FileRule struct {
	Src  string `yaml:"src"`
	Dst  string `yaml:"dst"`
	Mode string `yaml:"mode"`
	Perm string `yaml:"perm"`
}

// LoadManifest reads manifest.yaml from the kit root. It returns nil, nil
// when the kit has none (legacy kit).
func LoadManifest(fsys fs.FS) (*Manifest, error) {
	b, err := fs.ReadFile(fsys, ManifestFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := yaml.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("kit %s: %w", ManifestFile, err)
	}
	if err := m.validate(); err != nil {
		return nil, fmt.Errorf("kit %s: %w", ManifestFile, err)
	}
	return &m, nil
}

// cleanRel validates a slash path relative to the kit or the workspace.
func cleanRel(p string) (string, error) {
	q := strings.TrimSuffix(p, "/")
	if q == "" || q == "." || !fs.ValidPath(q) || strings.Contains(q, `\`) {
		return "", fmt.Errorf("bad path %q (must be relative, without ..)", p)
	}
	return q, nil
}

func (m *Manifest) validate() error {
	if m.Version != 1 {
		return fmt.Errorf("unsupported manifest version %d (this CLI knows version 1)", m.Version)
	}
	if len(m.Files) == 0 {
		return errors.New("no files")
	}
	for i, f := range m.Files {
		if _, err := cleanRel(f.Src); err != nil {
			return fmt.Errorf("files[%d].src: %w", i, err)
		}
		if _, err := cleanRel(f.Dst); err != nil {
			return fmt.Errorf("files[%d].dst: %w", i, err)
		}
		switch f.Mode {
		case ModeCopy, ModeRender, ModeSeed:
		default:
			return fmt.Errorf("files[%d]: unknown mode %q (copy, render or seed)", i, f.Mode)
		}
		if f.Perm != "" {
			if _, err := parsePerm(f.Perm); err != nil {
				return fmt.Errorf("files[%d].perm: %w", i, err)
			}
		}
	}
	for _, d := range m.Mkdirs {
		if _, err := cleanRel(d); err != nil {
			return fmt.Errorf("mkdirs: %w", err)
		}
	}
	if sl := m.AfterInit.SettingsLocal; sl != nil && sl.Path != "" {
		if _, err := cleanRel(sl.Path); err != nil {
			return fmt.Errorf("after_init.settings_local.path: %w", err)
		}
	}
	return nil
}

func parsePerm(s string) (os.FileMode, error) {
	n, err := strconv.ParseUint(s, 8, 32)
	if err != nil || n > 0o777 {
		return 0, fmt.Errorf("bad permission %q (octal like 0600)", s)
	}
	return os.FileMode(n), nil
}

func (m *Manifest) settingsLocal() (string, map[string]any) {
	if sl := m.AfterInit.SettingsLocal; sl != nil {
		p := defaultSettingsLocalPath
		if sl.Path != "" {
			p, _ = cleanRel(sl.Path)
		}
		c := sl.Content
		if c == nil {
			c = DefaultSettingsLocal
		}
		return p, c
	}
	return defaultSettingsLocalPath, DefaultSettingsLocal
}

func (m *Manifest) skipped(src string) bool {
	for _, s := range m.Skip {
		s = strings.TrimSuffix(s, "/")
		if src == s || strings.HasPrefix(src, s+"/") {
			return true
		}
	}
	return false
}

// mfile is one planned workspace file.
type mfile struct {
	src, rel string // kit path, workspace path (slash)
	mode     string
	data     []byte
	perm     os.FileMode
}

// placeholder matches {{NAME}} (the kit's scheme; Go-template {{.X}} is
// handled separately for the built-in kit).
var placeholder = regexp.MustCompile(`\{\{\s*([A-Z][A-Z0-9_]*)\s*\}\}`)

// jsonEscape returns s as the inside of a JSON string literal.
func jsonEscape(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	out := strings.TrimSpace(buf.String())
	return out[1 : len(out)-1]
}

// values maps the manifest placeholders to their values. SERVER_URL is the
// MCP endpoint (manifest: "platform MCP endpoint").
func values(d TemplateData) map[string]string {
	return map[string]string{
		"SERVER_URL": d.MCPURL,
		"MCP_URL":    d.MCPURL,
		"BASE_URL":   d.ServerURL,
		"TOKEN":      d.Token,
	}
}

// render substitutes placeholders, JSON-escaping every value.
func render(name string, b []byte, d TemplateData) ([]byte, error) {
	if bytes.Contains(b, []byte("{{.")) {
		// Old Go-template scheme (built-in kit before the manifest).
		t, err := template.New(name).Option("missingkey=error").Parse(string(b))
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", name, err)
		}
		esc := TemplateData{ServerURL: jsonEscape(d.ServerURL), Token: jsonEscape(d.Token), MCPURL: jsonEscape(d.MCPURL)}
		var buf bytes.Buffer
		if err := t.Execute(&buf, esc); err != nil {
			return nil, fmt.Errorf("render %s: %w", name, err)
		}
		return buf.Bytes(), nil
	}
	vals := values(d)
	var bad []string
	out := placeholder.ReplaceAllFunc(b, func(m []byte) []byte {
		key := string(placeholder.FindSubmatch(m)[1])
		v, ok := vals[key]
		if !ok {
			bad = append(bad, key)
			return m
		}
		return []byte(jsonEscape(v))
	})
	if len(bad) > 0 {
		return nil, fmt.Errorf("render %s: unknown placeholder(s) %s (this CLI knows SERVER_URL, TOKEN, BASE_URL, MCP_URL)", name, strings.Join(bad, ", "))
	}
	return out, nil
}

// planManifest lists every workspace file the kit produces. With withRender
// false, render files are planned without content (update-kit never writes
// them, so it needs no token).
func planManifest(src *Source, m *Manifest, d TemplateData, withRender bool) (files []mfile, unlisted []string, err error) {
	covered := map[string]bool{}
	seen := map[string]string{}
	add := func(f mfile) error {
		if prev, ok := seen[f.rel]; ok {
			return fmt.Errorf("kit %s: %s and %s both write %s", ManifestFile, prev, f.src, f.rel)
		}
		seen[f.rel] = f.src
		files = append(files, f)
		return nil
	}
	for _, r := range m.Files {
		s, _ := cleanRel(r.Src)
		dst, _ := cleanRel(r.Dst)
		st, err := fs.Stat(src.FS, s)
		if err != nil {
			return nil, nil, fmt.Errorf("kit %s: %s: %w", ManifestFile, r.Src, err)
		}
		one := func(kp, rel string, d0 fs.DirEntry) error {
			covered[kp] = true
			if m.skipped(kp) {
				return nil
			}
			b, err := fs.ReadFile(src.FS, kp)
			if err != nil {
				return err
			}
			perm := os.FileMode(0o644)
			if info, err := d0.Info(); err == nil && info.Mode().Perm()&0o100 != 0 {
				perm = 0o755
			}
			if r.Perm != "" {
				perm, _ = parsePerm(r.Perm)
			}
			f := mfile{src: kp, rel: rel, mode: r.Mode, data: b, perm: perm}
			if r.Mode == ModeRender {
				if withRender {
					if f.data, err = render(kp, b, d); err != nil {
						return err
					}
					if strings.HasSuffix(rel, ".json") && !json.Valid(f.data) {
						return fmt.Errorf("%s did not render to valid JSON", kp)
					}
					if d.Token != "" && bytes.Contains(f.data, []byte(d.Token)) && r.Perm == "" {
						f.perm = 0o600
					}
				} else {
					f.data = nil
				}
			}
			if rel == ".mcp.json" {
				f.perm = 0o600 // always: it holds the token
			}
			return add(f)
		}
		if !st.IsDir() {
			if !st.Mode().IsRegular() {
				continue
			}
			if err := one(s, dst, fs.FileInfoToDirEntry(st)); err != nil {
				return nil, nil, err
			}
			continue
		}
		err = fs.WalkDir(src.FS, s, func(p string, de fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if de.IsDir() || !de.Type().IsRegular() || de.Name() == ".gitkeep" {
				covered[p] = true
				return nil
			}
			return one(p, path.Join(dst, strings.TrimPrefix(p, s+"/")), de)
		})
		if err != nil {
			return nil, nil, err
		}
	}
	// Files in the kit that no rule mentions (a likely kit bug).
	_ = fs.WalkDir(src.FS, ".", func(p string, de fs.DirEntry, err error) error {
		if err != nil || p == "." {
			return nil
		}
		if p == ManifestFile || m.skipped(p) {
			if de.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !de.IsDir() && de.Type().IsRegular() && !covered[p] && de.Name() != ".gitkeep" {
			unlisted = append(unlisted, p)
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	return files, unlisted, nil
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	return p
}

// writeRoot writes a file inside root with exactly perm (no symlink follow
// out of the workspace: os.Root confines every path).
func writeRoot(root *os.Root, rel string, data []byte, perm os.FileMode) error {
	name := filepath.FromSlash(rel)
	if d := filepath.Dir(name); d != "." {
		if err := root.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("replace %s: %w", rel, err)
	}
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(perm); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func existsRoot(root *os.Root, rel string) bool {
	_, err := root.Lstat(filepath.FromSlash(rel))
	return err == nil
}

// mergeGitignoreRoot adds kit lines and extras missing from the workspace
// .gitignore. It reports whether the file changed.
func mergeGitignoreRoot(root *os.Root, kitLines []byte, extra ...string) (bool, error) {
	cur, err := root.ReadFile(".gitignore")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	exists := err == nil
	have := map[string]bool{}
	for _, l := range strings.Split(string(cur), "\n") {
		have[strings.TrimSpace(l)] = true
	}
	var add []string
	for _, l := range append(strings.Split(string(kitLines), "\n"), extra...) {
		t := strings.TrimRight(l, " \t\r")
		key := strings.TrimSpace(t)
		if key == "" || have[key] {
			continue
		}
		// Comments are kept only when the file is new.
		if strings.HasPrefix(key, "#") && exists {
			continue
		}
		have[key] = true
		add = append(add, t)
	}
	if len(add) == 0 {
		return false, nil
	}
	out := string(cur)
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	out += strings.Join(add, "\n") + "\n"
	return true, writeRoot(root, ".gitignore", []byte(out), 0o644)
}

// writeSettingsLocal writes the local settings, merging into an existing
// file: list values gain the missing entries, other keys are set only when
// absent. Returns whether the file changed.
func writeSettingsLocal(root *os.Root, rel string, want map[string]any) (bool, error) {
	cur := map[string]any{}
	b, err := root.ReadFile(filepath.FromSlash(rel))
	switch {
	case err == nil:
		if err := json.Unmarshal(b, &cur); err != nil {
			return false, fmt.Errorf("%s is not valid JSON; fix or delete it: %w", rel, err)
		}
	case errors.Is(err, fs.ErrNotExist):
	default:
		return false, err
	}
	changed := b == nil
	for k, v := range want {
		wl, isList := v.([]any)
		cl, curIsList := cur[k].([]any)
		switch {
		case isList && curIsList:
			for _, x := range wl {
				found := false
				for _, y := range cl {
					if reflect.DeepEqual(x, y) {
						found = true
					}
				}
				if !found {
					cl = append(cl, x)
					changed = true
				}
			}
			cur[k] = cl
		case cur[k] == nil:
			cur[k] = v
			changed = true
		}
	}
	if !changed {
		return false, nil
	}
	out, err := json.MarshalIndent(cur, "", "  ")
	if err != nil {
		return false, err
	}
	return true, writeRoot(root, rel, append(out, '\n'), 0o644)
}

func initManifest(dir string, src *Source, m *Manifest, o Options) (*Result, error) {
	files, unlisted, err := planManifest(src, m, o.Data, true)
	if err != nil {
		return nil, err
	}
	slPath, slContent := m.settingsLocal()
	// Refuse before writing anything.
	if !o.Force {
		var clash []string
		for _, f := range files {
			if f.mode == ModeSeed || f.rel == ".gitignore" {
				continue
			}
			if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(f.rel))); err == nil {
				clash = append(clash, f.rel)
			}
		}
		if len(clash) > 0 {
			return nil, fmt.Errorf("%w in %s: %s (use --force to overwrite; your learner/ files are never overwritten)", ErrExists, dir, strings.Join(clash, ", "))
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	res := &Result{Dir: dir, KitSource: src.Desc, KitVersion: m.KitVersion, Unlisted: unlisted}
	var kitIgnore []byte
	for _, f := range files {
		if f.rel == ".gitignore" {
			kitIgnore = f.data
			continue
		}
		if f.mode == ModeSeed && existsRoot(root, f.rel) {
			res.Kept = append(res.Kept, f.rel)
			continue
		}
		if err := writeRoot(root, f.rel, f.data, f.perm); err != nil {
			return nil, err
		}
		res.Files = append(res.Files, f.rel)
	}
	if _, err := mergeGitignoreRoot(root, kitIgnore, ".mcp.json", slPath); err != nil {
		return nil, err
	}
	res.Files = append(res.Files, ".gitignore")
	for _, d := range m.Mkdirs {
		d, _ = cleanRel(d)
		if err := root.MkdirAll(filepath.FromSlash(d), 0o755); err != nil {
			return nil, err
		}
	}
	if _, err := writeSettingsLocal(root, slPath, slContent); err != nil {
		return nil, err
	}
	res.Files = append(res.Files, slPath)
	sort.Strings(res.Files)
	return res, nil
}

// UpdateOptions for Update.
type UpdateOptions struct {
	Dir    string
	KitDir string
	Cwd    string
	Getenv func(string) string
	Prune  bool // delete files under a copied tree that the kit no longer has
	DryRun bool // report only
}

// UpdateResult says what Update changed. Paths are workspace-relative.
type UpdateResult struct {
	Dir        string
	KitSource  string
	KitVersion string
	Added      []string // copy files that were missing, and new seed files
	Updated    []string // copy files whose content or mode changed
	Unchanged  int
	Kept       []string // render files and settings_local: left as they are
	Extra      []string // files under a copied tree that the kit does not have
	Removed    []string // Extra files deleted by Prune
	Unlisted   []string
}

// Changed reports whether Update wrote or would write anything.
func (r *UpdateResult) Changed() bool {
	return len(r.Added)+len(r.Updated)+len(r.Removed) > 0
}

// Update refreshes an existing workspace from the kit: mode copy files are
// overwritten, new seed files are added, learner/ files, rendered files
// (.mcp.json) and the local settings are kept.
func Update(o UpdateOptions) (*UpdateResult, error) {
	if o.Dir == "" {
		o.Dir = "."
	}
	dir, err := filepath.Abs(o.Dir)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(dir, ".mcp.json")); err != nil {
		return nil, fmt.Errorf("%s is not a learner workspace (no .mcp.json); run `fromscratch init` first", dir)
	}
	src, err := Find(o.KitDir, o.Cwd, o.Getenv)
	if err != nil {
		return nil, err
	}
	m, err := LoadManifest(src.FS)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, fmt.Errorf("kit %s has no %s; update-kit needs one", src.Desc, ManifestFile)
	}
	files, unlisted, err := planManifest(src, m, TemplateData{}, false)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	slPath, slContent := m.settingsLocal()
	res := &UpdateResult{Dir: dir, KitSource: src.Desc, KitVersion: m.KitVersion, Unlisted: unlisted}
	planned := map[string]bool{slPath: true}
	for _, f := range files {
		planned[f.rel] = true
		switch {
		case f.rel == ".gitignore":
			if o.DryRun {
				continue
			}
			ch, err := mergeGitignoreRoot(root, f.data, ".mcp.json", slPath)
			if err != nil {
				return nil, err
			}
			if ch {
				res.Updated = append(res.Updated, f.rel)
			} else {
				res.Unchanged++
			}
		case f.mode == ModeRender:
			res.Kept = append(res.Kept, f.rel)
		case f.mode == ModeSeed:
			if existsRoot(root, f.rel) {
				continue
			}
			res.Added = append(res.Added, f.rel)
			if !o.DryRun {
				if err := writeRoot(root, f.rel, f.data, f.perm); err != nil {
					return nil, err
				}
			}
		default: // copy
			name := filepath.FromSlash(f.rel)
			cur, rerr := root.ReadFile(name)
			st, serr := root.Lstat(name)
			switch {
			case rerr != nil && errors.Is(rerr, fs.ErrNotExist):
				res.Added = append(res.Added, f.rel)
			case rerr == nil && serr == nil && st.Mode().IsRegular() && bytes.Equal(cur, f.data) && st.Mode().Perm() == f.perm:
				res.Unchanged++
				continue
			default:
				res.Updated = append(res.Updated, f.rel)
			}
			if !o.DryRun {
				if err := writeRoot(root, f.rel, f.data, f.perm); err != nil {
					return nil, err
				}
			}
		}
	}
	// Stale files under copied trees.
	for _, r := range m.Files {
		if r.Mode != ModeCopy || !strings.HasSuffix(r.Src, "/") {
			continue
		}
		dst, _ := cleanRel(r.Dst)
		_ = fs.WalkDir(root.FS(), dst, func(p string, de fs.DirEntry, err error) error {
			if err != nil || de.IsDir() || planned[p] {
				return nil
			}
			res.Extra = append(res.Extra, p)
			return nil
		})
	}
	sort.Strings(res.Extra)
	if o.Prune && !o.DryRun {
		for _, p := range res.Extra {
			if err := root.Remove(filepath.FromSlash(p)); err != nil {
				return nil, err
			}
			res.Removed = append(res.Removed, p)
		}
		res.Extra = nil
	} else if o.Prune {
		res.Removed, res.Extra = res.Extra, nil
	}
	if !o.DryRun {
		for _, d := range m.Mkdirs {
			d, _ = cleanRel(d)
			if err := root.MkdirAll(filepath.FromSlash(d), 0o755); err != nil {
				return nil, err
			}
		}
		if !existsRoot(root, slPath) {
			if _, err := writeSettingsLocal(root, slPath, slContent); err != nil {
				return nil, err
			}
			res.Added = append(res.Added, slPath)
		} else {
			res.Kept = append(res.Kept, slPath)
		}
	}
	sort.Strings(res.Added)
	sort.Strings(res.Updated)
	sort.Strings(res.Kept)
	return res, nil
}
