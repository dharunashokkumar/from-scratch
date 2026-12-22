package storetest

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func testPrefs(t *testing.T, s store.Store) {
	a, b := mkUser(t, s, "a@example.com"), mkUser(t, s, "b@example.com")
	_, err := s.GetPrefs(ctx, a.ID)
	wantErr(t, err, store.ErrNotFound)
	p := &store.Prefs{UserID: a.ID, PathID: "placement", Experience: "new", DailyXP: 20, Timezone: "Asia/Kolkata", RemindAt: "19:30"}
	must(t, s.SavePrefs(ctx, p))
	if p.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt not set")
	}
	p2 := *p
	p2.PathID, p2.DailyXP, p2.Onboarded, p2.RemindAt = "devops", 50, true, ""
	must(t, s.SavePrefs(ctx, &p2))
	got, err := s.GetPrefs(ctx, a.ID)
	must(t, err)
	if !got.UpdatedAt.Equal(p2.UpdatedAt) {
		t.Fatalf("UpdatedAt %v, want %v", got.UpdatedAt, p2.UpdatedAt)
	}
	got.UpdatedAt = p2.UpdatedAt
	if *got != p2 {
		t.Fatalf("prefs = %+v, want %+v", *got, p2)
	}
	_, err = s.GetPrefs(ctx, b.ID)
	wantErr(t, err, store.ErrNotFound)
}

func testXP(t *testing.T, s store.Store) {
	a, b := mkUser(t, s, "a@example.com"), mkUser(t, s, "b@example.com")
	add := func(u *store.User, kind, ref string, xp int, day time.Time, wantIn bool, wantDay int) {
		t.Helper()
		in, total, err := s.AddXP(ctx, &store.XPEvent{UserID: u.ID, Kind: kind, Ref: ref, XP: xp, Day: day})
		must(t, err)
		if in != wantIn || total != wantDay {
			t.Fatalf("AddXP(%s %s) = %v, %d; want %v, %d", kind, ref, in, total, wantIn, wantDay)
		}
	}
	d1, d2 := date(2026, 12, 21), date(2026, 12, 22)
	add(a, store.XPKindPart, "l/see", 10, d1, true, 10)
	add(a, store.XPKindPart, "l/see", 10, d1, false, 10)
	add(a, store.XPKindPart, "l/see", 10, d2, false, 0) // paid once, whatever the day
	add(a, store.XPKindQuiz, "l", 20, d2, true, 20)
	add(a, store.XPKindLab, "l", 30, d2, true, 50) // same ref, other kind
	add(b, store.XPKindPart, "l/see", 10, d2, true, 10)
	add(a, store.XPKindReview, "2026-12-22", 10, d2, true, 60)

	days, err := s.ListXPDays(ctx, a.ID)
	must(t, err)
	if len(days) != 2 || !days[0].Day.Equal(d1) || days[0].XP != 10 || days[0].Reviews != 0 ||
		!days[1].Day.Equal(d2) || days[1].XP != 60 || days[1].Reviews != 1 {
		t.Fatalf("days = %+v", days)
	}
	days, err = s.ListXPDays(ctx, b.ID)
	must(t, err)
	if len(days) != 1 || days[0].XP != 10 {
		t.Fatalf("b's days = %+v", days)
	}
}

// testXPConcurrent: many simultaneous payments of one ref pay once, and of
// different refs each caller sees a different day total.
func testXPConcurrent(t *testing.T, s store.Store) {
	u := mkUser(t, s, "race@example.com")
	day := date(2026, 12, 22)
	run := func(ref func(i int) string) (paid int, totals map[int]bool) {
		totals = map[int]bool{}
		var mu sync.Mutex
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				in, total, err := s.AddXP(ctx, &store.XPEvent{UserID: u.ID, Kind: store.XPKindPart, Ref: ref(i), XP: 10, Day: day})
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				defer mu.Unlock()
				if in {
					paid++
					totals[total] = true
				}
			}()
		}
		wg.Wait()
		return paid, totals
	}
	if paid, _ := run(func(int) string { return "same" }); paid != 1 {
		t.Fatalf("one ref paid %d times", paid)
	}
	if paid, totals := run(func(i int) string { return fmt.Sprint("ref-", i) }); paid != 8 || len(totals) != 8 {
		t.Fatalf("paid %d, totals %v; want 8 different totals", paid, totals)
	}
}

