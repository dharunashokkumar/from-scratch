package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// Errors returned by MemHub.
var (
	ErrQueueFull = errors.New("too many queued jobs; wait for the agent to finish some")
	ErrNoUser    = errors.New("job has no user")
)

// MemHub is the in-process Hub (single server instance; multi-instance is out
// of scope for v0). Each user has at most one connected agent, which runs one
// job at a time.
//
// Requeue on disconnect: the store has no per-job "back to queued" call
// (FinishJob only takes terminal states and RequeueStale is global), so a job
// whose agent disconnects stays "running" in the store and is kept as an
// orphan in memory; it is re-sent first when the user's agent reconnects.
// Orphans lost to a server restart are requeued by Start (RequeueStale(now)),
// and the periodic sweep requeues anything running longer than StaleAfter.
type MemHub struct {
	st  store.Store
	log *slog.Logger

	MaxQueued     int           // per user; default 20
	MaxMessage    int64         // WebSocket read limit; default 1 MiB
	MaxOutput     int           // bytes of output kept per job run; default 4 MiB
	PingInterval  time.Duration // default 25 s
	WriteTimeout  time.Duration // default 10 s
	StaleAfter    time.Duration // default 30 min
	SweepInterval time.Duration // default 5 min

	// Optional, set before Start; each call runs in its own goroutine.
	OnDone  func(userID, jobID int64) // the agent finished a job
	OnAgent func(userID int64)        // an agent connected

	mu      sync.Mutex // agents, orphans, agent.current
	agents  map[int64]*agent
	orphans map[int64][]int64 // user -> job ids (still "running" in store)

	subMu sync.Mutex // subs; also orders store output writes vs Subscribe snapshots
	subs  map[int64]map[*sub]struct{}
}

type agent struct {
	user     int64
	conn     *websocket.Conn
	cancel   context.CancelFunc
	wake     chan struct{}
	current  int64 // job id being run (guarded by MemHub.mu)
	outBytes int   // output bytes of current job (agent loop goroutine only)
}

func (a *agent) poke() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

type sub struct{ ch chan Event }

var _ Hub = (*MemHub)(nil)

// NewHub builds the hub. Call Start before serving agents.
func NewHub(st store.Store, log *slog.Logger) *MemHub {
	if log == nil {
		log = slog.Default()
	}
	return &MemHub{
		st: st, log: log,
		MaxQueued: 20, MaxMessage: 1 << 20, MaxOutput: 4 << 20,
		PingInterval: 25 * time.Second, WriteTimeout: 10 * time.Second,
		StaleAfter: 30 * time.Minute, SweepInterval: 5 * time.Minute,
		agents: map[int64]*agent{}, orphans: map[int64][]int64{}, subs: map[int64]map[*sub]struct{}{},
	}
}

// Start requeues every job left running by a previous process (no agent can
// be connected yet), then sweeps stale running jobs every SweepInterval until
// ctx ends.
func (h *MemHub) Start(ctx context.Context) error {
	n, err := h.st.RequeueStale(ctx, time.Now().Add(time.Second))
	if err != nil {
		return fmt.Errorf("jobs: requeue at start: %w", err)
	}
	if n > 0 {
		h.log.Info("requeued jobs left running by a previous process", "count", n)
	}
	go func() {
		t := time.NewTicker(h.SweepInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				h.Sweep(ctx)
			}
		}
	}()
	return nil
}

// Sweep requeues jobs running longer than StaleAfter and wakes all agents.
func (h *MemHub) Sweep(ctx context.Context) {
	n, err := h.st.RequeueStale(ctx, time.Now().Add(-h.StaleAfter))
	if err != nil {
		h.log.Error("requeue stale jobs", "err", err)
		return
	}
	if n == 0 {
		return
	}
	h.log.Warn("requeued stale jobs", "count", n)
	h.mu.Lock()
	for _, a := range h.agents {
		a.poke()
	}
	h.mu.Unlock()
}

