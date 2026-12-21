package jobs

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

type env struct {
	t   *testing.T
	st  *mem.Store
	hub *MemHub
	srv *httptest.Server
	uid int64
}

func setup(t *testing.T) *env {
	t.Helper()
	st := mem.New()
	u := &store.User{Email: "a@x.dev", Name: "A", PasswordHash: "x", Role: store.RoleOwner}
	if err := st.CreateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	h := NewHub(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	// Fake auth: every request is user u (the real route uses auth.RequireUser).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			h.AgentHandler().ServeHTTP(w, r)
			return
		}
		h.AgentHandler().ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), u)))
	}))
	t.Cleanup(srv.Close)
	return &env{t: t, st: st, hub: h, srv: srv, uid: u.ID}
}

type fakeAgent struct {
	t    *testing.T
	conn *websocket.Conn
	in   chan protocol.ServerMsg
}

func (e *env) dial() *fakeAgent {
	e.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(e.srv.URL, "http")
	c, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer x"}}})
	if err != nil {
		e.t.Fatal(err)
	}
	a := &fakeAgent{t: e.t, conn: c, in: make(chan protocol.ServerMsg, 16)}
	go func() {
		defer close(a.in)
		for {
			var m protocol.ServerMsg
			if err := wsjson.Read(context.Background(), c, &m); err != nil {
				return
			}
			a.in <- m
		}
	}()
	a.send(protocol.AgentMsg{Type: protocol.MsgHello, Version: "test"})
	return a
}

func (a *fakeAgent) send(m protocol.AgentMsg) {
	a.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, a.conn, m); err != nil {
		a.t.Fatal(err)
	}
}

func (a *fakeAgent) next() protocol.ServerMsg {
	a.t.Helper()
	select {
	case m, ok := <-a.in:
		if !ok {
			a.t.Fatal("agent connection closed")
		}
		return m
	case <-time.After(5 * time.Second):
		a.t.Fatal("timeout waiting for server message")
	}
	return protocol.ServerMsg{}
}

func (a *fakeAgent) none(d time.Duration) {
	a.t.Helper()
	select {
	case m, ok := <-a.in:
		if ok {
			a.t.Fatalf("unexpected message %+v", m)
		}
	case <-time.After(d):
	}
}

func (a *fakeAgent) close() { a.conn.Close(websocket.StatusNormalClosure, "bye") }

func (e *env) enqueue(prompt string) *store.Job {
	e.t.Helper()
	j := &store.Job{UserID: e.uid, Kind: store.JobAsk, Prompt: prompt}
	if err := e.hub.Enqueue(context.Background(), j); err != nil {
		e.t.Fatal(err)
	}
	return j
}

