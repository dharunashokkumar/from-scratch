// Package kit creates a learner workspace (`fromscratch init`) from a
// learner-kit template and refreshes it (`fromscratch update-kit`).
//
// Template lookup order:
//  1. --kit DIR
//  2. $FROMSCRATCH_KIT
//  3. learner-kit/ in a from-scratch checkout found by walking up from the
//     current directory (a dir whose go.mod declares ModulePath)
//  4. the kit embedded in this package (default/)
//
// A kit with manifest.yaml (the real learner-kit and the built-in one) is
// rendered by its manifest: see manifest.go. The kit stores the tutor files
// under neutral names (TUTOR.md, claude/, gitignore) so a builder session in
// the platform repo never auto-loads them; the manifest renames them.
//
// Legacy kits without a manifest: files ending in .tmpl are rendered with
// text/template (TemplateData) and written without the suffix; mcp.json.tmpl
// at the kit root becomes .mcp.json (mode 0600). Other files are copied
// as-is.
package kit

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

// ModulePath identifies a from-scratch checkout.
const ModulePath = "github.com/dharunashokkumar/from-scratch"

// ServerKey is the MCP server name in .mcp.json (tools are mcp__fromscratch__*).
const ServerKey = "fromscratch"

// EnvKit overrides the kit dir.
const EnvKit = "FROMSCRATCH_KIT"

//go:embed all:default
var embedded embed.FS

// TemplateData is passed to every .tmpl file.
type TemplateData struct {
	ServerURL string
	Token     string
	MCPURL    string
}

// Options for Init.
type Options struct {
	Dir    string // target workspace dir
	KitDir string // --kit
	Cwd    string // where to start the checkout search; default os.Getwd
	Force  bool   // overwrite existing files
	// InsideRepo allows a workspace inside a from-scratch checkout (the
	// builder's CLAUDE.md would leak into the tutor's context).
	InsideRepo bool
	Getenv     func(string) string
	Data       TemplateData
}

// Result describes what Init did.
type Result struct {
	Dir       string
	KitSource string   // "--kit DIR", "$FROMSCRATCH_KIT DIR", "checkout DIR" or "built-in"
	Files     []string // written
	// Manifest kits only.
	KitVersion string
	Kept       []string // seed files that already existed (left alone)
	Unlisted   []string // kit files no manifest rule covers (not copied)
}

// Source is a located kit.
type Source struct {
	FS       fs.FS
	Desc     string
	embedded bool
}

// FindRepoRoot walks up from dir to a directory whose go.mod declares
// ModulePath. Returns "" if none.
func FindRepoRoot(dir string) string {
	dir, _ = filepath.Abs(dir)
	for {
		if isRepoRoot(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func isRepoRoot(dir string) bool {
	f, err := os.Open(filepath.Join(dir, "go.mod"))
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "module")), `"`) == ModulePath
		}
	}
	return false
}

// hasFiles reports whether dir holds at least one regular file other than
// .gitkeep (the real kit may not exist yet).
func hasFiles(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return fs.SkipAll
		}
		if d.Type().IsRegular() && d.Name() != ".gitkeep" {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}

// Find locates the kit template.
func Find(kitFlag, cwd string, getenv func(string) string) (*Source, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	dirSource := func(dir, label string) (*Source, error) {
		st, err := os.Stat(dir)
		if err != nil {
			return nil, fmt.Errorf("kit %s: %w", dir, err)
		}
		if !st.IsDir() {
			return nil, fmt.Errorf("kit %s is not a directory", dir)
		}
		return &Source{FS: os.DirFS(dir), Desc: label + " " + dir}, nil
	}
	if kitFlag != "" {
		return dirSource(kitFlag, "--kit")
	}
	if k := getenv(EnvKit); k != "" {
		return dirSource(k, "$"+EnvKit)
	}
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	if root := FindRepoRoot(cwd); root != "" {
		k := filepath.Join(root, "learner-kit")
		if hasFiles(k) {
			return dirSource(k, "checkout")
		}
	}
	sub, err := fs.Sub(embedded, "default")
	if err != nil {
		return nil, err
	}
	return &Source{FS: sub, Desc: "built-in", embedded: true}, nil
}

type plannedFile struct {
	rel  string // slash path inside the workspace
	data []byte
	mode os.FileMode
}

func outName(p string, embedded bool) string {
	if embedded {
		segs := strings.Split(p, "/")
		for i, s := range segs {
			if strings.HasPrefix(s, "dot-") {
				segs[i] = "." + strings.TrimPrefix(s, "dot-")
			}
		}
		p = strings.Join(segs, "/")
	}
	if p == "mcp.json.tmpl" {
		return ".mcp.json"
	}
	return strings.TrimSuffix(p, ".tmpl")
}

// DefaultMCPJSON is written when the kit has no mcp.json.tmpl.
func DefaultMCPJSON(d TemplateData) ([]byte, error) {
	v := map[string]any{"mcpServers": map[string]any{ServerKey: map[string]any{
		"type":    "http",
		"url":     d.MCPURL,
		"headers": map[string]string{"Authorization": "Bearer " + d.Token},
	}}}
	b, err := json.MarshalIndent(v, "", "  ")
	return append(b, '\n'), err
}

