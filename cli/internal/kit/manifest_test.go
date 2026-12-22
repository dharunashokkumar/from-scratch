package kit

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// realKit is a copy of the harness team's learner-kit/.
const realKit = "testdata/kit"

// copyKit copies testdata/kit to a temp dir so a test may change it.
func copyKit(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(realKit, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(realKit, p)
		out := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, _ := d.Info()
		return os.WriteFile(out, b, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func listFiles(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// The copy must match learner-kit/ file by file, or these tests check an old
// kit. After a kit change: rm -r testdata/kit && cp -r learner-kit testdata/kit.
func TestKitCopyInSync(t *testing.T) {
	const src = "../../../learner-kit"
	want, got := listFiles(t, src), listFiles(t, realKit)
	if len(want) == 0 || strings.Join(want, "\n") != strings.Join(got, "\n") {
		t.Fatalf("files differ\nlearner-kit: %v\ntestdata/kit: %v", want, got)
	}
	for _, f := range want {
		a, errA := os.ReadFile(filepath.Join(src, f))
		b, errB := os.ReadFile(filepath.Join(realKit, f))
		if errA != nil || errB != nil || string(a) != string(b) {
			t.Errorf("%s differs (%v %v)", f, errA, errB)
		}
	}
}

func TestInitRealKit(t *testing.T) {
	// A token and URL that need JSON escaping.
	d := TemplateData{ServerURL: "https://prep.example", MCPURL: `https://prep.example/mcp?a="b"`, Token: `fst_x"y\z`}
	dir := filepath.Join(t.TempDir(), "ws")
	res, err := Init(Options{Dir: dir, KitDir: realKit, Data: d, Getenv: noenv})
	if err != nil {
		t.Fatal(err)
	}
	if res.KitVersion == "" || len(res.Unlisted) != 0 || len(res.Kept) != 0 {
		t.Fatalf("result %+v", res)
	}

	// Renames.
	tutor, _ := os.ReadFile(filepath.Join(realKit, "TUTOR.md"))
	got, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil || string(got) != string(tutor) {
		t.Fatalf("CLAUDE.md is not TUTOR.md: %v", err)
	}
	for _, f := range []string{".claude/settings.json", ".claude/hooks/load-context.sh", ".claude/commands/teach.md", ".claude/skills/explain-simply/SKILL.md", ".claude/agents/interviewer.md", ".gitignore", "learner/now.md", "learner/skills-map.yaml", "learner/state/.keep"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("missing %s", f)
		}
	}
	// Builder-only files and the kit's own names are not copied.
	for _, f := range []string{"TUTOR.md", "manifest.yaml", "claude", "gitignore", "mcp.json.tmpl", "mcp.json"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			t.Fatalf("%s copied", f)
		}
	}
	b, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	kitGuard, _ := os.ReadFile(filepath.Join(realKit, "CLAUDE.md"))
	if string(b) == string(kitGuard) {
		t.Fatal("the kit's builder guard CLAUDE.md was copied")
	}

	// .mcp.json: JSON-escaped values, server key fromscratch, mode 0600.
	url, auth := mcpServer(t, readMCP(t, dir))
	if url != d.MCPURL || auth != "Bearer "+d.Token {
		t.Fatalf("%q %q", url, auth)
	}
	if m := mode(t, filepath.Join(dir, ".mcp.json")); m != 0o600 {
		t.Fatalf(".mcp.json mode %v", m)
	}
	if m := mode(t, filepath.Join(dir, "CLAUDE.md")); m != 0o644 {
		t.Fatalf("CLAUDE.md mode %v", m)
	}
	// settings.local.json.
	var sl map[string]any
	b, _ = os.ReadFile(filepath.Join(dir, ".claude", "settings.local.json"))
	if err := json.Unmarshal(b, &sl); err != nil {
		t.Fatal(err)
	}
	if l, _ := sl["enabledMcpjsonServers"].([]any); len(l) != 1 || l[0] != "fromscratch" {
		t.Fatalf("settings.local.json %s", b)
	}
	// mkdirs.
	for _, m := range []string{"labs", "mocks", "learner/sessions", "learner/state"} {
		if st, err := os.Stat(filepath.Join(dir, m)); err != nil || !st.IsDir() {
			t.Fatalf("mkdir %s", m)
		}
	}
	gi, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	for _, l := range []string{".mcp.json", ".claude/settings.local.json", "learner/state/"} {
		if strings.Count(string(gi), l+"\n") != 1 {
			t.Fatalf(".gitignore %q (want %s once)", gi, l)
		}
	}

	// Seed-once: a learner file survives a forced re-init.
	now := filepath.Join(dir, "learner", "now.md")
	os.WriteFile(now, []byte("mine"), 0o644)
	_, err = Init(Options{Dir: dir, KitDir: realKit, Data: d, Getenv: noenv})
	if !errors.Is(err, ErrExists) || strings.Contains(err.Error(), "learner/now.md") {
		t.Fatalf("re-init without --force: %v", err)
	}
	res, err = Init(Options{Dir: dir, KitDir: realKit, Data: d, Getenv: noenv, Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(now); string(b) != "mine" {
		t.Fatal("learner/now.md overwritten")
	}
	if !contains(res.Kept, "learner/now.md") {
		t.Fatalf("kept %v", res.Kept)
	}
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func TestUpdateKit(t *testing.T) {
	k := copyKit(t)
	dir := filepath.Join(t.TempDir(), "ws")
	if _, err := Init(Options{Dir: dir, KitDir: k, Data: data, Getenv: noenv}); err != nil {
		t.Fatal(err)
	}
	mcpBefore, _ := os.ReadFile(filepath.Join(dir, ".mcp.json"))

	// Nothing changed: up to date.
	res, err := Update(UpdateOptions{Dir: dir, KitDir: k, Getenv: noenv})
	if err != nil {
		t.Fatal(err)
	}
	if res.Changed() || res.Unchanged == 0 || len(res.Extra) != 0 {
		t.Fatalf("fresh update %+v", res)
	}

	// Learner edits + local settings + a kit change + a removed kit file + a new seed file.
	os.WriteFile(filepath.Join(dir, "learner", "memory.md"), []byte("learner data"), 0o644)
	os.WriteFile(filepath.Join(dir, ".claude", "settings.local.json"), []byte(`{"enabledMcpjsonServers":["fromscratch"],"x":1}`), 0o644)
	os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("tampered"), 0o644)
	os.WriteFile(filepath.Join(k, "claude", "commands", "teach.md"), []byte("new teach\n"), 0o644)
	os.Remove(filepath.Join(k, "claude", "commands", "recap.md"))
	os.WriteFile(filepath.Join(k, "learner", "goals.md"), []byte("# Goals\n"), 0o644)

	dry, err := Update(UpdateOptions{Dir: dir, KitDir: k, Getenv: noenv, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md")); string(b) != "tampered" {
		t.Fatal("dry run wrote")
	}
	if !contains(dry.Updated, "CLAUDE.md") {
		t.Fatalf("dry %+v", dry)
	}

	res, err = Update(UpdateOptions{Dir: dir, KitDir: k, Getenv: noenv})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(res.Updated, "CLAUDE.md") || !contains(res.Updated, ".claude/commands/teach.md") || len(res.Updated) != 2 {
		t.Fatalf("updated %v", res.Updated)
	}
	if !contains(res.Added, "learner/goals.md") || len(res.Added) != 1 {
		t.Fatalf("added %v", res.Added)
	}
	if strings.Join(res.Extra, ",") != ".claude/commands/recap.md" {
		t.Fatalf("extra %v", res.Extra)
	}
	if !contains(res.Kept, ".mcp.json") || !contains(res.Kept, ".claude/settings.local.json") {
		t.Fatalf("kept %v", res.Kept)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".claude", "commands", "teach.md")); string(b) != "new teach\n" {
		t.Fatal("teach.md not updated")
	}
	tutor, _ := os.ReadFile(filepath.Join(k, "TUTOR.md"))
	if b, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md")); string(b) != string(tutor) {
		t.Fatal("CLAUDE.md not restored")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "learner", "memory.md")); string(b) != "learner data" {
		t.Fatal("learner file overwritten")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".claude", "settings.local.json")); !strings.Contains(string(b), `"x":1`) {
		t.Fatal("settings.local.json overwritten")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".mcp.json")); string(b) != string(mcpBefore) {
		t.Fatal(".mcp.json changed")
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "commands", "recap.md")); err != nil {
		t.Fatal("extra file removed without --prune")
	}

	res, err = Update(UpdateOptions{Dir: dir, KitDir: k, Getenv: noenv, Prune: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(res.Removed, ",") != ".claude/commands/recap.md" || len(res.Extra) != 0 {
		t.Fatalf("prune %+v", res)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "commands", "recap.md")); err == nil {
		t.Fatal("not pruned")
	}

	// Not a workspace.
	if _, err := Update(UpdateOptions{Dir: t.TempDir(), KitDir: k, Getenv: noenv}); err == nil || !strings.Contains(err.Error(), "not a learner workspace") {
		t.Fatalf("got %v", err)
	}
	// Legacy kit without a manifest.
	legacy := t.TempDir()
	os.WriteFile(filepath.Join(legacy, "README.md"), []byte("x"), 0o644)
	if _, err := Update(UpdateOptions{Dir: dir, KitDir: legacy, Getenv: noenv}); err == nil || !strings.Contains(err.Error(), "manifest") {
		t.Fatalf("got %v", err)
	}
}