func testParts(t *testing.T, s store.Store) {
	a, b := mkUser(t, s, "a@example.com"), mkUser(t, s, "b@example.com")
	t0 := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	mark := func(u *store.User, lesson, part string, at time.Time, want bool) {
		t.Helper()
		in, err := s.MarkPart(ctx, &store.PartDone{UserID: u.ID, LessonID: lesson, PartID: part, DoneAt: at})
		must(t, err)
		if in != want {
			t.Fatalf("MarkPart(%s/%s) = %v, want %v", lesson, part, in, want)
		}
	}
	mark(a, "l1", "learn-1", t0.Add(time.Minute), true)
	mark(a, "l1", "see", t0, true)
	mark(a, "l1", "see", t0.Add(time.Hour), false)
	mark(a, "l1", store.UnitPart, t0.Add(2*time.Minute), true)
	mark(b, "l2", "see", t0, true)
	ps, err := s.ListParts(ctx, a.ID)
	must(t, err)
	if len(ps) != 3 || ps[0].PartID != "see" || !ps[0].DoneAt.Equal(t0) || ps[1].PartID != "learn-1" || ps[2].PartID != store.UnitPart {
		t.Fatalf("parts = %+v", ps)
	}
	for _, p := range ps {
		if p.UserID != a.ID || p.LessonID != "l1" {
			t.Fatalf("someone else's part: %+v", p)
		}
	}
}

func testReviews(t *testing.T, s store.Store) {
	a, b := mkUser(t, s, "a@example.com"), mkUser(t, s, "b@example.com")
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	put := func(u *store.User, id string, due time.Time) {
		t.Helper()
		must(t, s.PutReview(ctx, &store.ReviewItem{UserID: u.ID, ExerciseID: id, DueAt: due, UpdatedAt: now}))
	}
	put(a, "x2", now)
	put(a, "x1", now.Add(-time.Hour))
	put(a, "later", now.Add(time.Hour))
	put(b, "bs", now.Add(-2*time.Hour))
	due := func(u *store.User, at time.Time, limit int) (out string) {
		t.Helper()
		rs, err := s.ListDueReviews(ctx, u.ID, at, limit)
		must(t, err)
		for _, r := range rs {
			out += r.ExerciseID + " "
		}
		return out
	}
	if got := due(a, now, 0); got != "x1 x2 " {
		t.Fatalf("due = %q", got)
	}
	if got := due(a, now, 1); got != "x1 " {
		t.Fatalf("due limit 1 = %q", got)
	}
	move := func(u *store.User, id string, from int, want bool) {
		t.Helper()
		ok, err := s.MoveReview(ctx, u.ID, id, from, from+1, now, now.Add(72*time.Hour))
		must(t, err)
		if ok != want {
			t.Fatalf("MoveReview(%s, from %d) = %v, want %v", id, from, ok, want)
		}
	}
	move(b, "x1", 0, false)    // not b's
	move(a, "x1", 1, false)    // wrong stage
	move(a, "later", 0, false) // not due
	move(a, "x1", 0, true)
	move(a, "x1", 1, false) // moved: not due any more
	r, err := s.GetReview(ctx, a.ID, "x1")
	must(t, err)
	if r.Stage != 1 || !r.DueAt.Equal(now.Add(72*time.Hour)) {
		t.Fatalf("x1 = %+v", r)
	}
	put(a, "x1", now) // wrong again: back to stage 0
	if r, err = s.GetReview(ctx, a.ID, "x1"); err != nil || r.Stage != 0 {
		t.Fatalf("x1 after a wrong answer = %+v, %v", r, err)
	}
	_, err = s.GetReview(ctx, b.ID, "x1")
	wantErr(t, err, store.ErrNotFound)
	for _, tc := range []struct {
		u    *store.User
		id   string
		from int
		want bool
	}{{b, "x2", 0, false}, {a, "x2", 1, false}, {a, "later", 0, false}, {a, "x2", 0, true}, {a, "x2", 0, false}} {
		ok, err := s.DropReview(ctx, tc.u.ID, tc.id, tc.from, now)
		must(t, err)
		if ok != tc.want {
			t.Fatalf("DropReview(%s) = %v, want %v", tc.id, ok, tc.want)
		}
	}
	if got := due(a, now.Add(24*time.Hour), 0); got != "x1 later " {
		t.Fatalf("due tomorrow = %q", got)
	}
	if got := due(b, now, 0); got != "bs " {
		t.Fatalf("b's due = %q", got)
	}
}

