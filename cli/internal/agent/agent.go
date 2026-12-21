// Package agent is `fromscratch agent`: it keeps a WebSocket open to the
// server (protocol.PathAgentWS) and runs website jobs with the learner's own
// Claude Code:
//
//	claude -p <prompt> --output-format stream-json --verbose [--max-turns N] \
//	  --allowedTools "<AllowedTools>" --permission-mode dontAsk
//
// in the learner workspace, with FROMSCRATCH_JOB=<id> and
// FROMSCRATCH_JOB_KIND=<kind> in its environment (FROMSCRATCH_TOKEN removed). It never runs anything but the claude binary
// (exec with an argument list, no shell). One job at a time; output is
// streamed back as protocol "output" chunks and ends with "done".
package agent

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// Config for Run.
type Config struct {
	ServerURL  string
	Token      string
	Workspace  string // learner workspace; must contain .mcp.json
	ClaudePath string // default "claude" from PATH
	MaxTurns   int    // 0 = claude's default
	Plain      bool   // plain `claude -p <prompt>` output instead of stream-json
	Version    string
	Logger     *log.Logger
	HTTPClient *http.Client
	// Backoff bounds for reconnects (default 1s..60s).
	MinBackoff, MaxBackoff time.Duration
	// KillGrace is how long claude gets after SIGTERM before SIGKILL.
	KillGrace time.Duration
}

// FatalError stops the reconnect loop (bad token, bad workspace).
type FatalError struct{ Err error }

func (e *FatalError) Error() string { return e.Err.Error() }
func (e *FatalError) Unwrap() error { return e.Err }

// CheckWorkspace verifies the workspace exists and was set up by init.
func CheckWorkspace(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(abs, ".mcp.json")); err != nil {
		return "", fmt.Errorf("%s is not a learner workspace (no .mcp.json); run `fromscratch init %s` first, or pass --dir", abs, dir)
	}
	return abs, nil
}

// WSURL turns http(s)://host into ws(s)://host/api/agent/ws.
func WSURL(server string) (string, error) {
	s := strings.TrimRight(server, "/")
	switch {
	case strings.HasPrefix(s, "https://"):
		s = "wss://" + strings.TrimPrefix(s, "https://")
	case strings.HasPrefix(s, "http://"):
		s = "ws://" + strings.TrimPrefix(s, "http://")
	default:
		return "", fmt.Errorf("server URL must be http:// or https:// (got %q)", server)
	}
	return s + protocol.PathAgentWS, nil
}

func (c *Config) defaults() {
	if c.ClaudePath == "" {
		c.ClaudePath = "claude"
	}
	if c.Logger == nil {
		c.Logger = log.New(os.Stderr, "fromscratch agent: ", log.LstdFlags)
	}
	if c.MinBackoff <= 0 {
		c.MinBackoff = time.Second
	}
	if c.MaxBackoff <= 0 {
		c.MaxBackoff = 60 * time.Second
	}
	if c.KillGrace <= 0 {
		c.KillGrace = 3 * time.Second
	}
}

// Run connects and serves jobs until ctx is cancelled (returns nil) or a
// fatal error happens.
func Run(ctx context.Context, cfg Config) error {
	cfg.defaults()
	ws, err := CheckWorkspace(cfg.Workspace)
	if err != nil {
		return &FatalError{err}
	}
	cfg.Workspace = ws
	if cfg.Token == "" {
		return &FatalError{errors.New("not logged in: run `fromscratch login` first")}
	}
	if _, err := exec.LookPath(cfg.ClaudePath); err != nil {
		return &FatalError{fmt.Errorf("claude binary %q not found: install Claude Code or pass --claude PATH", cfg.ClaudePath)}
	}
	u, err := WSURL(cfg.ServerURL)
	if err != nil {
		return &FatalError{err}
	}
	backoff := cfg.MinBackoff
	for {
		start := time.Now()
		err := session(ctx, &cfg, u)
		if ctx.Err() != nil {
			return nil
		}
		var fe *FatalError
		if errors.As(err, &fe) {
			return err
		}
		if time.Since(start) > 30*time.Second {
			backoff = cfg.MinBackoff // it was a healthy connection
		}
		// Full jitter in [backoff/2, backoff].
		wait := backoff/2 + time.Duration(rand.Int64N(int64(backoff/2)+1))
		cfg.Logger.Printf("disconnected (%v); reconnecting in %s", err, wait.Round(100*time.Millisecond))
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return nil
		case <-t.C:
		}
		backoff *= 2
		if backoff > cfg.MaxBackoff {
			backoff = cfg.MaxBackoff
		}
	}
}

type conn struct {
	ws *websocket.Conn
	mu sync.Mutex
}

func (c *conn) send(ctx context.Context, m protocol.AgentMsg) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return wsjson.Write(wctx, c.ws, m)
}