func TestUpdateKitRefusesSymlinkEscape(t *testing.T) {
	k := copyKit(t)
	dir := filepath.Join(t.TempDir(), "ws")
	if _, err := Init(Options{Dir: dir, KitDir: k, Data: data, Getenv: noenv}); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	os.RemoveAll(filepath.Join(dir, ".claude", "commands"))
	if err := os.Symlink(outside, filepath.Join(dir, ".claude", "commands")); err != nil {
		t.Skip(err)
	}
	if _, err := Update(UpdateOptions{Dir: dir, KitDir: k, Getenv: noenv}); err == nil {
		t.Fatal("want error writing through a symlink out of the workspace")
	}
	if len(listFiles(t, outside)) != 0 {
		t.Fatalf("wrote outside the workspace: %v", listFiles(t, outside))
	}
}

func writeKit(t *testing.T, manifest string, files map[string]string) string {
	t.Helper()
	k := t.TempDir()
	os.WriteFile(filepath.Join(k, ManifestFile), []byte(manifest), 0o644)
	for p, c := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(k, p)), 0o755)
		os.WriteFile(filepath.Join(k, p), []byte(c), 0o644)
	}
	return k
}

func TestManifestErrors(t *testing.T) {
	cases := map[string]struct {
		manifest string
		files    map[string]string
		want     string
	}{
		"version":     {"version: 2\nfiles: [{src: a, dst: a, mode: copy}]\n", map[string]string{"a": "x"}, "unsupported manifest version"},
		"dotdot":      {"version: 1\nfiles: [{src: a, dst: ../a, mode: copy}]\n", map[string]string{"a": "x"}, "bad path"},
		"absolute":    {"version: 1\nfiles: [{src: /etc/passwd, dst: a, mode: copy}]\n", nil, "bad path"},
		"mode":        {"version: 1\nfiles: [{src: a, dst: a, mode: link}]\n", map[string]string{"a": "x"}, "unknown mode"},
		"missing src": {"version: 1\nfiles: [{src: nope, dst: a, mode: copy}]\n", nil, "nope"},
		"dup dst":     {"version: 1\nfiles: [{src: a, dst: x, mode: copy}, {src: b, dst: x, mode: copy}]\n", map[string]string{"a": "1", "b": "2"}, "both write"},
		"placeholder": {"version: 1\nfiles: [{src: m.tmpl, dst: .mcp.json, mode: render}]\n", map[string]string{"m.tmpl": `{"u":"{{NOPE}}"}`}, "unknown placeholder"},
		"bad json":    {"version: 1\nfiles: [{src: m.tmpl, dst: .mcp.json, mode: render}]\n", map[string]string{"m.tmpl": `{"u":{{TOKEN}}}`}, "valid JSON"},
		"perm":        {"version: 1\nfiles: [{src: a, dst: a, mode: copy, perm: rw}]\n", map[string]string{"a": "x"}, "bad permission"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			k := writeKit(t, c.manifest, c.files)
			_, err := Init(Options{Dir: t.TempDir(), KitDir: k, Data: data, Getenv: noenv})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
		})
	}
}

