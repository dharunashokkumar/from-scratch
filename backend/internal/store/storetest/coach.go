package storetest

import (
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

func testPlan(t *testing.T, s store.Store) {
	a, b := mkUser(t, s, "a@example.com"), mkUser(t, s, "b@example.com")
	_, err := s.GetPlan(ctx, a.ID)
	wantErr(t, err, store.ErrNotFound)
	p := &store.Plan{UserID: a.ID, Status: store.PlanAsking, JobID: 7, Talk: []store.Turn{{Who: "coach", Text: "When?", Choices: []string{"soon"}}}}
	must(t, s.SavePlan(ctx, p))
	wantErr(t, s.SavePlan(ctx, &store.Plan{UserID: a.ID}), store.ErrConflict) // a second first plan
	stale := *p
	at := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	p.Status, p.MadeBy, p.JobID, p.Auto, p.CoachedAt = store.PlanReady, store.PlanByClaude, 0, true, &at
	p.Items = []store.PlanItem{{LessonID: "x", Why: "first"}, {LessonID: "y"}}
	must(t, s.SavePlan(ctx, p))
	wantErr(t, s.SavePlan(ctx, &stale), store.ErrConflict)
	got, err := s.GetPlan(ctx, a.ID)
	must(t, err)
	if got.Version != p.Version || got.Status != store.PlanReady || got.MadeBy != store.PlanByClaude || !got.Auto || got.JobID != 0 || len(got.Items) != 2 || got.Items[0].Why != "first" ||
		len(got.Talk) != 1 || got.Talk[0].Choices[0] != "soon" || got.CoachedAt == nil || !got.CoachedAt.Equal(at) {
		t.Fatalf("plan = %+v", got)
	}
	got.Talk[0].Choices[0] = "changed" // a reader has its own copy
	got, err = s.GetPlan(ctx, a.ID)
	must(t, err)
	if got.Talk[0].Choices[0] != "soon" {
		t.Fatal("the stored plan changed without a save")
	}
	wantErr(t, s.SavePlan(ctx, &store.Plan{UserID: 1 << 40}), store.ErrNotFound)
	_, err = s.GetPlan(ctx, b.ID)
	wantErr(t, err, store.ErrNotFound)
}

func testOwnLessons(t *testing.T, s store.Store) {
	a, b := mkUser(t, s, "a@example.com"), mkUser(t, s, "b@example.com")
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	add := func(u *store.User, topic string, max int) (*store.OwnLesson, bool) {
		t.Helper()
		l := &store.OwnLesson{UserID: u.ID, Topic: topic, Status: store.OwnWriting, CreatedAt: now}
		ok, err := s.AddOwnLesson(ctx, l, now.Add(-time.Hour), max)
		must(t, err)
		return l, ok
	}
	l1, ok := add(a, "pointers", 2)
	if !ok || l1.ID == 0 {
		t.Fatalf("first lesson: %v %+v", ok, l1)
	}
	_, _ = add(a, "maps", 2)
	if _, ok := add(a, "third", 2); ok {
		t.Fatal("limit not kept")
	}
	if _, ok := add(b, "own", 2); !ok {
		t.Fatal("the limit is per learner")
	}
	late := &store.OwnLesson{UserID: a.ID, Topic: "next day", Status: store.OwnWriting, CreatedAt: now.Add(24 * time.Hour)}
	ok, err := s.AddOwnLesson(ctx, late, now.Add(time.Hour), 1)
	must(t, err)
	if !ok {
		t.Fatal("lessons from before since were counted")
	}
	must(t, s.DeleteOwnLesson(ctx, a.ID, late.ID))
	l1.JobID = 9
	must(t, s.UpdateOwnLesson(ctx, l1, 0))
	l1.Status, l1.Title, l1.Body, l1.Practice = store.OwnReady, "Pointers", "text", "exercises: []"
	wantErr(t, s.UpdateOwnLesson(ctx, l1, 8), store.ErrConflict)
	theirs := *l1
	theirs.UserID = b.ID
	wantErr(t, s.UpdateOwnLesson(ctx, &theirs, 9), store.ErrConflict)
	must(t, s.UpdateOwnLesson(ctx, l1, 9))
	wantErr(t, s.UpdateOwnLesson(ctx, l1, 9), store.ErrConflict) // finished once
	ls, err := s.ListOwnLessons(ctx, a.ID)
	must(t, err)
	if len(ls) != 2 || ls[0].Title != "Pointers" || ls[0].Body != "text" || ls[0].Practice != "exercises: []" || ls[0].Status != store.OwnReady || ls[0].Topic != "pointers" || ls[1].Topic != "maps" {
		t.Fatalf("lessons = %+v", ls)
	}
	wantErr(t, s.DeleteOwnLesson(ctx, b.ID, l1.ID), store.ErrNotFound)
	must(t, s.DeleteOwnLesson(ctx, a.ID, l1.ID))
	ls, err = s.ListOwnLessons(ctx, a.ID)
	must(t, err)
	if len(ls) != 1 || ls[0].Topic != "maps" {
		t.Fatalf("after deleting one: %+v", ls)
	}
	wantErr(t, s.DeleteOwnLesson(ctx, a.ID, l1.ID), store.ErrNotFound)
}