type running struct {
	id     int64
	cancel context.CancelFunc
	done   chan struct{}
	// cancelled is set when the server asked to cancel.
	cancelled bool
}

func session(ctx context.Context, cfg *Config, u string) error {
	hdr := http.Header{}
	hdr.Set("Authorization", "Bearer "+cfg.Token)
	hdr.Set("User-Agent", "fromscratch-cli/"+cfg.Version)
	dctx, dcancel := context.WithTimeout(ctx, 20*time.Second)
	ws, resp, err := websocket.Dial(dctx, u, &websocket.DialOptions{HTTPHeader: hdr, HTTPClient: cfg.HTTPClient})
	dcancel()
	if err != nil {
		if resp != nil && (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden) {
			return &FatalError{fmt.Errorf("server rejected the token (HTTP %d): run `fromscratch login`", resp.StatusCode)}
		}
		return err
	}
	defer ws.CloseNow()
	ws.SetReadLimit(8 << 20)
	c := &conn{ws: ws}

	sctx, scancel := context.WithCancel(ctx)
	defer scancel()

	if err := c.send(sctx, protocol.AgentMsg{Type: protocol.MsgHello, Version: cfg.Version, Workspace: cfg.Workspace}); err != nil {
		return err
	}
	cfg.Logger.Printf("connected to %s (workspace %s)", cfg.ServerURL, cfg.Workspace)

	// Keepalive: tunnels and proxies drop idle WebSockets.
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-sctx.Done():
				return
			case <-t.C:
				pctx, pcancel := context.WithTimeout(sctx, 15*time.Second)
				err := ws.Ping(pctx)
				pcancel()
				if err != nil && sctx.Err() == nil {
					cfg.Logger.Printf("keepalive failed: %v", err)
					ws.CloseNow()
					return
				}
			}
		}
	}()

	var mu sync.Mutex
	var cur *running
	defer func() {
		mu.Lock()
		r := cur
		mu.Unlock()
		if r != nil {
			cfg.Logger.Printf("connection lost: stopping job %d", r.id)
			r.cancel()
			<-r.done
		}
	}()

	for {
		var m protocol.ServerMsg
		if err := wsjson.Read(sctx, ws, &m); err != nil {
			if ctx.Err() != nil {
				ws.Close(websocket.StatusNormalClosure, "agent stopping")
			}
			return err
		}
		switch m.Type {
		case protocol.MsgPing:
			_ = c.send(sctx, protocol.AgentMsg{Type: protocol.MsgPong})
		case protocol.MsgPong:
		case protocol.MsgJob:
			if m.Job == nil {
				cfg.Logger.Printf("job message without job; ignored")
				continue
			}
			job := *m.Job
			mu.Lock()
			if cur != nil {
				busy := cur.id
				mu.Unlock()
				_ = c.send(sctx, protocol.AgentMsg{Type: protocol.MsgDone, JobID: job.ID, Status: "failed", Error: fmt.Sprintf("agent is busy with job %d", busy)})
				continue
			}
			jctx, jcancel := context.WithCancel(sctx)
			r := &running{id: job.ID, cancel: jcancel, done: make(chan struct{})}
			cur = r
			mu.Unlock()
			go func() {
				defer close(r.done)
				defer jcancel()
				status, errMsg := runJob(jctx, cfg, job, func(chunk string) {
					if err := c.send(sctx, protocol.AgentMsg{Type: protocol.MsgOutput, JobID: job.ID, Chunk: chunk}); err != nil {
						cfg.Logger.Printf("job %d: send output: %v", job.ID, err)
					}
				})
				mu.Lock()
				if r.cancelled {
					status, errMsg = "failed", "cancelled"
				}
				cur = nil
				mu.Unlock()
				cfg.Logger.Printf("job %d: %s %s", job.ID, status, errMsg)
				if err := c.send(sctx, protocol.AgentMsg{Type: protocol.MsgDone, JobID: job.ID, Status: status, Error: errMsg}); err != nil {
					cfg.Logger.Printf("job %d: send done: %v", job.ID, err)
				}
			}()
		case protocol.MsgCancel:
			mu.Lock()
			if cur != nil && (m.JobID == 0 || m.JobID == cur.id) {
				cfg.Logger.Printf("job %d: cancel requested", cur.id)
				cur.cancelled = true
				cur.cancel()
			}
			mu.Unlock()
		default:
			cfg.Logger.Printf("unknown message type %q; ignored", m.Type)
		}
	}
}

// AllowedTools is what a website job may use: read the workspace and the
// read-only platform tools. `claude -p` never shows the workspace trust
// dialog, so the project's permissions.allow does not apply there; this list
// plus --permission-mode dontAsk (deny anything not allowed) is the whole
// permission set of a job. One argument value, space-separated (claude
// accepts comma or space separated lists).
const AllowedTools = "Read Grep Glob mcp__fromscratch__get_lesson mcp__fromscratch__search_lessons mcp__fromscratch__my_state mcp__fromscratch__my_history"