func TestManifestRenderAndSettingsMerge(t *testing.T) {
	k := writeKit(t, `version: 1
default_workspace: ws-default
files:
  - {src: mcp.json.tmpl, dst: .mcp.json, mode: render, perm: "0600"}
  - {src: notes.tmpl, dst: notes/server.txt, mode: render}
  - {src: hooks/, dst: .claude/hooks/, mode: copy}
  - {src: extra.md, dst: EXTRA.md, mode: copy}
skip: [CLAUDE.md]
`, map[string]string{
		"mcp.json.tmpl":  `{"mcpServers":{"fromscratch":{"type":"http","url":"{{SERVER_URL}}","headers":{"Authorization":"Bearer {{ TOKEN }}"}}}}`,
		"notes.tmpl":     "base {{BASE_URL}} mcp {{MCP_URL}}\n",
		"hooks/run.sh":   "#!/bin/sh\n",
		"extra.md":       "x",
		"CLAUDE.md":      "builder note",
		"forgotten.md":   "not in the manifest",
		"hooks/.gitkeep": "",
	})
	os.Chmod(filepath.Join(k, "hooks", "run.sh"), 0o755)

	parent := t.TempDir()
	dir := filepath.Join(parent, "ws")
	os.MkdirAll(filepath.Join(dir, ".claude"), 0o755)
	os.WriteFile(filepath.Join(dir, ".claude", "settings.local.json"), []byte(`{"enabledMcpjsonServers":["other"],"keep":true}`), 0o644)

	res, err := Init(Options{Dir: dir, KitDir: k, Data: data, Getenv: noenv})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(res.Unlisted, ",") != "forgotten.md" {
		t.Fatalf("unlisted %v", res.Unlisted)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "notes", "server.txt"))
	if string(b) != "base https://learn.example mcp https://learn.example/mcp\n" {
		t.Fatalf("render %q", b)
	}
	url, auth := mcpServer(t, readMCP(t, dir))
	if url != data.MCPURL || auth != "Bearer tok-secret" {
		t.Fatal(url, auth)
	}
	if m := mode(t, filepath.Join(dir, ".claude", "hooks", "run.sh")); m != 0o755 {
		t.Fatalf("exec bit lost: %v", m)
	}
	if _, err := os.Stat(filepath.Join(dir, "CLAUDE.md")); err == nil {
		t.Fatal("skipped file copied")
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "hooks", ".gitkeep")); err == nil {
		t.Fatal(".gitkeep copied")
	}
	var sl map[string]any
	b, _ = os.ReadFile(filepath.Join(dir, ".claude", "settings.local.json"))
	json.Unmarshal(b, &sl)
	if l, _ := sl["enabledMcpjsonServers"].([]any); len(l) != 2 || l[0] != "other" || l[1] != "fromscratch" || sl["keep"] != true {
		t.Fatalf("settings.local.json merge %s", b)
	}

	// Default dir from the manifest.
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(parent)
	res, err = Init(Options{KitDir: k, Data: data, Getenv: noenv, Cwd: parent})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(res.Dir) != "ws-default" {
		t.Fatalf("default dir %s", res.Dir)
	}
}

