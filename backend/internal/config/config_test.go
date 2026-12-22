package config

import (
	"log/slog"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != ":8080" || c.ContentDir != "./content" || c.BaseURL != "http://localhost:8080" || c.UIDir != "./ui" {
		t.Fatalf("defaults: %+v", c)
	}
	if c.CookieSecure {
		t.Fatal("http base URL must default to insecure cookies")
	}
	if c.Registration != RegistrationFirstOnly || c.LogLevel != slog.LevelInfo || c.Secret != nil || c.OwnerSignup {
		t.Fatalf("defaults: %+v", c)
	}
	if c.RequireDatabase() == nil {
		t.Fatal("RequireDatabase should fail without FS_DATABASE_URL")
	}
}

func TestValues(t *testing.T) {
	c, err := load(env(map[string]string{
		"FS_BASE_URL":     "https://prep.example.com/",
		"FS_DATABASE_URL": "postgres://x",
		"FS_REGISTRATION": "open",
		"FS_LOG_LEVEL":    "debug",
		"FS_DEV":          "1",

		"FS_ALLOW_OWNER_SIGNUP": "true",

		"FS_SECRET": strings.Repeat("ab", 32),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.BaseURL != "https://prep.example.com" || !c.CookieSecure || !c.Dev || !c.OwnerSignup || c.Registration != "open" || c.LogLevel != slog.LevelDebug || len(c.Secret) != 32 {
		t.Fatalf("got %+v", c)
	}
	if c.RequireDatabase() != nil {
		t.Fatal("db set")
	}
	c, err = load(env(map[string]string{"FS_BASE_URL": "https://x.dev", "FS_COOKIE_SECURE": "false"}))
	if err != nil || c.CookieSecure {
		t.Fatalf("override: %v %+v", err, c)
	}
}

func TestErrors(t *testing.T) {
	for _, m := range []map[string]string{
		{"FS_REGISTRATION": "sometimes"},
		{"FS_LOG_LEVEL": "loud"},
		{"FS_SECRET": "zz"},
		{"FS_SECRET": "abcd"},
		{"FS_BASE_URL": "ftp://x"},
		{"FS_DEV": "maybe"},
		{"FS_ALLOW_OWNER_SIGNUP": "maybe"},
	} {
		if _, err := load(env(m)); err == nil {
			t.Errorf("%v: want error", m)
		}
	}
}