// Enqueue persists the job as queued and wakes the user's agent.
func (h *MemHub) Enqueue(ctx context.Context, j *store.Job) error {
	if j.UserID == 0 {
		return ErrNoUser
	}
	jobs, err := h.st.ListJobs(ctx, j.UserID, 500)
	if err != nil {
		return err
	}
	queued := 0
	for _, x := range jobs {
		if x.Status == store.JobQueued {
			queued++
		}
	}
	if queued >= h.MaxQueued {
		return ErrQueueFull
	}
	j.Status = store.JobQueued
	if j.CreatedAt.IsZero() {
		j.CreatedAt = time.Now()
	}
	if err := h.st.CreateJob(ctx, j); err != nil {
		return err
	}
	h.mu.Lock()
	if a := h.agents[j.UserID]; a != nil {
		a.poke()
	}
	h.mu.Unlock()
	return nil
}

// AgentOnline reports whether the user has a connected agent.
func (h *MemHub) AgentOnline(userID int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.agents[userID] != nil
}

// Online lists the users with a connected agent.
func (h *MemHub) Online() []int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]int64, 0, len(h.agents))
	for id := range h.agents {
		out = append(out, id)
	}
	return out
}

func terminal(s store.JobStatus) bool {
	return s == store.JobDone || s == store.JobFailed || s == store.JobCancelled
}

// Subscribe streams events for a job the user owns. The first event carries
// the output so far; a terminal job yields a single Done event. The channel is
// closed after Done, on cancel(), when ctx ends, or if the subscriber falls
// too far behind (it may then subscribe again to get a fresh replay).
func (h *MemHub) Subscribe(ctx context.Context, userID, jobID int64) (<-chan Event, func(), error) {
	h.subMu.Lock()
	defer h.subMu.Unlock()
	j, err := h.st.GetJob(ctx, userID, jobID)
	if err != nil {
		return nil, nil, err
	}
	ch := make(chan Event, 256)
	if terminal(j.Status) {
		ch <- Event{JobID: j.ID, Chunk: j.Output, Status: j.Status, Error: j.Error, Done: true}
		close(ch)
		return ch, func() {}, nil
	}
	ch <- Event{JobID: j.ID, Chunk: j.Output, Status: j.Status}
	s := &sub{ch: ch}
	if h.subs[jobID] == nil {
		h.subs[jobID] = map[*sub]struct{}{}
	}
	h.subs[jobID][s] = struct{}{}
	remove := func() {
		h.subMu.Lock()
		defer h.subMu.Unlock()
		if m := h.subs[jobID]; m != nil {
			if _, ok := m[s]; ok {
				delete(m, s)
				close(s.ch)
				if len(m) == 0 {
					delete(h.subs, jobID)
				}
			}
		}
	}
	stop := context.AfterFunc(ctx, remove)
	return ch, func() { stop(); remove() }, nil
}

// publishLocked sends ev to the job's subscribers. Caller holds subMu.
func (h *MemHub) publishLocked(ev Event) {
	m := h.subs[ev.JobID]
	for s := range m {
		select {
		case s.ch <- ev:
		default: // too slow: drop it rather than block the agent
			delete(m, s)
			close(s.ch)
		}
		if ev.Done {
			if _, ok := m[s]; ok {
				delete(m, s)
				close(s.ch)
			}
		}
	}
	if ev.Done || len(m) == 0 {
		delete(h.subs, ev.JobID)
	}
}

func (h *MemHub) appendOutput(ctx context.Context, jobID int64, chunk string) {
	if chunk == "" {
		return
	}
	h.subMu.Lock()
	defer h.subMu.Unlock()
	if err := h.st.AppendJobOutput(ctx, jobID, chunk); err != nil {
		h.log.Error("append job output", "job", jobID, "err", err)
		return
	}
	h.publishLocked(Event{JobID: jobID, Chunk: chunk, Status: store.JobRunning})
}

