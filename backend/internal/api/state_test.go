package api

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// learner adds a second (non-owner) user with an API token.
func (f *fixture) learner(email string) (*store.User, map[string]string) {
	f.t.Helper()
	u := &store.User{Email: email, Name: "Learner", Role: store.RoleLearner}
	if err := f.st.CreateUser(context.Background(), u); err != nil {
		f.t.Fatal(err)
	}
	tok, _, err := f.auth.CreateAPIToken(context.Background(), u, "cli")
	if err != nil {
		f.t.Fatal(err)
	}
	return u, map[string]string{"Authorization": "Bearer " + tok}
}

func TestStateEndpoint(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	// Empty learner: now points at the first next lesson, goal/deadline "-" (DESIGN.md), skills {} not null.
	res, b := f.do(req{method: "GET", path: protocol.PathState, hdr: f.bearer()})
	if res.StatusCode != 200 {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	if !strings.Contains(string(b), `"skills":{}`) || !strings.Contains(string(b), `"goal":"-","deadline":"-"`) {
		t.Fatalf("empty state %s", b)
	}

	var lessonIDs []string
	for id := range f.lib.Lessons {
		lessonIDs = append(lessonIDs, id)
	}
	if len(lessonIDs) < 3 {
		t.Fatalf("fixture has %d lessons", len(lessonIDs))
	}
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	set := func(id string, s store.ProgressStatus, at time.Time) {
		if err := f.st.SetProgress(ctx, &store.Progress{UserID: f.user.ID, LessonID: id, Status: s, UpdatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	// Newest overall is completed; newest started-not-completed is lessonIDs[1].
	set(lessonIDs[0], store.ProgressStarted, base)
	set(lessonIDs[1], store.ProgressStarted, base.Add(time.Hour))
	set(lessonIDs[2], store.ProgressCompleted, base.Add(2*time.Hour))

	if err := f.st.RaiseSkill(ctx, f.user.ID, "chmod", 2, store.Evidence{Source: "quiz", Ref: lessonIDs[0]}); err != nil {
		t.Fatal(err)
	}
	if err := f.st.RaiseSkill(ctx, f.user.ID, "chmod", 2, store.Evidence{Source: "lab", Ref: lessonIDs[0]}); err != nil {
		t.Fatal(err)
	}
	// Proposals: two open by the owner, one decided, one open by someone else.
	other, otherHdr := f.learner("l@x.dev")
	for _, p := range []*store.Proposal{
		{UserID: f.user.ID, Kind: "fix", Target: lessonIDs[0], Content: "x", Reason: "r"},
		{UserID: f.user.ID, Kind: "lesson", Target: lessonIDs[1], Content: "y", Reason: "r"},
		{UserID: f.user.ID, Kind: "ui", Target: "nav", Content: "z", Reason: "r"},
		{UserID: other.ID, Kind: "fix", Target: lessonIDs[0], Content: "w", Reason: "r"},
	} {
		if err := f.st.AddProposal(ctx, p); err != nil {
			t.Fatal(err)
		}
		if p.Kind == "ui" {
			if err := f.st.DecideProposal(ctx, p.ID, f.user.ID, store.ProposalRejected, ""); err != nil {
				t.Fatal(err)
			}
		}
	}

	res, b = f.do(req{method: "GET", path: protocol.PathState, hdr: f.bearer()})
	var s protocol.State
	if err := json.Unmarshal(b, &s); err != nil || res.StatusCode != 200 {
		t.Fatalf("%d %s %v", res.StatusCode, b, err)
	}
	want := f.lib.Lessons[lessonIDs[1]]
	if s.Now.Lesson != want.ID || s.Now.Track != want.Track || s.Now.Goal != "-" || s.Now.Deadline != "-" {
		t.Fatalf("now %+v want %s/%s", s.Now, want.Track, want.ID)
	}
	sk, ok := s.Skills["chmod"]
	if !ok || sk.Level != 2 || sk.EvidenceCount != 2 || len(sk.Updated) != len("2006-01-02") {
		t.Fatalf("skills %+v", s.Skills)
	}
	if s.PendingProposals != 2 {
		t.Fatalf("pending %d", s.PendingProposals)
	}

	// The other learner sees only their own.
	res, b = f.do(req{method: "GET", path: protocol.PathState, hdr: otherHdr})
	s = protocol.State{}
	json.Unmarshal(b, &s)
	if res.StatusCode != 200 || s.PendingProposals != 1 || len(s.Skills) != 0 || s.Now.Lesson == "" {
		t.Fatalf("other %d %s", res.StatusCode, b)
	}

	// No token: 401.
	if res, _ := f.do(req{method: "GET", path: protocol.PathState}); res.StatusCode != 401 {
		t.Fatalf("no auth %d", res.StatusCode)
	}
}

func TestAdminProposals(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	learner, learnerHdr := f.learner("l@x.dev")
	p1 := &store.Proposal{UserID: learner.ID, Kind: "fix", Target: "linux-files", Content: "--- a\n+++ b\n\x1b[31mred\x1b[0m", Reason: "typo"}
	p2 := &store.Proposal{UserID: learner.ID, Kind: "ui", Target: "nav", Content: "problem/change/test", Reason: "hard to find"}
	for _, p := range []*store.Proposal{p1, p2} {
		if err := f.st.AddProposal(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	list := func(q string, hdr map[string]string) (int, protocol.ProposalList) {
		res, b := f.do(req{method: "GET", path: protocol.PathAdminProposals + q, hdr: hdr})
		var l protocol.ProposalList
		json.Unmarshal(b, &l)
		return res.StatusCode, l
	}

	// Learners are refused everywhere.
	if code, _ := list("", learnerHdr); code != 403 {
		t.Fatalf("learner list %d", code)
	}
	if res, _ := f.do(req{method: "GET", path: "/api/admin/proposals/" + itoa(p1.ID), hdr: learnerHdr}); res.StatusCode != 403 {
		t.Fatalf("learner show %d", res.StatusCode)
	}
	if res, _ := f.do(req{method: "POST", path: "/api/admin/proposals/" + itoa(p1.ID) + "/decision", body: `{"status":"approved"}`, hdr: learnerHdr}); res.StatusCode != 403 {
		t.Fatalf("learner decide %d", res.StatusCode)
	}
	if res, _ := f.do(req{method: "GET", path: protocol.PathAdminProposals}); res.StatusCode != 401 {
		t.Fatalf("anon list %d", res.StatusCode)
	}

	code, l := list("?status=open", f.bearer())
	if code != 200 || len(l.Proposals) != 2 {
		t.Fatalf("list %d %+v", code, l)
	}
	for _, p := range l.Proposals {
		if p.Content != "" || p.ContentSize == 0 || p.Author != "l@x.dev" || p.Status != "open" {
			t.Fatalf("list item %+v", p)
		}
	}
	if code, _ := list("?status=bogus", f.bearer()); code != 400 {
		t.Fatalf("bad status %d", code)
	}

	res, b := f.do(req{method: "GET", path: "/api/admin/proposals/" + itoa(p1.ID), hdr: f.bearer()})
	var one protocol.Proposal
	if err := json.Unmarshal(b, &one); err != nil || res.StatusCode != 200 || one.Content != p1.Content || one.Reason != "typo" {
		t.Fatalf("show %d %s", res.StatusCode, b)
	}
	if res, _ := f.do(req{method: "GET", path: "/api/admin/proposals/999", hdr: f.bearer()}); res.StatusCode != 404 {
		t.Fatalf("missing %d", res.StatusCode)
	}

	// Bad decisions.
	if res, _ := f.do(req{method: "POST", path: "/api/admin/proposals/" + itoa(p1.ID) + "/decision", body: `{"status":"open"}`, hdr: f.bearer()}); res.StatusCode != 400 {
		t.Fatalf("bad decision %d", res.StatusCode)
	}

	res, b = f.do(req{method: "POST", path: "/api/admin/proposals/" + itoa(p1.ID) + "/decision", body: `{"status":"approved","note":" looks right "}`, hdr: f.bearer()})
	one = protocol.Proposal{}
	if err := json.Unmarshal(b, &one); err != nil || res.StatusCode != 200 || one.Status != "approved" || one.ReviewNote != "looks right" || one.DecidedAt == nil || one.ReviewerID == nil || *one.ReviewerID != f.user.ID {
		t.Fatalf("decide %d %s", res.StatusCode, b)
	}
	// Second decision: 409.
	if res, _ := f.do(req{method: "POST", path: "/api/admin/proposals/" + itoa(p1.ID) + "/decision", body: `{"status":"rejected"}`, hdr: f.bearer()}); res.StatusCode != 409 {
		t.Fatalf("redecide %d", res.StatusCode)
	}
	// Cookie session needs CSRF.
	res, _ = f.do(req{method: "POST", path: "/api/admin/proposals/" + itoa(p2.ID) + "/decision", body: `{"status":"rejected"}`, hdr: map[string]string{"Cookie": "fs_session=" + f.sess}})
	if res.StatusCode != 403 {
		t.Fatalf("cookie without csrf %d", res.StatusCode)
	}
	res, _ = f.do(req{method: "POST", path: "/api/admin/proposals/" + itoa(p2.ID) + "/decision", body: `{"status":"rejected","note":"no"}`, hdr: f.bearer()})
	if res.StatusCode != 200 {
		t.Fatalf("reject %d", res.StatusCode)
	}

	if code, l := list("", f.bearer()); code != 200 || len(l.Proposals) != 0 {
		t.Fatalf("open after decisions %d %+v", code, l)
	}
	if code, l := list("?status=all", f.bearer()); code != 200 || len(l.Proposals) != 2 {
		t.Fatalf("all %d %+v", code, l)
	}

	cl, err := f.st.ListChangelog(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range cl {
		if c.Kind == "proposal" {
			got = append(got, c.Summary+"|"+c.Ref)
		}
	}
	joined := strings.Join(got, "\n")
	if len(got) != 2 || !strings.Contains(joined, "approved: fix linux-files|proposal:"+itoa(p1.ID)) || !strings.Contains(joined, "rejected: ui nav") {
		t.Fatalf("changelog %q", got)
	}
}