func testMessages(t *testing.T, s store.Store) {
	a, b := mkUser(t, s, "a@example.com"), mkUser(t, s, "b@example.com")
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	since := now.Add(-10 * time.Hour)
	add := func(u *store.User, body string, at time.Time, want bool) int64 {
		t.Helper()
		m := &store.LearnerMessage{UserID: u.ID, Body: body, LessonID: "l1", CreatedAt: at}
		ok, err := s.AddMessage(ctx, m, since, 2)
		must(t, err)
		if ok != want || ok != (m.ID != 0) {
			t.Fatalf("AddMessage(%s) = %v id %d, want %v", body, ok, m.ID, want)
		}
		return m.ID
	}
	add(a, "yesterday", since.Add(-time.Hour), true)
	one := add(a, "one", now, true)
	two := add(a, "two <b>", now.Add(time.Minute), true)
	add(a, "three", now, false)
	add(b, "b's own limit", now, true)
	list := func(u *store.User) (out string) {
		t.Helper()
		ms, err := s.ListMessages(ctx, u.ID, 0)
		must(t, err)
		for _, m := range ms {
			if m.UserID != u.ID || m.LessonID != "l1" || m.DismissedAt != nil {
				t.Fatalf("message = %+v", m)
			}
			out += m.Body + "|"
		}
		return out
	}
	if got := list(a); got != "two <b>|one|yesterday|" {
		t.Fatalf("a's messages = %q", got)
	}
	wantErr(t, s.DismissMessage(ctx, b.ID, one), store.ErrNotFound) // not b's
	wantErr(t, s.DismissMessage(ctx, a.ID, two+999), store.ErrNotFound)
	if got := list(a); got != "two <b>|one|yesterday|" {
		t.Fatalf("b dismissed a's message: %q", got)
	}
	must(t, s.DismissMessage(ctx, a.ID, one))
	must(t, s.DismissMessage(ctx, a.ID, one))
	if got := list(a); got != "two <b>|yesterday|" {
		t.Fatalf("after dismiss = %q", got)
	}
	add(a, "dismissed ones still count", now, false)
	if got := list(b); got != "b's own limit|" {
		t.Fatalf("b's messages = %q", got)
	}
}

func testMessagesConcurrent(t *testing.T, s store.Store) {
	u := mkUser(t, s, "race@example.com")
	now := time.Now()
	var wg sync.WaitGroup
	added := make([]bool, 12)
	for i := range added {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var err error
			if added[i], err = s.AddMessage(ctx, &store.LearnerMessage{UserID: u.ID, Body: "hi", CreatedAt: now}, now.Add(-time.Hour), 5); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	n := 0
	for _, ok := range added {
		if ok {
			n++
		}
	}
	if n != 5 {
		t.Fatalf("%d messages stored, want 5", n)
	}
}

func testGameUnknownUser(t *testing.T, s store.Store) {
	const nobody = 999999
	wantErr(t, s.SavePrefs(ctx, &store.Prefs{UserID: nobody, PathID: "p", DailyXP: 20, Timezone: "UTC"}), store.ErrNotFound)
	_, _, err := s.AddXP(ctx, &store.XPEvent{UserID: nobody, Kind: store.XPKindPart, Ref: "x", XP: 10, Day: date(2026, 1, 1)})
	wantErr(t, err, store.ErrNotFound)
	_, err = s.MarkPart(ctx, &store.PartDone{UserID: nobody, LessonID: "l", PartID: "see"})
	wantErr(t, err, store.ErrNotFound)
	wantErr(t, s.PutReview(ctx, &store.ReviewItem{UserID: nobody, ExerciseID: "x"}), store.ErrNotFound)
	_, err = s.AddMessage(ctx, &store.LearnerMessage{UserID: nobody, Body: "x"}, time.Time{}, 5)
	wantErr(t, err, store.ErrNotFound)
}
