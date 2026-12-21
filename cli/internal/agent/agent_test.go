package agent

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

const streamScript = `#!/bin/bash
printf '%s\n' "$@" > "$FAKE_ARGS_FILE"
pwd > "$FAKE_PWD_FILE"
echo "${FROMSCRATCH_TOKEN:-none} ${FROMSCRATCH_JOB:-nojob} ${FROMSCRATCH_JOB_KIND:-nokind}" > "$FAKE_PWD_FILE.env"
echo '{"type":"system","subtype":"init","session_id":"s1"}'
echo '{"type":"assistant","message":{"content":[{"type":"text","text":"Hello learner."}]}}'
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"mcp__fromscratch__my_state","input":{}}]}}'
echo '{"type":"user","message":{"content":[{"type":"tool_result","content":"ok"}]}}'
echo '{"type":"assistant","message":{"content":[{"type":"text","text":"Here is a diagram."}]}}'
echo 'plain line'
echo '{"type":"result","subtype":"success","is_error":false,"result":"Here is a diagram."}'
`

const slowScript = `#!/bin/bash
echo $$ > "$FAKE_PID_FILE"
echo '{"type":"assistant","message":{"content":[{"type":"text","text":"working"}]}}'
sleep 30
echo '{"type":"result","subtype":"success","is_error":false,"result":"late"}'
`

const errorScript = `#!/bin/bash
echo '{"type":"result","subtype":"error_max_turns","is_error":true,"result":"max turns reached"}'
exit 1
`

func writeScript(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func workspace(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, ".mcp.json"), []byte(`{}`), 0o600)
	return d
}

// fakeServer runs fn for each accepted agent connection; every AgentMsg read
// by the helper is pushed to msgs.
type fakeServer struct {
	srv   *httptest.Server
	msgs  chan protocol.AgentMsg
	conns atomic.Int32
}

func newFakeServer(t *testing.T, fn func(ctx context.Context, n int, c *websocket.Conn, read func() (protocol.AgentMsg, error))) *fakeServer {
	f := &fakeServer{msgs: make(chan protocol.AgentMsg, 100)}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != protocol.PathAgentWS {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer good" {
			http.Error(w, "nope", http.StatusUnauthorized)
			return
		}
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		n := int(f.conns.Add(1))
		read := func() (protocol.AgentMsg, error) {
			var m protocol.AgentMsg
			err := wsjson.Read(r.Context(), c, &m)
			if err == nil {
				f.msgs <- m
			}
			return m, err
		}
		fn(r.Context(), n, c, read)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeServer) next(t *testing.T) protocol.AgentMsg {
	t.Helper()
	select {
	case m := <-f.msgs:
		return m
	case <-time.After(15 * time.Second):
		t.Fatal("timeout waiting for agent message")
		return protocol.AgentMsg{}
	}
}

func startAgent(t *testing.T, cfg Config) (cancel func() error) {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	if cfg.Logger == nil {
		cfg.Logger = log.New(io.Discard, "", 0)
	}
	go func() { errc <- Run(ctx, cfg) }()
	return func() error {
		stop()
		select {
		case err := <-errc:
			return err
		case <-time.After(10 * time.Second):
			return errors.New("agent did not stop")
		}
	}
}

// pumpUntilDone reads messages for the rest of the connection.
func pump(read func() (protocol.AgentMsg, error)) {
	for {
		if _, err := read(); err != nil {
			return
		}
	}
}

