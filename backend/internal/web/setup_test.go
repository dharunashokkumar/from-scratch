package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupTexts(t *testing.T) {
	t.Parallel()
	const base = "https://learn.example"
	s := newSetup(base, "")
	for name, text := range map[string]string{"prompt": s.Prompt, "windows": s.Windows, "mac": s.Mac, "linux": s.Linux} {
		if strings.ContainsAny(text, "{}") && name != "windows" || strings.Contains(text, "{BASE}") {
			t.Errorf("%s: a placeholder is left:\n%s", name, text)
		}
		if !strings.Contains(text, base+"/download/fromscratch-") {
			t.Errorf("%s: no download address", name)
		}
	}
	for _, x := range []string{"login --server " + base, "fromscratch init", "SHA256SUMS", "Never open or print", base + "/plan"} {
		if !strings.Contains(s.Prompt, x) {
			t.Errorf("prompt: %q is missing", x)
		}
	}
	if !strings.Contains(s.Mac, "fromscratch-darwin-$cpu") || !strings.Contains(s.Mac, "~/.zshrc") || !strings.Contains(s.Linux, "fromscratch-linux-$cpu") || !strings.Contains(s.Linux, "~/.bashrc") {
		t.Errorf("mac or linux command is for the wrong system")
	}
	for ua, want := range map[string]string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64)":     "windows",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15)": "mac",
		"Mozilla/5.0 (X11; Linux x86_64)":               "linux",
		"Mozilla/5.0 (Linux; Android 15; Pixel 9)":      "windows",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0)":      "windows",
	} {
		if got := newSetup(base, ua).System; got != want {
			t.Errorf("%s: %s, want %s", ua, got, want)
		}
	}
}

func TestConnectPageSetup(t *testing.T) {
	e := newEnv(t)
	get := func() string {
		w := e.do("GET", "/connect", reqOpt{user: e.learner})
		checkPage(t, "/connect", w, 200)
		return w.Body.String()
	}
	if b := get(); strings.Contains(b, "/download/") || !strings.Contains(b, "Downloads are not set up") {
		t.Error("without downloads the page must not offer them")
	}
	dir := t.TempDir()
	for _, x := range downloadNames {
		if err := os.WriteFile(filepath.Join(dir, x.File), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	e.srv.d.DownloadDir = dir
	b := get()
	for _, x := range []string{`id="coach"`, `id="tool"`, `id="code"`, "Set up the from-scratch learning tool", "PowerShell", "fromscratch-windows-$cpu.exe", "fromscratch-darwin-$cpu", "fromscratch-linux-$cpu", "/download/SHA256SUMS"} {
		if !strings.Contains(b, x) {
			t.Errorf("/connect: %q is missing", x)
		}
	}
}