func (h *MemHub) finish(ctx context.Context, jobID int64, status store.JobStatus, errMsg string) {
	h.subMu.Lock()
	defer h.subMu.Unlock()
	if err := h.st.FinishJob(ctx, jobID, status, errMsg); err != nil {
		if !errors.Is(err, store.ErrConflict) {
			h.log.Error("finish job", "job", jobID, "err", err)
		}
		return // already terminal (e.g. cancelled): its Done went out then
	}
	h.publishLocked(Event{JobID: jobID, Status: status, Error: errMsg, Done: true})
}

// Cancel marks a queued/running job cancelled and tells the agent running it.
// Cancelling a finished job is a no-op.
func (h *MemHub) Cancel(ctx context.Context, userID, jobID int64) error {
	j, err := h.st.GetJob(ctx, userID, jobID)
	if err != nil {
		return err
	}
	if terminal(j.Status) {
		return nil
	}
	h.mu.Lock()
	h.subMu.Lock()
	err = h.st.FinishJob(ctx, jobID, store.JobCancelled, "cancelled")
	if err == nil {
		h.publishLocked(Event{JobID: jobID, Status: store.JobCancelled, Error: "cancelled", Done: true})
	}
	h.subMu.Unlock()
	if err != nil {
		h.mu.Unlock()
		if errors.Is(err, store.ErrConflict) {
			return nil
		}
		return err
	}
	ids := h.orphans[userID]
	for i, id := range ids {
		if id == jobID {
			h.orphans[userID] = append(ids[:i:i], ids[i+1:]...)
			break
		}
	}
	a := h.agents[userID]
	if a != nil && a.current != jobID {
		a = nil
	}
	if a != nil {
		a.current = 0
	}
	h.mu.Unlock()
	if a != nil {
		if err := h.send(ctx, a, protocol.ServerMsg{Type: protocol.MsgCancel, JobID: jobID}); err != nil {
			a.cancel()
		}
		a.poke()
	}
	return nil
}

func (h *MemHub) send(ctx context.Context, a *agent, m protocol.ServerMsg) error {
	ctx, cancel := context.WithTimeout(ctx, h.WriteTimeout)
	defer cancel()
	return wsjson.Write(ctx, a.conn, m)
}

// AgentHandler serves the agent WebSocket (protocol.PathAgentWS). The route
// must be wrapped with auth RequireUser (bearer token).
func (h *MemHub) AgentHandler() http.Handler {
	return http.HandlerFunc(h.serveAgent)
}

