package learn

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

type fixture struct {
	t     *testing.T
	ctx   context.Context
	st    store.Store
	svc   *Service
	lib   *content.Library
	uid   int64
	other int64
	clock time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	lib, _, err := content.Load(filepath.Join("..", "content", "testdata"), content.Options{D2Path: "/nonexistent/d2"})
	if err != nil {
		t.Fatalf("content.Load: %v", err)
	}
	st := mem.New()
	ctx := context.Background()
	u := &store.User{Email: "ada@example.com", Name: "Ada", Role: store.RoleLearner}
	o := &store.User{Email: "bob@example.com", Name: "Bob", Role: store.RoleLearner}
	for _, x := range []*store.User{u, o} {
		if err := st.CreateUser(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	f := &fixture{t: t, ctx: ctx, st: st, lib: lib, uid: u.ID, other: o.ID, clock: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	f.svc = New(st)
	f.svc.Now = func() time.Time { return f.clock }
	return f
}

func (f *fixture) advance(d time.Duration) { f.clock = f.clock.Add(d) }

func (f *fixture) rec(target, kind string, score int, notes string) Outcome {
	f.t.Helper()
	oc, err := f.svc.Record(f.ctx, f.uid, f.lib, Result{Target: target, Kind: kind, Score: score, Notes: notes})
	if err != nil {
		f.t.Fatalf("Record(%s, %s, %d): %v", target, kind, score, err)
	}
	return oc
}

func (f *fixture) level(skill string) int {
	f.t.Helper()
	lv, err := f.svc.Levels(f.ctx, f.uid)
	if err != nil {
		f.t.Fatal(err)
	}
	return lv[skill]
}

func (f *fixture) wantLevel(skill string, want int) {
	f.t.Helper()
	if got := f.level(skill); got != want {
		f.t.Fatalf("%s level = %d, want %d", skill, got, want)
	}
}

func TestNormalizeScore(t *testing.T) {
	cases := []struct {
		in   float64
		want int
		err  bool
	}{
		{0, 0, false}, {1, 1, false}, {0.8, 80, false}, {0.555, 56, false}, {55, 55, false},
		{100, 100, false}, {69.6, 70, false}, {-1, 0, true}, {101, 0, true}, {1.5, 2, false},
	}
	for _, c := range cases {
		got, err := NormalizeScore(c.in)
		if (err != nil) != c.err || (!c.err && got != c.want) {
			t.Errorf("NormalizeScore(%v) = %d, %v; want %d, err=%v", c.in, got, err, c.want, c.err)
		}
	}
}

func TestNormalizeKind(t *testing.T) {
	for in, want := range map[string]string{"teach-check": "teach-check", "Quiz": "quiz", "lab": "lab", "mock": "mock", "drill": "drill", "interview": "mock", "explain": "teach-check", "other": "other"} {
		if got, ok := NormalizeKind(in); !ok || got != want {
			t.Errorf("NormalizeKind(%q) = %q, %v", in, got, ok)
		}
	}
	if _, ok := NormalizeKind("exam"); ok {
		t.Error("exam accepted")
	}
}

func TestLabPassFromNotes(t *testing.T) {
	cases := []struct {
		score int
		notes string
		want  bool
	}{
		{100, "lab=x; passed=4/4; hints=0", true},
		{85, "lab=x; passed=4/4; hints=1", true},
		{70, "lab=x; passed=4/4; hints=2", false},
		{90, "lab=x; passed=9/10; hints=0", false},
		{100, "", true},
		{85, "", true},
		{80, "", false},
		{100, "hints=3", false},
	}
	for _, c := range cases {
		if got := labPassFromNotes(c.score, c.notes); got != c.want {
			t.Errorf("labPassFromNotes(%d, %q) = %v", c.score, c.notes, got)
		}
	}
}

// The full ladder 0 -> 4 with the session cap and the 7-day wait.
func TestLevelLadder(t *testing.T) {
	f := newFixture(t)
	// teach-check 80 from unseen: 0 -> 1 is free, 1 -> 2 in the same call.
	oc := f.rec("topic:chmod", "teach-check", 80, "teach-back ok")
	if len(oc.Changes) != 1 || oc.Changes[0].From != 0 || oc.Changes[0].To != 2 || !oc.Passed {
		t.Fatalf("teach-check: %+v", oc)
	}
	// Lab passed in the same session: capped.
	oc = f.rec("topic:chmod", "lab", 100, "passed=3/3; hints=0")
	if oc.Changes[0].To != 2 || !strings.Contains(oc.Changes[0].Reason, "session") {
		t.Fatalf("lab same session: %+v", oc.Changes)
	}
	// Next session: lab with 2 hints does not count; with 1 hint it does.
	f.advance(7 * time.Hour)
	f.rec("topic:chmod", "lab", 70, "passed=3/3; hints=2")
	f.wantLevel("chmod", 2)
	f.rec("topic:chmod", "lab", 85, "passed=3/3; hints=1")
	f.wantLevel("chmod", 3)
	// Mock 3/4 too early: needs 7 days at level 3.
	f.advance(2 * 24 * time.Hour)
	oc = f.rec("topic:chmod", "mock", 70, "no-ai round")
	if oc.Changes[0].To != 3 || !strings.Contains(oc.Changes[0].Reason, "7 days") {
		t.Fatalf("early mock: %+v", oc.Changes)
	}
	f.advance(6 * 24 * time.Hour)
	// AI-pair never raises to 4.
	f.rec("topic:chmod", "mock", 90, "mode=ai-pair")
	f.wantLevel("chmod", 3)
	f.rec("topic:chmod", "drill", 67, "timed drill no-ai")
	f.wantLevel("chmod", 4)
}

func TestDownsAndRecheck(t *testing.T) {
	f := newFixture(t)
	f.rec("linux-permissions", "quiz", 90, "")
	f.wantLevel("chmod", 2)
	// Failing straight away is not a recheck: no down.
	f.advance(time.Hour)
	f.rec("linux-permissions", "quiz", 40, "")
	f.wantLevel("chmod", 2)
	// 4 days later a failed quiz is a failed recheck: down 1.
	f.advance(4 * 24 * time.Hour)
	oc := f.rec("linux-permissions", "quiz", 50, "recheck")
	if oc.Changes[0].From != 2 || oc.Changes[0].To != 1 {
		t.Fatalf("recheck down: %+v", oc.Changes)
	}
	// Floor 1; stored level stays the high-water mark, effective level is 1.
	sk, _ := f.st.ListSkills(f.ctx, f.uid)
	for _, s := range sk {
		if s.SkillID == "chmod" && (s.Level != 2 || EffectiveLevel(s) != 1) {
			t.Fatalf("stored %d effective %d", s.Level, EffectiveLevel(s))
		}
	}
	// A mock below 33 is a failed question: down 1 any time (once per session).
	f.advance(24 * time.Hour)
	f.rec("linux-permissions", "quiz", 80, "")
	f.wantLevel("chmod", 2)
	f.rec("linux-permissions", "mock", 20, "")
	f.wantLevel("chmod", 1)
	f.rec("linux-permissions", "mock", 10, "")
	f.wantLevel("chmod", 1)
}

func TestFailedCheckOnUnseenLeavesNoRow(t *testing.T) {
	f := newFixture(t)
	f.rec("linux-files", "quiz", 30, "")
	if sk, _ := f.st.ListSkills(f.ctx, f.uid); len(sk) != 0 {
		t.Fatalf("rows: %+v", sk)
	}
	// A taught lesson marks seen even with a low teach-back.
	f.rec("linux-files", "teach-check", 30, "")
	f.wantLevel("ls", 1)
}

func TestTargets(t *testing.T) {
	f := newFixture(t)
	oc := f.rec("topic:chmod", "quiz", 80, "")
	if oc.TargetKind != TargetTopic || len(oc.Changes) != 1 || oc.Changes[0].Skill != "chmod" {
		t.Fatalf("topic known: %+v", oc)
	}
	oc = f.rec("topic:kubernetes", "quiz", 80, "")
	if len(oc.Changes) != 0 {
		t.Fatalf("topic unknown raised: %+v", oc)
	}
	oc = f.rec("round:dsa-oa", "mock", 70, "no-ai")
	if oc.TargetKind != TargetRound || len(oc.Changes) != 0 || oc.LessonID != "" {
		t.Fatalf("round: %+v", oc)
	}
	oc = f.rec("LAB:linux-files-lab", "lab", 100, "passed=2/2; hints=0")
	if oc.TargetKind != TargetLab || oc.LessonID != "linux-files" || oc.Target != "lab:linux-files-lab" || len(oc.Changes) != 3 {
		t.Fatalf("lab: %+v", oc)
	}
	oc = f.rec("lab:made-up-lab", "lab", 100, "")
	if oc.LessonID != "" || len(oc.Changes) != 0 {
		t.Fatalf("unknown lab: %+v", oc)
	}
	f.rec("gaps", "quiz", 60, "N=5")

	// Events keep the id as lesson_id; lab:<id> is stored under its lesson.
	evs, _ := f.st.ListEvents(f.ctx, f.uid, "", 50)
	ids := map[string]bool{}
	for _, e := range evs {
		if e.Kind != store.EventResult {
			t.Errorf("event kind %q", e.Kind)
		}
		ids[e.LessonID] = true
	}
	for _, want := range []string{"topic:chmod", "topic:kubernetes", "round:dsa-oa", "linux-files", "lab:made-up-lab", "gaps"} {
		if !ids[want] {
			t.Errorf("no event for %s (%v)", want, ids)
		}
	}
	// The passed lab completed its lesson.
	ps, _ := f.st.ListProgress(f.ctx, f.uid)
	if len(ps) != 1 || ps[0].LessonID != "linux-files" || ps[0].Status != store.ProgressCompleted {
		t.Errorf("progress: %+v", ps)
	}

	var ul *UnknownLessonError
	if _, err := f.svc.Record(f.ctx, f.uid, f.lib, Result{Target: "nope", Kind: "quiz", Score: 1}); !errors.As(err, &ul) || ul.ID != "nope" {
		t.Errorf("unknown lesson: %v", err)
	}
	var bad *InvalidError
	for _, r := range []Result{
		{Target: "chapter:x", Kind: "quiz"},
		{Target: "round:", Kind: "quiz"},
		{Target: "", Kind: "quiz"},
		{Target: "linux-files", Kind: "exam"},
		{Target: "linux-files", Kind: "quiz", Score: 101},
		{Target: "linux-files", Kind: "quiz", ClientKey: "has space"},
		{Target: "linux-files", Kind: "quiz", Notes: strings.Repeat("x", MaxNotesLen+1)},
	} {
		if _, err := f.svc.Record(f.ctx, f.uid, f.lib, r); !errors.As(err, &bad) {
			t.Errorf("%+v: want InvalidError, got %v", r, err)
		}
	}
	if _, err := f.svc.Record(f.ctx, f.uid, nil, Result{Target: "linux-files", Kind: "quiz"}); !errors.Is(err, ErrNoLibrary) {
		t.Errorf("nil lib: %v", err)
	}
	if _, err := f.svc.Record(f.ctx, f.uid, nil, Result{Target: "round:x", Kind: "mock"}); err != nil {
		t.Errorf("prefixed id without lib: %v", err)
	}
}

func TestIdempotency(t *testing.T) {
	f := newFixture(t)
	count := func() int {
		evs, _ := f.st.ListEvents(f.ctx, f.uid, "", 100)
		return len(evs)
	}
	f.rec("linux-files", "quiz", 80, "N=5")
	f.advance(5 * time.Minute)
	if oc := f.rec("linux-files", "quiz", 80, "N=5"); !oc.Duplicate || oc.Changes[0].From != 2 || oc.Changes[0].To != 2 {
		t.Fatalf("not a duplicate: %+v", oc)
	}
	if n := count(); n != 1 {
		t.Fatalf("events %d", n)
	}
	// Different notes or score: a new result.
	f.rec("linux-files", "quiz", 80, "N=6")
	f.rec("linux-files", "quiz", 81, "N=5")
	// Same tuple after the window: new.
	f.advance(11 * time.Minute)
	if oc := f.rec("linux-files", "quiz", 80, "N=5"); oc.Duplicate {
		t.Fatal("duplicate after window")
	}
	if n := count(); n != 4 {
		t.Fatalf("events %d, want 4", n)
	}

	// client_key: a retry hours later is still one result; another key is new.
	r := Result{Target: "round:incident", Kind: "mock", Score: 60, Notes: "x", ClientKey: "q-2026-12-01T10:00Z-1"}
	if oc, err := f.svc.Record(f.ctx, f.uid, f.lib, r); err != nil || oc.Duplicate {
		t.Fatalf("first keyed: %+v %v", oc, err)
	}
	f.advance(3 * time.Hour)
	if oc, _ := f.svc.Record(f.ctx, f.uid, f.lib, r); !oc.Duplicate {
		t.Fatal("keyed retry recorded twice")
	}
	r.ClientKey = "q-2"
	if oc, _ := f.svc.Record(f.ctx, f.uid, f.lib, r); oc.Duplicate {
		t.Fatal("different key treated as duplicate")
	}
	// Another learner's identical result is not a duplicate of ours.
	if oc, _ := f.svc.Record(f.ctx, f.other, f.lib, r); oc.Duplicate {
		t.Fatal("cross-user duplicate")
	}
}

func TestWebEntryPoints(t *testing.T) {
	f := newFixture(t)
	l := f.lib.Lessons["linux-files"]
	if err := f.svc.Viewed(f.ctx, f.uid, l); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Viewed(f.ctx, f.uid, l); err != nil {
		t.Fatal(err)
	}
	sk, _ := f.st.ListSkills(f.ctx, f.uid)
	for _, s := range sk {
		if len(s.Evidence) != 1 || EffectiveLevel(s) != 1 {
			t.Fatalf("views: %+v", s)
		}
	}
	res, err := f.svc.SubmitQuiz(f.ctx, f.uid, l, []string{"1", "/", "1,2,0"})
	if err != nil || res.Correct != 3 {
		t.Fatalf("quiz %+v %v", res, err)
	}
	f.wantLevel("ls", 2)
	f.advance(SessionWindow)
	if err := f.svc.LabResult(f.ctx, f.uid, l, &store.LabResult{LabID: l.Lab.ID, Passed: true, StepsPassed: 2, StepsTotal: 2}); err != nil {
		t.Fatal(err)
	}
	f.wantLevel("ls", 3)
	// Old entry point: score 0..1, interview -> mock. Too early for level 4.
	if err := f.svc.RecordResult(f.ctx, f.uid, l, "interview", 1.0, "self-graded"); err != nil {
		t.Fatal(err)
	}
	f.wantLevel("ls", 3)
	f.advance(Level4Wait)
	if err := f.svc.RecordResult(f.ctx, f.uid, l, "interview", 1.0, "self-graded"); err != nil {
		t.Fatal(err)
	}
	f.wantLevel("ls", 4)
	evs, _ := f.st.ListEvents(f.ctx, f.uid, "", 10)
	if len(evs) != 2 || evs[0].Score == nil || *evs[0].Score != 1 || !strings.HasPrefix(evs[0].Body, "mock: ") {
		t.Fatalf("events: %+v", evs)
	}
}

func TestLegacyEvidenceKeepsStoredLevel(t *testing.T) {
	f := newFixture(t)
	// A skill raised before marker evidence existed.
	old := f.clock.Add(-30 * 24 * time.Hour)
	if err := f.st.RaiseSkill(f.ctx, f.uid, "chmod", 3, store.Evidence{At: old, Source: "lab", Ref: "linux-permissions"}); err != nil {
		t.Fatal(err)
	}
	f.wantLevel("chmod", 3)
	// 30 days at 3 counts for the 7-day wait.
	f.rec("topic:chmod", "mock", 80, "no-ai")
	f.wantLevel("chmod", 4)
}

func TestState(t *testing.T) {
	f := newFixture(t)
	l := f.lib.Lessons["linux-files"]
	if err := f.svc.Viewed(f.ctx, f.uid, l); err != nil {
		t.Fatal(err)
	}
	f.advance(time.Minute)
	f.rec("linux-files", "teach-check", 75, "ok")
	f.rec("round:dsa-oa", "mock", 60, "")
	for _, p := range []*store.Proposal{
		{UserID: f.uid, Kind: "fix", Target: "linux-files", Content: "x", Reason: "y"},
		{UserID: f.uid, Kind: "ui", Target: "ui", Content: "x", Reason: "y"},
		{UserID: f.other, Kind: "fix", Target: "linux-files", Content: "x", Reason: "y"},
	} {
		if err := f.st.AddProposal(f.ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	ps, _ := f.st.ListProposals(f.ctx, store.ProposalOpen, 10)
	for _, p := range ps {
		if p.Kind == "ui" {
			if err := f.st.DecideProposal(f.ctx, p.ID, f.uid, store.ProposalApproved, ""); err != nil {
				t.Fatal(err)
			}
		}
	}

	st, err := f.svc.State(f.ctx, f.uid, f.lib)
	if err != nil {
		t.Fatal(err)
	}
	if st.Now.Track != "linux" || st.Now.Lesson != "linux-files" || st.Now.Goal != "-" || st.Now.Deadline != "-" {
		t.Errorf("now: %+v", st.Now)
	}
	ls := st.Skills["ls"]
	if ls.Level != 2 || ls.Updated != "2026-12-01" || ls.EvidenceCount != 2 || ls.Track != "linux" || ls.Last == nil || ls.Last.Kind != "teach-check" {
		t.Errorf("skills[ls]: %+v", ls)
	}
	if st.PendingProposals != 1 {
		t.Errorf("pending proposals %d", st.PendingProposals)
	}
	if st.User.Email != "ada@example.com" || len(st.Tracks) != 2 || len(st.RecentResults) != 2 || st.RecentResults[0].Ref != "round:dsa-oa" || st.RecentResults[0].Score != 60 {
		t.Errorf("extras: %+v", st)
	}

	// JSON names are the harness contract.
	b, _ := json.Marshal(st)
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"now", "skills", "pending_proposals"} {
		if _, ok := m[k]; !ok {
			t.Errorf("state JSON lacks %q: %s", k, b)
		}
	}
	for _, k := range []string{`"track":"linux"`, `"lesson":"linux-files"`, `"goal":"-"`, `"deadline":"-"`, `"level":2`, `"updated":"2026-12-01"`, `"evidence_count":2`} {
		if !strings.Contains(string(b), k) {
			t.Errorf("state JSON lacks %s: %s", k, b)
		}
	}

	// Another learner: empty skills, nothing leaked, now falls back to next lesson.
	so, err := f.svc.State(f.ctx, f.other, f.lib)
	if err != nil {
		t.Fatal(err)
	}
	if len(so.Skills) != 0 || so.PendingProposals != 1 || len(so.RecentResults) != 0 || so.Now.Lesson == "-" {
		t.Errorf("other: %+v", so)
	}
	// Without a library.
	if s0, err := f.svc.State(f.ctx, f.uid, nil); err != nil || s0.Now.Track != "-" || s0.Now.Lesson != "linux-files" || len(s0.Tracks) != 0 || s0.Skills["ls"].Level != 2 {
		t.Errorf("nil lib: %+v %v", s0, err)
	}
}