func TestAgentRunsJobAndStreams(t *testing.T) {
	tmp := t.TempDir()
	argsFile, pwdFile := filepath.Join(tmp, "args"), filepath.Join(tmp, "pwd")
	t.Setenv("FAKE_ARGS_FILE", argsFile)
	t.Setenv("FAKE_PWD_FILE", pwdFile)
	t.Setenv("FROMSCRATCH_TOKEN", "should-not-leak")
	t.Setenv("FROMSCRATCH_JOB_KIND", "stale")
	ws := workspace(t)
	f := newFakeServer(t, func(ctx context.Context, n int, c *websocket.Conn, read func() (protocol.AgentMsg, error)) {
		if _, err := read(); err != nil { // hello
			return
		}
		wsjson.Write(ctx, c, protocol.ServerMsg{Type: protocol.MsgPing})
		wsjson.Write(ctx, c, protocol.ServerMsg{Type: protocol.MsgJob, Job: &protocol.JobMsg{ID: 7, Kind: "explain-deeper", Prompt: "--explain pipes; rm -rf / $(whoami)"}})
		pump(read)
	})
	stop := startAgent(t, Config{ServerURL: f.srv.URL, Token: "good", Workspace: ws, ClaudePath: writeScript(t, streamScript), Version: "test", MaxTurns: 4})

	hello := f.next(t)
	if hello.Type != protocol.MsgHello || hello.Version != "test" || hello.Workspace != ws {
		t.Fatalf("hello %+v", hello)
	}
	var chunks []string
	sawPong := false
	for {
		m := f.next(t)
		if m.Type == protocol.MsgPong {
			sawPong = true
			continue
		}
		if m.Type == protocol.MsgOutput {
			if m.JobID != 7 {
				t.Fatalf("job id %d", m.JobID)
			}
			chunks = append(chunks, m.Chunk)
			continue
		}
		if m.Type == protocol.MsgDone {
			if m.Status != "done" || m.Error != "" || m.JobID != 7 {
				t.Fatalf("done %+v", m)
			}
			break
		}
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if !sawPong {
		t.Error("no pong")
	}
	got := strings.Join(chunks, "")
	want := "Hello learner.\n[tool: mcp__fromscratch__my_state]\nHere is a diagram.plain line\n"
	if got != want {
		t.Fatalf("output %q\nwant   %q", got, want)
	}
	args, _ := os.ReadFile(argsFile)
	wantArgs := "-p\n --explain pipes; rm -rf / $(whoami)\n--output-format\nstream-json\n--verbose\n--max-turns\n4\n" +
		"--allowedTools\nRead Grep Glob mcp__fromscratch__get_lesson mcp__fromscratch__search_lessons mcp__fromscratch__my_state mcp__fromscratch__my_history\n" +
		"--permission-mode\ndontAsk\n"
	if string(args) != wantArgs {
		t.Fatalf("args %q\nwant %q", args, wantArgs)
	}
	if e, _ := os.ReadFile(pwdFile + ".env"); strings.TrimSpace(string(e)) != "none 7 explain-deeper" {
		t.Fatalf("claude's env (want no token, job 7, kind explain-deeper): %q", e)
	}
	pwd, _ := os.ReadFile(pwdFile)
	if strings.TrimSpace(string(pwd)) != ws {
		t.Fatalf("pwd %q want %q", pwd, ws)
	}
}

func TestAgentCancelKillsProcess(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	t.Setenv("FAKE_PID_FILE", pidFile)
	f := newFakeServer(t, func(ctx context.Context, n int, c *websocket.Conn, read func() (protocol.AgentMsg, error)) {
		read() // hello
		wsjson.Write(ctx, c, protocol.ServerMsg{Type: protocol.MsgJob, Job: &protocol.JobMsg{ID: 9, Prompt: "slow"}})
		if m, err := read(); err != nil || m.Type != protocol.MsgOutput {
			return
		}
		// A second job while busy is refused.
		wsjson.Write(ctx, c, protocol.ServerMsg{Type: protocol.MsgJob, Job: &protocol.JobMsg{ID: 10, Prompt: "other"}})
		if _, err := read(); err != nil {
			return
		}
		wsjson.Write(ctx, c, protocol.ServerMsg{Type: protocol.MsgCancel, JobID: 9})
		pump(read)
	})
	stop := startAgent(t, Config{ServerURL: f.srv.URL, Token: "good", Workspace: workspace(t), ClaudePath: writeScript(t, slowScript), KillGrace: 200 * time.Millisecond})
	f.next(t) // hello
	if m := f.next(t); m.Type != protocol.MsgOutput || m.Chunk != "working" {
		t.Fatalf("first output %+v", m)
	}
	start := time.Now()
	busy := f.next(t)
	if busy.Type != protocol.MsgDone || busy.JobID != 10 || busy.Status != "failed" || !strings.Contains(busy.Error, "busy") {
		t.Fatalf("busy %+v", busy)
	}
	done := f.next(t)
	if done.Type != protocol.MsgDone || done.JobID != 9 || done.Status != "failed" || done.Error != "cancelled" {
		t.Fatalf("done %+v", done)
	}
	if time.Since(start) > 10*time.Second {
		t.Fatal("cancel took too long")
	}
	b, _ := os.ReadFile(pidFile)
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	if pid == 0 {
		t.Fatal("no pid")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("fake claude %d still alive: %v", pid, err)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

func TestAgentReportsClaudeError(t *testing.T) {
	f := newFakeServer(t, func(ctx context.Context, n int, c *websocket.Conn, read func() (protocol.AgentMsg, error)) {
		read()
		wsjson.Write(ctx, c, protocol.ServerMsg{Type: protocol.MsgJob, Job: &protocol.JobMsg{ID: 3, Prompt: "x"}})
		pump(read)
	})
	stop := startAgent(t, Config{ServerURL: f.srv.URL, Token: "good", Workspace: workspace(t), ClaudePath: writeScript(t, errorScript)})
	f.next(t)
	m := f.next(t)
	if m.Type != protocol.MsgDone || m.Status != "failed" || !strings.Contains(m.Error, "max turns reached") {
		t.Fatalf("%+v", m)
	}
	stop()
}

func TestAgentReconnects(t *testing.T) {
	f := newFakeServer(t, func(ctx context.Context, n int, c *websocket.Conn, read func() (protocol.AgentMsg, error)) {
		read()
		if n == 1 {
			c.Close(websocket.StatusGoingAway, "restart")
			return
		}
		pump(read)
	})
	stop := startAgent(t, Config{ServerURL: f.srv.URL, Token: "good", Workspace: workspace(t), ClaudePath: writeScript(t, streamScript), MinBackoff: 20 * time.Millisecond, MaxBackoff: 50 * time.Millisecond})
	if m := f.next(t); m.Type != protocol.MsgHello {
		t.Fatal(m)
	}
	if m := f.next(t); m.Type != protocol.MsgHello {
		t.Fatal(m)
	}
	if f.conns.Load() < 2 {
		t.Fatal("no reconnect")
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

func TestAgentBadTokenIsFatal(t *testing.T) {
	f := newFakeServer(t, func(ctx context.Context, n int, c *websocket.Conn, read func() (protocol.AgentMsg, error)) {})
	err := Run(context.Background(), Config{ServerURL: f.srv.URL, Token: "bad", Workspace: workspace(t), ClaudePath: writeScript(t, streamScript), Logger: log.New(io.Discard, "", 0)})
	var fe *FatalError
	if !errors.As(err, &fe) || !strings.Contains(err.Error(), "401") {
		t.Fatalf("got %v", err)
	}
}

func TestAgentNeedsWorkspace(t *testing.T) {
	err := Run(context.Background(), Config{ServerURL: "http://x", Token: "t", Workspace: t.TempDir(), ClaudePath: "/bin/true"})
	if err == nil || !strings.Contains(err.Error(), "fromscratch init") {
		t.Fatalf("got %v", err)
	}
}

func TestWSURLAndArgs(t *testing.T) {
	if u, _ := WSURL("https://learn.example/"); u != "wss://learn.example/api/agent/ws" {
		t.Fatal(u)
	}
	if u, _ := WSURL("http://localhost:8080"); u != "ws://localhost:8080/api/agent/ws" {
		t.Fatal(u)
	}
	if _, err := WSURL("ftp://x"); err == nil {
		t.Fatal("want error")
	}
	a := Args("hi", 0, true)
	if strings.Join(a, "|") != "-p|hi|--allowedTools|"+AllowedTools+"|--permission-mode|dontAsk" {
		t.Fatal(a)
	}
	// Prompts pass through unchanged (one argv element).
	p := "Explain deeper on linux-permissions: why does chmod 755 \"work\"?\nline 2"
	if a := Args(p, 0, false); a[1] != p {
		t.Fatalf("%q", a[1])
	}
	for in, want := range map[string]string{"stuck": "stuck", "make-lab": "make-lab", "": "unknown", "a=b": "unknown", "x\x00": "unknown"} {
		if got := safeKind(in); got != want {
			t.Fatalf("safeKind(%q) = %q", in, got)
		}
	}
}

func TestStreamParserDeltas(t *testing.T) {
	var p streamParser
	var out []string
	for _, l := range []string{
		`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Hel"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"lo"}}}`,
		`{"type":"assistant","message":{"content":[{"type":"text","text":"Hello"}]}}`,
		`{"type":"result","is_error":false,"result":"Hello"}`,
	} {
		out = append(out, p.Line(l)...)
	}
	if strings.Join(out, "") != "Hello" {
		t.Fatalf("%q", out)
	}
	// Only a result: forward it.
	var q streamParser
	if got := q.Line(`{"type":"result","is_error":false,"result":"only result"}`); len(got) != 1 || got[0] != "only result" {
		t.Fatalf("%q", got)
	}
}
