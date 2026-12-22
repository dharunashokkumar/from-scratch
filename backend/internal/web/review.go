package web

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

type diffLine struct {
	Class string // "add" | "del" | "hunk" | "meta" | ""
	Text  string
}

// diffLines splits content into lines, classifying them when it looks like a
// unified diff. The text stays plain (escaped by the template).
func diffLines(src string) (lines []diffLine, isDiff bool) {
	raw := strings.Split(strings.TrimRight(strings.ReplaceAll(src, "\r\n", "\n"), "\n"), "\n")
	pm := 0
	for _, l := range raw {
		switch {
		case strings.HasPrefix(l, "@@ "), strings.HasPrefix(l, "+++ "), strings.HasPrefix(l, "--- "), strings.HasPrefix(l, "diff --git "):
			isDiff = true
		case strings.HasPrefix(l, "+"), strings.HasPrefix(l, "-"):
			pm++
		}
	}
	if pm >= 2 && pm*3 >= len(raw) {
		isDiff = true
	}
	for _, l := range raw {
		dl := diffLine{Text: l}
		if isDiff {
			switch {
			case strings.HasPrefix(l, "+++ "), strings.HasPrefix(l, "--- "), strings.HasPrefix(l, "diff --git "):
				dl.Class = "meta"
			case strings.HasPrefix(l, "@@"):
				dl.Class = "hunk"
			case strings.HasPrefix(l, "+"):
				dl.Class = "add"
			case strings.HasPrefix(l, "-"):
				dl.Class = "del"
			}
		}
		lines = append(lines, dl)
	}
	return lines, isDiff
}

type proposalView struct {
	P      store.Proposal
	Author string
	Lines  []diffLine
	IsDiff bool
}

type reviewData struct {
	Filter    string
	Proposals []proposalView
	Counts    map[string]int
}

var reviewFilters = []string{"open", "approved", "rejected", "all"}

func (s *Server) reviewPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	filter := r.URL.Query().Get("status")
	valid := false
	for _, f := range reviewFilters {
		valid = valid || f == filter
	}
	if !valid {
		filter = "open"
	}
	st := store.ProposalStatus(filter)
	if filter == "all" {
		st = ""
	}
	ps, err := s.d.Store.ListProposals(ctx, st, 200)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	sort.SliceStable(ps, func(i, j int) bool {
		oi, oj := ps[i].Status == store.ProposalOpen, ps[j].Status == store.ProposalOpen
		if oi != oj {
			return oi
		}
		return ps[i].CreatedAt.After(ps[j].CreatedAt)
	})
	names := map[int64]string{}
	d := &reviewData{Filter: filter}
	for _, p := range ps {
		name, ok := names[p.UserID]
		if !ok {
			if u, err := s.d.Store.UserByID(ctx, p.UserID); err == nil {
				name = u.Name
				if name == "" {
					name = u.Email
				}
			} else {
				name = fmt.Sprintf("user %d", p.UserID)
			}
			names[p.UserID] = name
		}
		lines, isDiff := diffLines(p.Content)
		d.Proposals = append(d.Proposals, proposalView{P: p, Author: name, Lines: lines, IsDiff: isDiff})
	}
	s.render(w, r, http.StatusOK, "review_queue", s.newView(r, "Review queue", d))
}

func (s *Server) reviewPost(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	p, err := s.d.Store.GetProposal(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var st store.ProposalStatus
	switch r.PostFormValue("decision") {
	case "approve":
		st = store.ProposalApproved
	case "reject":
		st = store.ProposalRejected
	default:
		s.badRequest(w, r, "Choose approve or reject.")
		return
	}
	note := strings.TrimSpace(r.PostFormValue("note"))
	if len(note) > 2000 {
		note = note[:2000]
	}
	if err := s.d.Store.DecideProposal(r.Context(), id, u.ID, st, note); err != nil {
		s.fail(w, r, err)
		return
	}
	verb := "Approved"
	if st == store.ProposalRejected {
		verb = "Rejected"
	}
	summary := fmt.Sprintf("%s proposal #%d (%s %s)", verb, id, p.Kind, p.Target)
	if note != "" {
		summary += ": " + note
	}
	uid := u.ID
	if err := s.d.Store.AddChangelog(r.Context(), &store.ChangelogEntry{UserID: &uid, Kind: "proposal", Summary: summary, Ref: fmt.Sprintf("proposal:%d", id), CreatedAt: s.now()}); err != nil {
		s.log.Warn("changelog", "err", err)
	}
	back := "/review-queue"
	if f := r.PostFormValue("filter"); f != "" && f != "open" {
		for _, x := range reviewFilters {
			if x == f {
				back += "?status=" + f
			}
		}
	}
	seeOther(w, r, back)
}
