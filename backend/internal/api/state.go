package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// proposalScan is how many open proposals are read to count a learner's own.
const proposalScan = 1000

func (a *API) state(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	// One source of truth with the MCP my_state tool: levels per docs/harness/DESIGN.md 2.2.
	ls := a.d.Learn
	if ls == nil {
		ls = learn.New(a.d.Store)
	}
	uid := auth.UserFrom(r.Context()).ID
	s, err := ls.State(ctx, uid, a.lib())
	if err != nil {
		a.internal(w, r, err)
		return
	}
	g, err := a.d.Game.Snapshot(ctx, uid)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		learn.State
		game.Snapshot
	}{s, g})
}

// ---- admin: proposal review ----

func rfc3339(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func (a *API) proposalJSON(ctx context.Context, p *store.Proposal, withContent bool, emails map[int64]string) protocol.Proposal {
	out := protocol.Proposal{
		ID: p.ID, UserID: p.UserID, Kind: p.Kind, Target: p.Target, ContentSize: len(p.Content),
		Reason: p.Reason, Status: string(p.Status), ReviewerID: p.ReviewerID, ReviewNote: p.ReviewNote,
		CreatedAt: rfc3339(p.CreatedAt),
	}
	if withContent {
		out.Content = p.Content
	}
	if p.DecidedAt != nil {
		d := rfc3339(*p.DecidedAt)
		out.DecidedAt = &d
	}
	if e, ok := emails[p.UserID]; ok {
		out.Author = e
	} else if u, err := a.d.Store.UserByID(ctx, p.UserID); err == nil {
		out.Author = u.Email
		if emails != nil {
			emails[p.UserID] = u.Email
		}
	}
	return out
}

func (a *API) adminProposals(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	var st store.ProposalStatus
	switch status {
	case "", string(store.ProposalOpen):
		st = store.ProposalOpen
	case string(store.ProposalApproved), string(store.ProposalRejected):
		st = store.ProposalStatus(status)
	case "all":
		st = ""
	default:
		writeErr(w, http.StatusBadRequest, "invalid_request", "status must be open, approved, rejected or all")
		return
	}
	limit := 100
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1000 {
			writeErr(w, http.StatusBadRequest, "invalid_request", "limit must be 1..1000")
			return
		}
		limit = n
	}
	ps, err := a.d.Store.ListProposals(r.Context(), st, limit)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	emails := map[int64]string{}
	out := protocol.ProposalList{Proposals: make([]protocol.Proposal, 0, len(ps))}
	for i := range ps {
		out.Proposals = append(out.Proposals, a.proposalJSON(r.Context(), &ps[i], false, emails))
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) proposalByPath(w http.ResponseWriter, r *http.Request) *store.Proposal {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusNotFound, "not_found", "no such proposal")
		return nil
	}
	p, err := a.d.Store.GetProposal(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "not_found", "no such proposal")
		return nil
	}
	if err != nil {
		a.internal(w, r, err)
		return nil
	}
	return p
}

func (a *API) adminProposal(w http.ResponseWriter, r *http.Request) {
	p := a.proposalByPath(w, r)
	if p == nil {
		return
	}
	writeJSON(w, http.StatusOK, a.proposalJSON(r.Context(), p, true, nil))
}

const maxReviewNote = 4000

func (a *API) adminDecide(w http.ResponseWriter, r *http.Request) {
	var req protocol.ProposalDecisionRequest
	if err := decode(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "body must be JSON {status, note}")
		return
	}
	var status store.ProposalStatus
	switch req.Status {
	case string(store.ProposalApproved):
		status = store.ProposalApproved
	case string(store.ProposalRejected):
		status = store.ProposalRejected
	default:
		writeErr(w, http.StatusBadRequest, "invalid_request", "status must be approved or rejected")
		return
	}
	req.Note = strings.TrimSpace(req.Note)
	if len(req.Note) > maxReviewNote {
		writeErr(w, http.StatusBadRequest, "invalid_request", "note is longer than 4000 bytes")
		return
	}
	p := a.proposalByPath(w, r)
	if p == nil {
		return
	}
	reviewer := auth.UserFrom(r.Context())
	err := a.d.Store.DecideProposal(r.Context(), p.ID, reviewer.ID, status, req.Note)
	if errors.Is(err, store.ErrConflict) {
		writeErr(w, http.StatusConflict, "already_decided", "this proposal was already decided")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "not_found", "no such proposal")
		return
	}
	if err != nil {
		a.internal(w, r, err)
		return
	}
	verb := "approved"
	if status == store.ProposalRejected {
		verb = "rejected"
	}
	target := p.Target
	if len(target) > 120 {
		target = target[:120] + "..."
	}
	entry := &store.ChangelogEntry{
		UserID:  &reviewer.ID,
		Kind:    "proposal",
		Summary: fmt.Sprintf("proposal #%d %s: %s %s", p.ID, verb, p.Kind, target),
		Ref:     "proposal:" + strconv.FormatInt(p.ID, 10),
	}
	if err := a.d.Store.AddChangelog(r.Context(), entry); err != nil {
		// The decision is recorded; a missing changelog line is not fatal.
		a.log.Error("changelog for proposal decision", "id", p.ID, "err", err)
	}
	p, err = a.d.Store.GetProposal(r.Context(), p.ID)
	if err != nil {
		a.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, a.proposalJSON(r.Context(), p, true, nil))
}
