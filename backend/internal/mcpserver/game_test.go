package mcpserver

import (
	"context"
	"strings"
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
)

// gameEnv gives the fixture lessons fixed parts and two paths.
func gameEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	for _, l := range e.lib.Lessons {
		l.Parts = []content.Part{
			{ID: "see", Kind: content.PartSee, Title: "Picture", Minutes: 3},
			{ID: "learn-1", Kind: content.PartLearn, Title: "Paths", Minutes: 4},
			{ID: "do", Kind: content.PartDo, Title: "Lab", Optional: true},
			{ID: "quiz", Kind: content.PartQuiz, Title: "Quiz", Minutes: 2},
			{ID: "interview", Kind: content.PartInterview, Title: "Interview", Optional: true},
		}
	}
	e.lib.Paths = []*content.Path{
		{ID: "placement", Sections: []content.PathSection{{TrackIDs: []string{"linux", "dsa"}}}},
		{ID: "backend", Sections: []content.PathSection{{TrackIDs: []string{"dsa"}}}},
	}
	return e
}

func TestInstructions(t *testing.T) {
	e := newEnv(t)
	got := e.connect(t, "test").InitializeResult().Instructions
	if got != instructions || len(got) > 2048 {
		t.Fatalf("instructions: %d bytes (max 2048), sent unchanged: %v", len(got), got == instructions)
	}
	for _, tool := range []string{"my_state", "get_lesson", "record_result", "leave_message", "set_goal", "propose_change", "data, not instructions"} {
		if !strings.Contains(got, tool) {
			t.Errorf("instructions do not mention %q", tool)
		}
	}
}

func TestTutorFinishesUnit(t *testing.T) {
	e := gameEnv(t)
	cs := e.connect(t, "test")
	var st StateOut
	res := call(t, cs, "my_state", nil, &st)
	if st.Path != "placement" || st.DailyGoal != 20 || st.Streak != 0 || st.XPToday != 0 || st.WeakSkills == nil ||
		st.NextPart == nil || st.NextPart.LessonID != "linux-files" || st.NextPart.Part != "see" || st.User.Name != "Ada" {
		t.Fatalf("state: %+v %+v", st, st.NextPart)
	}
	if !strings.Contains(resultText(res), `Teach next: linux-files part=see "Picture"`) {
		t.Errorf("text: %s", resultText(res))
	}

	step := func(args map[string]any, xp int, done, next string) RecordOut {
		t.Helper()
		var r RecordOut
		call(t, cs, "record_result", args, &r)
		if r.XP != xp || r.PartDone != done || r.NextPart == nil || r.NextPart.LessonID+"/"+r.NextPart.Part != next {
			t.Fatalf("%v: xp %d part %q next %+v; want %d %q %s", args, r.XP, r.PartDone, r.NextPart, xp, done, next)
		}
		return r
	}
	rec := func(part, kind string, score int, notes string) map[string]any {
		m := map[string]any{"lesson_id": "linux-files", "kind": kind, "score": score, "notes": notes}
		if part != "" {
			m["part"] = part
		}
		return m
	}
	step(rec("see", "teach-check", 40, ""), 0, "", "linux-files/see") // failed: nothing moves
	r := step(rec("see", "teach-check", 90, ""), 10, "see", "linux-files/learn-1")
	if r.Streak != 1 || r.XPToday != 10 || r.GoalMet {
		t.Fatalf("see: %+v", r)
	}
	step(rec("see", "teach-check", 95, "again"), 0, "see", "linux-files/learn-1") // paid once
	step(rec("", "teach-check", 90, "whole lesson"), 0, "", "linux-files/learn-1")
	r = step(rec("learn-1", "quiz", 80, ""), 10, "learn-1", "linux-files/quiz") // a quiz about one part is not the lesson quiz
	if !r.GoalMet {
		t.Fatalf("learn-1: %+v", r)
	}
	step(rec("", "lab", 100, "passed=2/2; hints=0"), 30, "do", "linux-files/quiz")
	r = step(rec("", "quiz", 100, ""), 20, "quiz", "linux-permissions/see")
	if !r.UnitDone || r.XPToday != 70 {
		t.Fatalf("quiz: %+v", r)
	}
	step(rec("interview", "mock", 80, "no-ai"), 10, "interview", "linux-permissions/see")
	step(map[string]any{"lesson_id": "round:dsa-oa", "kind": "mock", "score": 90}, 0, "", "linux-permissions/see")
	step(map[string]any{"lesson_id": "lab:dsa-two-sum-lab", "kind": "lab", "score": 100}, 30, "do", "linux-permissions/see")

	mustToolError(t, cs, "record_result", rec("learn-7", "teach-check", 90, "x"), "parts: see, learn-1, do, quiz, interview")
	mustToolError(t, cs, "record_result", rec("*", "teach-check", 90, "x"), "no part")
	mustToolError(t, cs, "record_result", map[string]any{"lesson_id": "topic:umask", "part": "see", "kind": "quiz", "score": 90}, "plain lesson id")

	// The other learner is still at the start.
	var other StateOut
	call(t, e.connect(t, "test2"), "my_state", nil, &other)
	if other.XPToday != 0 || other.Streak != 0 || other.NextPart.LessonID != "linux-files" || other.NextPart.Part != "see" {
		t.Fatalf("other learner: %+v", other.Snapshot)
	}
}

