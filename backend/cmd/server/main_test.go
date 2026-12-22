package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/dharunashokkumar/from-scratch/backend/internal/config"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg/pgtest"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

func TestMain(m *testing.M) { pgtest.Main(m) }

func TestVersionAndUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"version"}, &out, &errb); code != 0 || strings.TrimSpace(out.String()) != version {
		t.Fatalf("version: %d %q", code, out.String())
	}
	out.Reset()
	if code := run([]string{"bogus"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "usage") {
		t.Fatalf("bogus: %d %q", code, errb.String())
	}
	t.Setenv("FS_CONTENT_DIR", "../../internal/content/testdata")
	out.Reset()
	if code := run([]string{"validate-content"}, &out, &errb); code != 0 {
		t.Fatalf("validate-content: %d %s", code, out.String())
	}
}

func TestServerSmoke(t *testing.T) {
	dbURL := pgtest.URL(t)
	t.Setenv("FS_DATABASE_URL", dbURL)
	t.Setenv("FS_CONTENT_DIR", "../../internal/content/testdata")
	t.Setenv("FS_UI_DIR", "../../../ui")
	t.Setenv("FS_D2_PATH", "/nonexistent/d2")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	a, err := newApp(ctx, cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	defer a.store.Close()
	srv := httptest.NewServer(a.handler)
	defer srv.Close()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	get := func(path string, hdr map[string]string) (*http.Response, string) {
		r, _ := http.NewRequest("GET", srv.URL+path, nil)
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res, string(b)
	}

	res, body := get("/healthz", nil)
	if res.StatusCode != 200 || !strings.Contains(body, `"status":"ok"`) || !strings.Contains(body, `"lessons":3`) {
		t.Fatalf("healthz: %d %s", res.StatusCode, body)
	}
	if res.Header.Get("Content-Security-Policy") == "" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security headers missing")
	}
	// D2 embeds its fonts as data: URLs; without this, labels overflow.
	if !strings.Contains(res.Header.Get("Content-Security-Policy"), "font-src 'self' data:") {
		t.Error("CSP blocks the fonts inside D2 diagrams")
	}
	if res, _ := get("/mcp", nil); res.StatusCode != 401 {
		t.Fatalf("mcp anon: %d", res.StatusCode)
	}
	if res, _ := get("/api/me", nil); res.StatusCode != 401 {
		t.Fatalf("me anon: %d", res.StatusCode)
	}

	// Register the owner through the web form.
	form := url.Values{"email": {"owner@x.dev"}, "name": {"Owner"}, "password": {"0123456789ab"}}
	res, err = client.PostForm(srv.URL+"/register", form)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("register: %d", res.StatusCode)
	}
	var sess string
	for _, c := range res.Cookies() {
		if c.Name == "fs_session" {
			sess = c.Value
		}
	}
	if sess == "" {
		t.Fatal("no session cookie")
	}
	if res, _ := get("/lessons/linux-files", map[string]string{"Cookie": "fs_session=" + sess}); res.StatusCode != 200 {
		t.Fatalf("lesson page: %d", res.StatusCode)
	}

	// create-token subcommand against the same database.
	var out, errb bytes.Buffer
	if code := run([]string{"create-token", "--email", "OWNER@x.dev", "--name", "smoke"}, &out, &errb); code != 0 {
		t.Fatalf("create-token: %d %s", code, errb.String())
	}
	tok := strings.TrimSpace(out.String())
	if !strings.HasPrefix(tok, "fst_") {
		t.Fatalf("token %q", tok)
	}
	bearer := map[string]string{"Authorization": "Bearer " + tok}
	res, body = get("/api/me", bearer)
	if res.StatusCode != 200 || !strings.Contains(body, `"role":"owner"`) {
		t.Fatalf("me: %d %s", res.StatusCode, body)
	}
	if res, body := get("/api/lessons/dsa-two-sum/lab", bearer); res.StatusCode != 200 || !strings.Contains(body, `"kind":"cpp"`) {
		t.Fatalf("lab: %d %s", res.StatusCode, body)
	}

	// Agent WebSocket through the full middleware stack.
	dctx, dcancel := context.WithTimeout(ctx, 10*time.Second)
	defer dcancel()
	c, _, err := websocket.Dial(dctx, "ws"+strings.TrimPrefix(srv.URL, "http")+protocol.PathAgentWS,
		&websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer " + tok}}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	_ = wsjson.Write(dctx, c, protocol.AgentMsg{Type: protocol.MsgHello, Version: "smoke"})
	me, _ := a.store.UserByEmail(ctx, "owner@x.dev")
	j := &store.Job{UserID: me.ID, Kind: store.JobAsk, Prompt: "hi"}
	if err := a.hub.Enqueue(ctx, j); err != nil {
		t.Fatal(err)
	}
	var m protocol.ServerMsg
	if err := wsjson.Read(dctx, c, &m); err != nil || m.Type != protocol.MsgJob || m.Job.ID != j.ID {
		t.Fatalf("job over ws: %v %+v", err, m)
	}
	_ = wsjson.Write(dctx, c, protocol.AgentMsg{Type: protocol.MsgOutput, JobID: j.ID, Chunk: "answer"})
	_ = wsjson.Write(dctx, c, protocol.AgentMsg{Type: protocol.MsgDone, JobID: j.ID, Status: "done"})
	for i := 0; ; i++ {
		res, body := get("/api/jobs/"+jsonInt(j.ID), bearer)
		if res.StatusCode == 200 && strings.Contains(body, `"status":"done"`) && strings.Contains(body, `"output":"answer"`) {
			break
		}
		if i > 200 {
			t.Fatalf("job never finished: %s", body)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func jsonInt(n int64) string { b, _ := json.Marshal(n); return string(b) }
