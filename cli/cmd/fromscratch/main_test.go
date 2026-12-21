package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

func TestParseInterspersed(t *testing.T) {
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	keep := fs.Bool("keep", false, "")
	dir := fs.String("dir", "", "")
	pos, err := parse(fs, []string{"lesson-1", "--keep", "--dir", "/tmp/d", "--", "--literal"})
	if err != nil || !*keep || *dir != "/tmp/d" || strings.Join(pos, ",") != "lesson-1,--literal" {
		t.Fatalf("%v %v %v %q", pos, err, *keep, *dir)
	}
}

func TestLoginWhoamiInitLogout(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+protocol.PathDeviceCode, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(protocol.DeviceCodeResponse{DeviceCode: "d", UserCode: "WXYZ-1234", VerificationURI: "/device", ExpiresIn: 60, Interval: 1})
	})
	mux.HandleFunc("POST "+protocol.PathDeviceToken, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(protocol.TokenResponse{AccessToken: "tok-1", TokenType: "Bearer", User: protocol.Me{Email: "me@example.com"}})
	})
	mux.HandleFunc("GET "+protocol.PathMe, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok-1" {
			w.WriteHeader(401)
			return
		}
		json.NewEncoder(w).Encode(protocol.Me{ID: 1, Email: "me@example.com", Name: "Me", Role: "owner"})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cfgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgHome)
	t.Setenv("FROMSCRATCH_TOKEN", "")
	t.Setenv("FROMSCRATCH_SERVER", "")
	t.Setenv("FROMSCRATCH_KIT", "")
	var out, errb bytes.Buffer
	if code := run([]string{"--server", srv.URL, "login", "--name", "test"}, &out, &errb); code != 0 {
		t.Fatalf("login %d: %s %s", code, out.String(), errb.String())
	}
	if !strings.Contains(out.String(), "WXYZ-1234") || !strings.Contains(out.String(), srv.URL+"/device") || !strings.Contains(out.String(), "Logged in as me@example.com") {
		t.Fatal(out.String())
	}
	st, err := os.Stat(filepath.Join(cfgHome, "fromscratch", "config.json"))
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("config %v %v", st, err)
	}

	out.Reset()
	// Server comes from the saved config now.
	if code := run([]string{"whoami"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "me@example.com (Me, role owner)") {
		t.Fatalf("whoami %d %s %s", code, out.String(), errb.String())
	}

	ws := filepath.Join(t.TempDir(), "ws")
	out.Reset()
	if code := run([]string{"init", ws}, &out, &errb); code != 0 {
		t.Fatalf("init %d %s", code, errb.String())
	}
	b, _ := os.ReadFile(filepath.Join(ws, ".mcp.json"))
	if !strings.Contains(string(b), srv.URL+"/mcp") || !strings.Contains(string(b), "Bearer tok-1") {
		t.Fatalf(".mcp.json %s", b)
	}
	errb.Reset()
	if code := run([]string{"init", ws}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "--force") {
		t.Fatalf("second init %d %s", code, errb.String())
	}

	out.Reset()
	if code := run([]string{"logout"}, &out, &errb); code != 0 {
		t.Fatal(code)
	}
	errb.Reset()
	if code := run([]string{"whoami"}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "not logged in") {
		t.Fatalf("whoami after logout %d %s", code, errb.String())
	}
}

func TestUsageAndVersion(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 2 {
		t.Fatal(code)
	}
	if code := run([]string{"nope"}, &out, &errb); code != 2 {
		t.Fatal(code)
	}
	out.Reset()
	if code := run([]string{"version"}, &out, &errb); code != 0 || !strings.HasPrefix(out.String(), "fromscratch dev") {
		t.Fatal(out.String())
	}
	if code := run([]string{"lab", "--help"}, &out, &errb); code != 0 {
		t.Fatal(code)
	}
}