func (e *env) waitStatus(id int64, want store.JobStatus) *store.Job {
	e.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		j, err := e.st.GetJob(context.Background(), e.uid, id)
		if err != nil {
			e.t.Fatal(err)
		}
		if j.Status == want {
			return j
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("job %d status %s, want %s", id, j.Status, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func recv(t *testing.T, ch <-chan Event) (Event, bool) {
	t.Helper()
	select {
	case ev, ok := <-ch:
		return ev, ok
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for event")
	}
	return Event{}, false
}

func waitOnline(t *testing.T, h *MemHub, uid int64, want bool) {
	t.Helper()
	for i := 0; i < 500; i++ {
		if h.AgentOnline(uid) == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("AgentOnline != %v", want)
}

func TestJobFlow(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	if e.hub.AgentOnline(e.uid) {
		t.Fatal("online before connect")
	}
	j := e.enqueue("explain pipes")
	ch, cancel, err := e.hub.Subscribe(ctx, e.uid, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	if ev, _ := recv(t, ch); ev.Status != store.JobQueued || ev.Chunk != "" || ev.Done {
		t.Fatalf("replay %+v", ev)
	}
	if _, _, err := e.hub.Subscribe(ctx, e.uid+99, j.ID); err == nil {
		t.Fatal("other user subscribed")
	}

	a := e.dial()
	defer a.close()
	m := a.next()
	if m.Type != protocol.MsgJob || m.Job.ID != j.ID || m.Job.Prompt != "explain pipes" || m.Job.Kind != store.JobAsk {
		t.Fatalf("job msg %+v", m)
	}
	if !e.hub.AgentOnline(e.uid) {
		t.Fatal("not online")
	}
	e.waitStatus(j.ID, store.JobRunning)

	a.send(protocol.AgentMsg{Type: protocol.MsgOutput, JobID: j.ID, Chunk: "hello "})
	a.send(protocol.AgentMsg{Type: protocol.MsgOutput, JobID: 9999, Chunk: "ignored"})
	a.send(protocol.AgentMsg{Type: protocol.MsgOutput, JobID: j.ID, Chunk: "world"})
	var got string
	for got != "hello world" {
		ev, ok := recv(t, ch)
		if !ok || ev.Done {
			t.Fatalf("early end %+v", ev)
		}
		got += ev.Chunk
	}
	// A late subscriber gets the output so far as its first event.
	ch2, cancel2, err := e.hub.Subscribe(ctx, e.uid, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel2()
	if ev, _ := recv(t, ch2); ev.Chunk != "hello world" || ev.Status != store.JobRunning {
		t.Fatalf("late replay %+v", ev)
	}

	a.send(protocol.AgentMsg{Type: protocol.MsgDone, JobID: j.ID, Status: "done"})
	ev, _ := recv(t, ch)
	if !ev.Done || ev.Status != store.JobDone {
		t.Fatalf("done event %+v", ev)
	}
	if _, ok := recv(t, ch); ok {
		t.Fatal("channel not closed after Done")
	}
	fin := e.waitStatus(j.ID, store.JobDone)
	if fin.Output != "hello world" {
		t.Fatalf("stored output %q", fin.Output)
	}
	// Subscribe to a finished job: one Done event with all output.
	ch3, _, _ := e.hub.Subscribe(ctx, e.uid, j.ID)
	if ev, _ := recv(t, ch3); !ev.Done || ev.Chunk != "hello world" {
		t.Fatalf("terminal replay %+v", ev)
	}
	if _, ok := recv(t, ch3); ok {
		t.Fatal("terminal channel not closed")
	}

	// Failed run.
	j2 := e.enqueue("second")
	if m := a.next(); m.Job == nil || m.Job.ID != j2.ID {
		t.Fatalf("second job %+v", m)
	}
	a.send(protocol.AgentMsg{Type: protocol.MsgDone, JobID: j2.ID, Status: "failed", Error: "claude not found"})
	if j := e.waitStatus(j2.ID, store.JobFailed); j.Error != "claude not found" {
		t.Fatalf("error %q", j.Error)
	}

	// App-level ping.
	a.send(protocol.AgentMsg{Type: protocol.MsgPing})
	if m := a.next(); m.Type != protocol.MsgPong {
		t.Fatalf("pong %+v", m)
	}
}

func TestOneJobAtATime(t *testing.T) {
	e := setup(t)
	a := e.dial()
	defer a.close()
	j1, j2 := e.enqueue("one"), e.enqueue("two")
	if m := a.next(); m.Job.ID != j1.ID {
		t.Fatalf("first %+v", m.Job)
	}
	a.none(200 * time.Millisecond)
	if j, _ := e.st.GetJob(context.Background(), e.uid, j2.ID); j.Status != store.JobQueued {
		t.Fatalf("second job status %s while first runs", j.Status)
	}
	a.send(protocol.AgentMsg{Type: protocol.MsgDone, JobID: j1.ID, Status: "done"})
	if m := a.next(); m.Job.ID != j2.ID {
		t.Fatalf("second %+v", m.Job)
	}
}

func TestDisconnectRequeues(t *testing.T) {
	e := setup(t)
	j := e.enqueue("long job")
	a := e.dial()
	if m := a.next(); m.Job.ID != j.ID {
		t.Fatal("no job")
	}
	a.send(protocol.AgentMsg{Type: protocol.MsgOutput, JobID: j.ID, Chunk: "partial"})
	e.waitStatus(j.ID, store.JobRunning)
	time.Sleep(50 * time.Millisecond)
	a.close()
	waitOnline(t, e.hub, e.uid, false)

	b := e.dial()
	defer b.close()
	m := b.next()
	if m.Type != protocol.MsgJob || m.Job.ID != j.ID {
		t.Fatalf("job not redelivered: %+v", m)
	}
	b.send(protocol.AgentMsg{Type: protocol.MsgOutput, JobID: j.ID, Chunk: "full"})
	b.send(protocol.AgentMsg{Type: protocol.MsgDone, JobID: j.ID})
	fin := e.waitStatus(j.ID, store.JobDone)
	if !strings.HasSuffix(fin.Output, "full") || !strings.Contains(fin.Output, "restarting") {
		t.Fatalf("output %q", fin.Output)
	}
}

func TestNewConnectionReplacesOld(t *testing.T) {
	e := setup(t)
	j := e.enqueue("x")
	a := e.dial()
	if m := a.next(); m.Job.ID != j.ID {
		t.Fatal("no job")
	}
	b := e.dial()
	defer b.close()
	// old connection is closed
	for range a.in {
	}
	// the job moves to the new agent
	if m := b.next(); m.Job == nil || m.Job.ID != j.ID {
		t.Fatalf("job not moved: %+v", m)
	}
	if !e.hub.AgentOnline(e.uid) {
		t.Fatal("offline")
	}
}

func TestStartRequeuesLeftovers(t *testing.T) {
	e := setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	j := e.enqueue("x")
	if _, err := e.st.ClaimNextJob(ctx, e.uid); err != nil { // running, no agent (previous process)
		t.Fatal(err)
	}
	if err := e.hub.Start(ctx); err != nil {
		t.Fatal(err)
	}
	e.waitStatus(j.ID, store.JobQueued)
	a := e.dial()
	defer a.close()
	if m := a.next(); m.Job.ID != j.ID {
		t.Fatal("not delivered")
	}
}

func TestCancel(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	// queued job
	q := e.enqueue("queued")
	if err := e.hub.Cancel(ctx, e.uid, q.ID); err != nil {
		t.Fatal(err)
	}
	e.waitStatus(q.ID, store.JobCancelled)
	if err := e.hub.Cancel(ctx, e.uid, q.ID); err != nil {
		t.Fatalf("second cancel: %v", err)
	}
	if err := e.hub.Cancel(ctx, e.uid+5, q.ID); err == nil {
		t.Fatal("other user cancelled")
	}

	// running job
	a := e.dial()
	defer a.close()
	r := e.enqueue("running")
	if m := a.next(); m.Job.ID != r.ID {
		t.Fatal("no job")
	}
	ch, stop, _ := e.hub.Subscribe(ctx, e.uid, r.ID)
	defer stop()
	recv(t, ch) // replay
	if err := e.hub.Cancel(ctx, e.uid, r.ID); err != nil {
		t.Fatal(err)
	}
	if m := a.next(); m.Type != protocol.MsgCancel || m.JobID != r.ID {
		t.Fatalf("cancel msg %+v", m)
	}
	if ev, _ := recv(t, ch); !ev.Done || ev.Status != store.JobCancelled {
		t.Fatalf("cancel event %+v", ev)
	}
	// a late done for the cancelled job does not overwrite it
	a.send(protocol.AgentMsg{Type: protocol.MsgDone, JobID: r.ID, Status: "done"})
	// and the agent is free for the next job
	n := e.enqueue("next")
	if m := a.next(); m.Job == nil || m.Job.ID != n.ID {
		t.Fatalf("next %+v", m)
	}
	if j, _ := e.st.GetJob(ctx, e.uid, r.ID); j.Status != store.JobCancelled {
		t.Fatalf("status %s", j.Status)
	}
}

func TestQueueLimitAndAuth(t *testing.T) {
	e := setup(t)
	e.hub.MaxQueued = 2
	e.enqueue("1")
	e.enqueue("2")
	if err := e.hub.Enqueue(context.Background(), &store.Job{UserID: e.uid, Kind: store.JobAsk}); err != ErrQueueFull {
		t.Fatalf("want ErrQueueFull, got %v", err)
	}
	if err := e.hub.Enqueue(context.Background(), &store.Job{Kind: store.JobAsk}); err == nil {
		t.Fatal("job without user")
	}
	res, err := http.Get(e.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("anonymous ws: %d", res.StatusCode)
	}
}

func TestSubscribeContextCancel(t *testing.T) {
	e := setup(t)
	j := e.enqueue("x")
	ctx, cancel := context.WithCancel(context.Background())
	ch, stop, err := e.hub.Subscribe(ctx, e.uid, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	recv(t, ch)
	cancel()
	if _, ok := recv(t, ch); ok {
		t.Fatal("channel open after ctx cancel")
	}
	stop() // idempotent
}