func plan(src *Source, data TemplateData) ([]plannedFile, error) {
	var files []plannedFile
	err := fs.WalkDir(src.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || p == "." {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil // skip symlinks and specials
		}
		if d.Name() == ".gitkeep" {
			return nil
		}
		b, err := fs.ReadFile(src.FS, p)
		if err != nil {
			return err
		}
		rel := outName(p, src.embedded)
		mode := os.FileMode(0o644)
		if info, err := d.Info(); err == nil && info.Mode().Perm()&0o100 != 0 {
			mode = 0o755
		}
		if strings.HasSuffix(p, ".tmpl") {
			t, err := template.New(p).Option("missingkey=error").Parse(string(b))
			if err != nil {
				return fmt.Errorf("template %s: %w", p, err)
			}
			var buf bytes.Buffer
			if err := t.Execute(&buf, data); err != nil {
				return fmt.Errorf("render %s: %w", p, err)
			}
			b = buf.Bytes()
			if data.Token != "" && bytes.Contains(b, []byte(data.Token)) {
				mode = 0o600
			}
		}
		if rel == ".mcp.json" {
			if !json.Valid(b) {
				return fmt.Errorf("%s did not render to valid JSON", p)
			}
			mode = 0o600
		}
		files = append(files, plannedFile{rel: rel, data: b, mode: mode})
		return nil
	})
	if err != nil {
		return nil, err
	}
	hasMCP := false
	for _, f := range files {
		if f.rel == ".mcp.json" {
			hasMCP = true
		}
	}
	if !hasMCP {
		b, err := DefaultMCPJSON(data)
		if err != nil {
			return nil, err
		}
		files = append(files, plannedFile{rel: ".mcp.json", data: b, mode: 0o600})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	return files, nil
}

// ErrExists is returned when a target file exists and Force is false.
var ErrExists = errors.New("file exists")

// DefaultDir is used when init gets no dir and the kit names none.
const DefaultDir = "from-scratch-workspace"

// Init creates the workspace. A kit with manifest.yaml is rendered by the
// manifest (see manifest.go); a kit without one uses the legacy rules in the
// package comment.
func Init(o Options) (*Result, error) {
	if o.Data.Token == "" {
		return nil, errors.New("not logged in: run `fromscratch login` first (the workspace needs your token for the MCP server)")
	}
	src, err := Find(o.KitDir, o.Cwd, o.Getenv)
	if err != nil {
		return nil, err
	}
	m, err := LoadManifest(src.FS)
	if err != nil {
		return nil, err
	}
	if o.Dir == "" {
		o.Dir = DefaultDir
		if m != nil && m.DefaultWorkspace != "" {
			o.Dir = expandHome(m.DefaultWorkspace)
		}
	}
	dir, err := filepath.Abs(o.Dir)
	if err != nil {
		return nil, err
	}
	if !o.InsideRepo {
		if root := FindRepoRoot(dir); root != "" {
			return nil, fmt.Errorf("%s is inside the from-scratch platform checkout %s; the learner workspace must live outside it (the builder's CLAUDE.md would apply to the tutor). Pick another dir, or pass --inside-repo", dir, root)
		}
	}
	if m != nil {
		return initManifest(dir, src, m, o)
	}
	files, err := plan(src, o.Data)
	if err != nil {
		return nil, err
	}
	// Refuse before writing anything. .gitignore is merged, never refused.
	if !o.Force {
		var clash []string
		for _, f := range files {
			if f.rel == ".gitignore" {
				continue
			}
			if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(f.rel))); err == nil {
				clash = append(clash, f.rel)
			}
		}
		if len(clash) > 0 {
			return nil, fmt.Errorf("%w in %s: %s (use --force to overwrite)", ErrExists, dir, strings.Join(clash, ", "))
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	res := &Result{Dir: dir, KitSource: src.Desc}
	var kitIgnore []byte
	for _, f := range files {
		if f.rel == ".gitignore" {
			kitIgnore = f.data
			continue
		}
		dst := filepath.Join(dir, filepath.FromSlash(f.rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return nil, err
		}
		if err := writeFile(dst, f.data, f.mode); err != nil {
			return nil, err
		}
		res.Files = append(res.Files, f.rel)
	}
	if err := mergeGitignore(filepath.Join(dir, ".gitignore"), kitIgnore, ".mcp.json"); err != nil {
		return nil, err
	}
	res.Files = append(res.Files, ".gitignore")
	return res, nil
}

func writeFile(dst string, data []byte, mode os.FileMode) error {
	// Remove first so a 0644 file left from an old run cannot keep its mode
	// (and an existing symlink is replaced, not followed).
	_ = os.Remove(dst)
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(mode); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// mergeGitignore appends the kit's lines and the extra entries that are not
// already present.
func mergeGitignore(dst string, kitLines []byte, extra ...string) error {
	cur, err := os.ReadFile(dst)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	have := map[string]bool{}
	for _, l := range strings.Split(string(cur), "\n") {
		have[strings.TrimSpace(l)] = true
	}
	var add []string
	for _, l := range append(strings.Split(string(kitLines), "\n"), extra...) {
		t := strings.TrimSpace(l)
		if t == "" || have[t] {
			continue
		}
		have[t] = true
		add = append(add, t)
	}
	if len(add) == 0 && cur != nil {
		return nil
	}
	out := string(cur)
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	out += strings.Join(add, "\n") + "\n"
	return os.WriteFile(dst, []byte(out), 0o644)
}

// MCPURL builds the MCP endpoint from the server URL.
func MCPURL(server, mcpPath string) string {
	return strings.TrimRight(server, "/") + path.Clean("/"+mcpPath)
}
