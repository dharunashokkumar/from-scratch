// Package jobs: the job queue and the live link to each learner's local agent.
//
// Flow: website button -> Hub.Enqueue (store.CreateJob + notify) -> agent
// WebSocket (/api/agent/ws) receives protocol.ServerMsg{Type:"job"} -> agent
// runs `claude -p` -> streams protocol.AgentMsg{Type:"output"} -> Hub appends
// to store and fans out to SSE subscribers -> "done".
//
// SKELETON (owned by platform core). The server workstream implements the
// Hub (hub.go) and the WebSocket handler; the web UI uses only this interface.
package jobs

import (
	"context"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// Event is one update for a job, delivered to SSE subscribers.
type Event struct {
	JobID  int64
	Chunk  string          // new output text (may be empty)
	Status store.JobStatus // current status
	Error  string
	Done   bool // terminal; channel is closed after this
}

type Hub interface {
	// Enqueue persists the job (status queued) and wakes the user's agent.
	Enqueue(ctx context.Context, j *store.Job) error
	// Subscribe streams events for a job the caller owns. The first event
	// replays current Output/Status. cancel() must be called when done.
	Subscribe(ctx context.Context, userID, jobID int64) (<-chan Event, func(), error)
	// AgentOnline reports whether the user has a connected agent.
	AgentOnline(userID int64) bool
	// Cancel marks a queued/running job cancelled and tells the agent.
	Cancel(ctx context.Context, userID, jobID int64) error
}
