package config

import (
	"os"
	"path/filepath"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestSaveLoadModes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fromscratch")
	p := filepath.Join(dir, "config.json")
	if err := Save(p, &Config{Server: "http://x", Token: "tok", Email: "a@b"}); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(p)
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("file mode %v", st.Mode().Perm())
	}
	dst, _ := os.Stat(dir)
	if dst.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode %v", dst.Mode().Perm())
	}
	c, err := Load(p)
	if err != nil || c.Token != "tok" || c.Email != "a@b" {
		t.Fatalf("load: %+v %v", c, err)
	}
	c, err = Load(filepath.Join(dir, "missing.json"))
	if err != nil || c.Token != "" {
		t.Fatalf("missing: %+v %v", c, err)
	}
}

func TestPathXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
	p, _ := Path()
	if p != "/tmp/xdg/fromscratch/config.json" {
		t.Fatal(p)
	}
}

func TestResolve(t *testing.T) {
	c := &Config{Server: "https://learn.example/", Token: "saved", Email: "me@x"}
	r, err := Resolve(c, "", env(nil))
	if err != nil || r.Server != "https://learn.example" || r.Token != "saved" || r.TokenSource != "config" {
		t.Fatalf("%+v %v", r, err)
	}
	// Flag wins; the saved token is not sent to another server.
	r, _ = Resolve(c, "http://other:8080", env(nil))
	if r.Server != "http://other:8080" || r.Token != "" {
		t.Fatalf("%+v", r)
	}
	// Env server beats config; env token is used anywhere.
	r, _ = Resolve(c, "", env(map[string]string{EnvServer: "http://envsrv", EnvToken: "envtok"}))
	if r.Server != "http://envsrv" || r.Token != "envtok" || r.TokenSource != "env" {
		t.Fatalf("%+v", r)
	}
	r, _ = Resolve(&Config{}, "", env(nil))
	if r.Server != DefaultServer || r.Token != "" {
		t.Fatalf("%+v", r)
	}
	if _, err := Resolve(&Config{}, "ftp://x", env(nil)); err == nil {
		t.Fatal("want scheme error")
	}
}