func (h *MemHub) serveAgent(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	if u == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("WWW-Authenticate", "Bearer")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}` + "\n"))
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		h.log.Debug("agent websocket accept", "err", err)
		return
	}
	conn.SetReadLimit(h.MaxMessage)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	a := &agent{user: u.ID, conn: conn, cancel: cancel, wake: make(chan struct{}, 1)}
	h.mu.Lock()
	old := h.agents[u.ID]
	h.agents[u.ID] = a
	h.mu.Unlock()
	if old != nil {
		old.cancel()
		go old.conn.Close(websocket.StatusPolicyViolation, "replaced by a newer agent connection")
	}
	h.log.Info("agent connected", "user", u.ID, "remote", r.RemoteAddr)
	if h.OnAgent != nil {
		go h.OnAgent(u.ID)
	}

	defer func() {
		h.mu.Lock()
		if h.agents[u.ID] == a {
			delete(h.agents, u.ID)
		}
		orphaned := a.current
		if orphaned != 0 {
			h.orphans[u.ID] = append(h.orphans[u.ID], orphaned)
			a.current = 0
		}
		next := h.agents[u.ID]
		h.mu.Unlock()
		if next != nil {
			next.poke()
		}
		conn.CloseNow()
		h.log.Info("agent disconnected", "user", u.ID, "orphaned_job", orphaned)
	}()

	msgs := make(chan protocol.AgentMsg)
	go func() {
		defer cancel()
		for {
			var m protocol.AgentMsg
			if err := wsjson.Read(ctx, conn, &m); err != nil {
				return
			}
			select {
			case msgs <- m:
			case <-ctx.Done():
				return
			}
		}
	}()

	ping := time.NewTicker(h.PingInterval)
	defer ping.Stop()
	a.poke()
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.wake:
			h.dispatch(ctx, a)
		case m := <-msgs:
			h.handle(ctx, a, m)
		case <-ping.C:
			go func() {
				pctx, pcancel := context.WithTimeout(ctx, 15*time.Second)
				defer pcancel()
				if err := conn.Ping(pctx); err != nil && ctx.Err() == nil {
					h.log.Info("agent ping failed", "user", u.ID, "err", err)
					cancel()
				}
			}()
		}
	}
}

// dispatch sends the next job (orphans first) if the agent is idle.
func (h *MemHub) dispatch(ctx context.Context, a *agent) {
	h.mu.Lock()
	if a.current != 0 || h.agents[a.user] != a || ctx.Err() != nil {
		h.mu.Unlock()
		return
	}
	var job *store.Job
	resumed := false
	for len(h.orphans[a.user]) > 0 {
		id := h.orphans[a.user][0]
		h.orphans[a.user] = h.orphans[a.user][1:]
		if j, err := h.st.GetJob(ctx, a.user, id); err == nil && j.Status == store.JobRunning {
			job, resumed = j, true
			break
		}
	}
	if len(h.orphans[a.user]) == 0 {
		delete(h.orphans, a.user)
	}
	if job == nil {
		j, err := h.st.ClaimNextJob(ctx, a.user)
		if err != nil {
			h.mu.Unlock()
			if !errors.Is(err, store.ErrNotFound) {
				h.log.Error("claim job", "user", a.user, "err", err)
			}
			return
		}
		job = j
	}
	a.current = job.ID
	a.outBytes = 0
	h.mu.Unlock()

	if resumed {
		h.appendOutput(ctx, job.ID, "\n[agent reconnected: restarting this job]\n")
	}
	err := h.send(ctx, a, protocol.ServerMsg{Type: protocol.MsgJob, Job: &protocol.JobMsg{
		ID: job.ID, Kind: job.Kind, LessonID: job.LessonID, Prompt: job.Prompt,
	}})
	if err != nil {
		h.log.Info("send job to agent", "user", a.user, "job", job.ID, "err", err)
		a.cancel() // the disconnect path orphans the job
	}
}

func (h *MemHub) handle(ctx context.Context, a *agent, m protocol.AgentMsg) {
	switch m.Type {
	case protocol.MsgHello:
		h.log.Info("agent hello", "user", a.user, "version", m.Version)
	case protocol.MsgPing:
		if err := h.send(ctx, a, protocol.ServerMsg{Type: protocol.MsgPong}); err != nil {
			a.cancel()
		}
	case protocol.MsgPong:
	case protocol.MsgOutput:
		if !h.isCurrent(a, m.JobID) || m.Chunk == "" {
			return
		}
		if a.outBytes >= h.MaxOutput {
			return
		}
		chunk := m.Chunk
		if a.outBytes+len(chunk) > h.MaxOutput {
			chunk = chunk[:h.MaxOutput-a.outBytes] + "\n[output truncated]\n"
		}
		a.outBytes += len(m.Chunk)
		h.appendOutput(ctx, m.JobID, chunk)
	case protocol.MsgDone:
		h.mu.Lock()
		if a.current == 0 || a.current != m.JobID {
			h.mu.Unlock()
			return
		}
		a.current = 0
		h.mu.Unlock()
		status := store.JobDone
		if m.Status == string(store.JobFailed) || (m.Status == "" && m.Error != "") {
			status = store.JobFailed
		}
		h.finish(ctx, m.JobID, status, m.Error)
		if h.OnDone != nil {
			go h.OnDone(a.user, m.JobID)
		}
		a.poke()
	default:
		h.log.Debug("unknown agent message", "user", a.user, "type", m.Type)
	}
}

func (h *MemHub) isCurrent(a *agent, jobID int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return jobID != 0 && a.current == jobID
}