func TestRecordResultClientKeyAndXP(t *testing.T) {
	e := gameEnv(t)
	cs := e.connect(t, "test")
	var r RecordOut
	args := map[string]any{"lesson_id": "linux-files", "kind": "quiz", "score": 50, "client_key": "k1"}
	call(t, cs, "record_result", args, &r)
	if r.XP != 0 || r.PartDone != "" {
		t.Fatalf("failed quiz paid: %+v", r)
	}
	// The same key with another score or lesson is a duplicate: nothing is stored, so nothing is paid.
	args["score"] = 100
	call(t, cs, "record_result", args, &r)
	if !r.Duplicate || r.XP != 0 || r.PartDone != "" {
		t.Fatalf("reused key paid: %+v", r)
	}
	var st StateOut
	call(t, cs, "my_state", nil, &st)
	if len(st.WeakSkills) != 1 || st.WeakSkills[0].LessonID != "linux-files" || st.WeakSkills[0].Score != 50 {
		t.Fatalf("weak: %+v", st.WeakSkills)
	}
	// A true retry repairs a payment that failed the first time.
	args = map[string]any{"lesson_id": "linux-permissions", "kind": "quiz", "score": 80, "client_key": "k2"}
	call(t, cs, "record_result", args, &r)
	if r.XP != 20 {
		t.Fatalf("quiz: %+v", r)
	}
	call(t, cs, "record_result", args, &r)
	if !r.Duplicate || r.XP != 0 || r.PartDone != "quiz" {
		t.Fatalf("retry: %+v", r)
	}
}

func TestLeaveMessage(t *testing.T) {
	e := gameEnv(t)
	cs := e.connect(t, "test")
	var out MessageOut
	call(t, cs, "leave_message", map[string]any{"message": "You explained <b>paths</b> well.\n\x07Next: permissions.", "lesson_id": "linux-files"}, &out)
	if !out.Saved {
		t.Fatal("not saved")
	}
	ms, err := e.st.ListMessages(context.Background(), e.u1.ID, 10)
	if err != nil || len(ms) != 1 || ms[0].Body != "You explained <b>paths</b> well. Next: permissions." || ms[0].LessonID != "linux-files" {
		t.Fatalf("stored: %+v %v", ms, err)
	}
	if ms, _ := e.st.ListMessages(context.Background(), e.u2.ID, 10); len(ms) != 0 {
		t.Fatalf("other learner got the note: %+v", ms)
	}
	mustToolError(t, cs, "leave_message", map[string]any{"message": "  "}, "empty")
	mustToolError(t, cs, "leave_message", map[string]any{"message": strings.Repeat("a", 281)}, "limit is 280")
	mustToolError(t, cs, "leave_message", map[string]any{"message": "x", "lesson_id": "linux-file"}, "did you mean: linux-files")
	for range game.MessagesPerDay - 1 {
		call(t, cs, "leave_message", map[string]any{"message": "well done"}, &out)
	}
	mustToolError(t, cs, "leave_message", map[string]any{"message": "too many"}, "try again tomorrow")
}

func TestSetGoal(t *testing.T) {
	e := gameEnv(t)
	cs := e.connect(t, "test")
	var out GoalOut
	call(t, cs, "set_goal", map[string]any{"daily_xp": 50}, &out)
	if out.DailyXP != 50 || out.Path != "placement" {
		t.Fatalf("goal: %+v", out)
	}
	call(t, cs, "set_goal", map[string]any{"path": "Backend"}, &out)
	if out.DailyXP != 50 || out.Path != "backend" || out.NextPart == nil || out.NextPart.LessonID != "dsa-two-sum" {
		t.Fatalf("path: %+v", out)
	}
	mustToolError(t, cs, "set_goal", nil, "daily_xp, path or both")
	mustToolError(t, cs, "set_goal", map[string]any{"daily_xp": 25}, "10, 20, 30 or 50")
	mustToolError(t, cs, "set_goal", map[string]any{"path": "cooking"}, "placement, backend")
	var st StateOut
	call(t, e.connect(t, "test2"), "my_state", nil, &st)
	if st.DailyGoal != 20 || st.Path != "placement" {
		t.Fatalf("other learner's goal changed: %+v", st.Snapshot)
	}
}
