package kit

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var data = TemplateData{ServerURL: "https://learn.example", Token: "tok-secret", MCPURL: "https://learn.example/mcp"}

func noenv(string) string { return "" }

func mode(t *testing.T, p string) os.FileMode {
	t.Helper()
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return st.Mode().Perm()
}

func readMCP(t *testing.T, dir string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, ".mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, b)
	}
	return v
}

func mcpServer(t *testing.T, v map[string]any) (url, auth string) {
	t.Helper()
	servers := v["mcpServers"].(map[string]any)
	s, ok := servers[ServerKey].(map[string]any)
	if !ok {
		s, ok = servers["from-scratch"].(map[string]any) // legacy kits in these tests
	}
	if !ok {
		t.Fatalf("no MCP server in %v", v)
	}
	return s["url"].(string), s["headers"].(map[string]any)["Authorization"].(string)
}

func TestInitFromKitTemplate(t *testing.T) {
	kitDir := t.TempDir()
	os.MkdirAll(filepath.Join(kitDir, ".claude"), 0o755)
	os.WriteFile(filepath.Join(kitDir, "mcp.json.tmpl"), []byte(`{"mcpServers":{"from-scratch":{"type":"http","url":"{{.MCPURL}}","headers":{"Authorization":"Bearer {{.Token}}"}}}}`), 0o644)
	os.WriteFile(filepath.Join(kitDir, "CLAUDE.md.tmpl"), []byte("server {{.ServerURL}}\n"), 0o644)
	os.WriteFile(filepath.Join(kitDir, ".claude", "settings.json"), []byte(`{"x":"{{.Token}}"}`), 0o644)
	os.WriteFile(filepath.Join(kitDir, ".gitignore"), []byte("notes/private/\n"), 0o644)
	os.WriteFile(filepath.Join(kitDir, ".gitkeep"), nil, 0o644)

	dir := filepath.Join(t.TempDir(), "ws")
	res, err := Init(Options{Dir: dir, KitDir: kitDir, Data: data, Getenv: noenv})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.KitSource, "--kit") {
		t.Fatalf("source %q", res.KitSource)
	}
	url, auth := mcpServer(t, readMCP(t, dir))
	if url != data.MCPURL || auth != "Bearer tok-secret" {
		t.Fatalf("%s %s", url, auth)
	}
	if m := mode(t, filepath.Join(dir, ".mcp.json")); m != 0o600 {
		t.Fatalf(".mcp.json mode %v", m)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if string(b) != "server https://learn.example\n" {
		t.Fatalf("CLAUDE.md %q", b)
	}
	// Non-.tmpl files are copied verbatim.
	b, _ = os.ReadFile(filepath.Join(dir, ".claude", "settings.json"))
	if string(b) != `{"x":"{{.Token}}"}` {
		t.Fatalf("settings %q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitkeep")); err == nil {
		t.Fatal(".gitkeep copied")
	}
	if _, err := os.Stat(filepath.Join(dir, "mcp.json")); err == nil {
		t.Fatal("mcp.json without dot written")
	}
	gi, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if !strings.Contains(string(gi), "notes/private/") || !strings.Contains(string(gi), ".mcp.json") {
		t.Fatalf("gitignore %q", gi)
	}
}

func TestInitBuiltinFallback(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ws")
	// Cwd outside any checkout, no --kit, no env: built-in kit.
	res, err := Init(Options{Dir: dir, Cwd: t.TempDir(), Data: data, Getenv: noenv})
	if err != nil {
		t.Fatal(err)
	}
	if res.KitSource != "built-in" {
		t.Fatalf("source %q", res.KitSource)
	}
	for _, f := range []string{"CLAUDE.md", ".claude/settings.json", ".claude/settings.local.json", ".mcp.json", ".gitignore", "learner/now.md", "learner/memory.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("missing %s", f)
		}
	}
	url, auth := mcpServer(t, readMCP(t, dir))
	if url != data.MCPURL || auth != "Bearer tok-secret" {
		t.Fatalf("%s %s", url, auth)
	}
	var settings map[string]any
	b, _ := os.ReadFile(filepath.Join(dir, ".claude", "settings.json"))
	if err := json.Unmarshal(b, &settings); err != nil {
		t.Fatalf("settings.json: %v", err)
	}
	if _, ok := readMCP(t, dir)["mcpServers"].(map[string]any)[ServerKey]; !ok {
		t.Fatalf("built-in kit server key is not %q", ServerKey)
	}
	b, _ = os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if !strings.Contains(string(b), "tutor") || strings.Contains(string(b), "tok-secret") {
		t.Fatal("CLAUDE.md not as expected")
	}
	for _, d := range []string{"labs", "mocks", "learner/sessions", "learner/state"} {
		if st, err := os.Stat(filepath.Join(dir, d)); err != nil || !st.IsDir() {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}
	if m := mode(t, filepath.Join(dir, "CLAUDE.md")); m != 0o644 {
		t.Fatalf("CLAUDE.md mode %v", m)
	}
}