func TestBuiltinKitLayout(t *testing.T) {
	src, err := Find("", t.TempDir(), noenv)
	if err != nil || src.Desc != "built-in" {
		t.Fatal(src, err)
	}
	m, err := LoadManifest(src.FS)
	if err != nil || m == nil {
		t.Fatalf("built-in manifest: %v", err)
	}
	files, unlisted, err := planManifest(src, m, data, true)
	if err != nil || len(unlisted) != 0 {
		t.Fatalf("%v %v", err, unlisted)
	}
	var rels []string
	for _, f := range files {
		rels = append(rels, f.rel)
	}
	want := ".claude/settings.json,.gitignore,.mcp.json,CLAUDE.md,learner/memory.md,learner/now.md,learner/state/.keep"
	if strings.Join(rels, ",") != want {
		t.Fatalf("built-in files %s", strings.Join(rels, ","))
	}
	// The real kit and the built-in one agree on the manifest scheme.
	rm, err := LoadManifest(os.DirFS(realKit))
	if err != nil || rm == nil {
		t.Fatalf("real kit manifest: %v", err)
	}
	if p, c := rm.settingsLocal(); p != ".claude/settings.local.json" || c["enabledMcpjsonServers"] == nil {
		t.Fatalf("real kit settings_local %s %v", p, c)
	}
}

func TestJSONEscape(t *testing.T) {
	if got := jsonEscape("a\"b\\c\n<&>"); got != `a\"b\\c\n<&>` {
		t.Fatal(got)
	}
}