// PermissionMode for jobs: never prompt, deny what is not allowed.
const PermissionMode = "dontAsk"

// Args returns the claude argument list for a prompt. The prompt is one
// argv element (never passed through a shell) and is passed through
// unchanged, except that a leading "-" would be read as a flag, so such
// prompts get a leading space. The prompt comes right after -p, before the
// variadic --allowedTools, so it can never be taken as a tool name.
func Args(prompt string, maxTurns int, plain bool) []string {
	if strings.HasPrefix(prompt, "-") {
		prompt = " " + prompt
	}
	args := []string{"-p", prompt}
	if !plain {
		args = append(args, "--output-format", "stream-json", "--verbose")
	}
	if maxTurns > 0 {
		args = append(args, "--max-turns", strconv.Itoa(maxTurns))
	}
	return append(args, "--allowedTools", AllowedTools, "--permission-mode", PermissionMode)
}

// Job environment variables (read by the learner kit's hooks).
const (
	EnvJob     = "FROMSCRATCH_JOB"
	EnvJobKind = "FROMSCRATCH_JOB_KIND"
)

// safeKind keeps a job kind usable as an env value ("unknown" otherwise).
func safeKind(k string) string {
	if k == "" || len(k) > 64 {
		return "unknown"
	}
	for _, r := range k {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return "unknown"
		}
	}
	return k
}

// childEnv is the agent's environment without the API token (and without any
// inherited job variables), plus FROMSCRATCH_JOB and FROMSCRATCH_JOB_KIND.
func childEnv(job protocol.JobMsg) []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "FROMSCRATCH_TOKEN=") || strings.HasPrefix(kv, EnvJob+"=") || strings.HasPrefix(kv, EnvJobKind+"=") {
			continue
		}
		env = append(env, kv)
	}
	return append(env, EnvJob+"="+strconv.FormatInt(job.ID, 10), EnvJobKind+"="+safeKind(job.Kind))
}

// tailBuffer keeps the last n bytes written.
type tailBuffer struct {
	mu  sync.Mutex
	n   int
	buf []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.n {
		t.buf = t.buf[len(t.buf)-t.n:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.buf))
}

// runJob runs claude for one job and returns ("done"|"failed", error text).
func runJob(ctx context.Context, cfg *Config, job protocol.JobMsg, emit func(string)) (string, string) {
	if strings.TrimSpace(job.Prompt) == "" {
		return "failed", "empty prompt"
	}
	cmd := exec.Command(cfg.ClaudePath, Args(job.Prompt, cfg.MaxTurns, cfg.Plain)...)
	cmd.Dir = cfg.Workspace
	cmd.Env = childEnv(job)
	cmd.Stdin = nil // /dev/null
	stderr := &tailBuffer{n: 4096}
	cmd.Stderr = stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "failed", err.Error()
	}
	setProcessGroup(cmd)
	cfg.Logger.Printf("job %d (%s): running %s in %s", job.ID, job.Kind, cfg.ClaudePath, cfg.Workspace)
	if err := cmd.Start(); err != nil {
		return "failed", fmt.Sprintf("start claude: %v", err)
	}

	// Kill the whole process group when the job is cancelled.
	exited := make(chan struct{})
	go func() {
		select {
		case <-exited:
		case <-ctx.Done():
			signalGroup(cmd, false)
			select {
			case <-exited:
			case <-time.After(cfg.KillGrace):
				signalGroup(cmd, true)
			}
		}
	}()

	var p streamParser
	if cfg.Plain {
		buf := make([]byte, 4096)
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				emit(string(buf[:n]))
			}
			if err != nil {
				break
			}
		}
	} else {
		br := bufio.NewReaderSize(stdout, 64<<10)
		for {
			line, err := br.ReadString('\n')
			if line != "" {
				for _, ch := range p.Line(strings.TrimRight(line, "\r\n")) {
					emit(ch)
				}
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					cfg.Logger.Printf("job %d: read output: %v", job.ID, err)
				}
				break
			}
		}
	}
	waitErr := cmd.Wait()
	close(exited)
	// Make sure no child of claude outlives the job.
	signalGroup(cmd, true)

	if ctx.Err() != nil {
		return "failed", "cancelled"
	}
	if waitErr != nil {
		msg := fmt.Sprintf("claude exited: %v", waitErr)
		if p.IsError && p.ResultText != "" {
			msg += ": " + p.ResultText
		} else if s := stderr.String(); s != "" {
			msg += ": " + s
		}
		return "failed", msg
	}
	if p.GotResult && p.IsError {
		if p.ResultText == "" {
			return "failed", "claude reported an error"
		}
		return "failed", p.ResultText
	}
	return "done", ""
}