func TestInitDefaultMCPWhenKitHasNone(t *testing.T) {
	kitDir := t.TempDir()
	os.WriteFile(filepath.Join(kitDir, "README.md"), []byte("hi"), 0o644)
	dir := t.TempDir()
	if _, err := Init(Options{Dir: dir, KitDir: kitDir, Data: data, Getenv: noenv}); err != nil {
		t.Fatal(err)
	}
	url, auth := mcpServer(t, readMCP(t, dir))
	if url != data.MCPURL || auth != "Bearer tok-secret" {
		t.Fatalf("%s %s", url, auth)
	}
	v := readMCP(t, dir)["mcpServers"].(map[string]any)[ServerKey].(map[string]any)
	if v["type"] != "http" {
		t.Fatalf("type %v", v["type"])
	}
}

func TestInitRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("mine"), 0o644)
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("build/"), 0o644)
	_, err := Init(Options{Dir: dir, Cwd: t.TempDir(), Data: data, Getenv: noenv})
	if !errors.Is(err, ErrExists) || !strings.Contains(err.Error(), "CLAUDE.md") {
		t.Fatalf("got %v", err)
	}
	// Nothing written on refusal.
	if _, err := os.Stat(filepath.Join(dir, ".mcp.json")); err == nil {
		t.Fatal(".mcp.json written despite refusal")
	}
	if _, err := Init(Options{Dir: dir, Cwd: t.TempDir(), Data: data, Getenv: noenv, Force: true}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if string(b) == "mine" {
		t.Fatal("not overwritten with --force")
	}
	gi, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(gi) != "build/\n.mcp.json\n.claude/settings.local.json\nlearner/state/\n" {
		t.Fatalf("gitignore merge %q", gi)
	}
	// Second forced run keeps a single entry.
	Init(Options{Dir: dir, Cwd: t.TempDir(), Data: data, Getenv: noenv, Force: true})
	gi, _ = os.ReadFile(filepath.Join(dir, ".gitignore"))
	if strings.Count(string(gi), ".mcp.json") != 1 {
		t.Fatalf("gitignore dup %q", gi)
	}
}

func fakeCheckout(t *testing.T) string {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "go.mod"), []byte("module "+ModulePath+"\n\ngo 1.26\n"), 0o644)
	os.MkdirAll(filepath.Join(root, "learner-kit"), 0o755)
	os.MkdirAll(filepath.Join(root, "cli", "deep"), 0o755)
	return root
}

func TestFindCheckoutKit(t *testing.T) {
	root := fakeCheckout(t)
	cwd := filepath.Join(root, "cli", "deep")
	// Empty learner-kit/ -> built-in.
	src, err := Find("", cwd, noenv)
	if err != nil || src.Desc != "built-in" {
		t.Fatalf("%v %v", src, err)
	}
	os.WriteFile(filepath.Join(root, "learner-kit", "mcp.json.tmpl"), []byte(`{"u":"{{.MCPURL}}"}`), 0o644)
	src, err = Find("", cwd, noenv)
	if err != nil || !strings.HasPrefix(src.Desc, "checkout ") {
		t.Fatalf("%v %v", src, err)
	}
	// Env beats checkout; flag beats env.
	envKit := t.TempDir()
	src, _ = Find("", cwd, func(k string) string {
		if k == EnvKit {
			return envKit
		}
		return ""
	})
	if !strings.HasPrefix(src.Desc, "$"+EnvKit) {
		t.Fatal(src.Desc)
	}
	src, _ = Find(envKit, cwd, noenv)
	if !strings.HasPrefix(src.Desc, "--kit") {
		t.Fatal(src.Desc)
	}
	if _, err := Find(filepath.Join(root, "nope"), cwd, noenv); err == nil {
		t.Fatal("want error for missing --kit dir")
	}
}

func TestInitRefusesInsideCheckout(t *testing.T) {
	root := fakeCheckout(t)
	_, err := Init(Options{Dir: filepath.Join(root, "ws"), Cwd: root, Data: data, Getenv: noenv})
	if err == nil || !strings.Contains(err.Error(), "inside the from-scratch platform checkout") {
		t.Fatalf("got %v", err)
	}
	if _, err := Init(Options{Dir: filepath.Join(root, "ws"), Cwd: root, Data: data, Getenv: noenv, InsideRepo: true}); err != nil {
		t.Fatal(err)
	}
}

func TestInitNeedsToken(t *testing.T) {
	if _, err := Init(Options{Dir: t.TempDir(), Getenv: noenv}); err == nil {
		t.Fatal("want not logged in error")
	}
}

func TestBadTemplateJSON(t *testing.T) {
	kitDir := t.TempDir()
	os.WriteFile(filepath.Join(kitDir, "mcp.json.tmpl"), []byte(`{"broken": {{.Token}}`), 0o644)
	if _, err := Init(Options{Dir: t.TempDir(), KitDir: kitDir, Data: data, Getenv: noenv}); err == nil {
		t.Fatal("want invalid JSON error")
	}
}

func TestMCPURL(t *testing.T) {
	if u := MCPURL("http://h:8080/", "/mcp"); u != "http://h:8080/mcp" {
		t.Fatal(u)
	}
}
