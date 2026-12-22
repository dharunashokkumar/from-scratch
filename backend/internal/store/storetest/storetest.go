// Package storetest is the conformance suite every store.Store implementation
// must pass (store/mem and store/pg both run it).
package storetest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// Run runs every conformance test. newStore must return a fresh, empty store
// for each call (and register its own cleanup).
func Run(t *testing.T, newStore func(t *testing.T) store.Store) {
	tests := []struct {
		name string
		fn   func(t *testing.T, s store.Store)
	}{
		{"Users", testUsers},
		{"Sessions", testSessions},
		{"APITokens", testAPITokens},
		{"DeviceCodes", testDeviceCodes},
		{"Progress", testProgress},
		{"Skills", testSkills},
		{"QuizAttempts", testQuizAttempts},
		{"LabResults", testLabResults},
		{"PracticeAttempts", testPracticeAttempts},
		{"PracticeConcurrent", testPracticeConcurrent},
		{"Events", testEvents},
		{"Proposals", testProposals},
		{"Jobs", testJobs},
		{"ClaimOrdering", testClaimOrdering},
		{"ClaimConcurrent", testClaimConcurrent},
		{"RequeueStale", testRequeueStale},
		{"Changelog", testChangelog},
		{"Limits", testLimits},
		{"Prefs", testPrefs},
		{"Plan", testPlan},
		{"OwnLessons", testOwnLessons},
		{"XP", testXP},
		{"XPConcurrent", testXPConcurrent},
		{"Parts", testParts},
		{"Reviews", testReviews},
		{"Messages", testMessages},
		{"MessagesConcurrent", testMessagesConcurrent},
		{"GameUnknownUser", testGameUnknownUser},
		{"Ping", func(t *testing.T, s store.Store) {
			if err := s.Ping(context.Background()); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newStore(t)
			tc.fn(t, s)
		})
	}
}

var ctx = context.Background()

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got error %v, want %v", err, want)
	}
}

func mkUser(t *testing.T, s store.Store, email string) *store.User {
	t.Helper()
	u := &store.User{Email: email, Name: "N " + email, PasswordHash: "$argon2id$x", Role: store.RoleLearner}
	must(t, s.CreateUser(ctx, u))
	return u
}

func testUsers(t *testing.T, s store.Store) {
	n, err := s.CountUsers(ctx)
	must(t, err)
	if n != 0 {
		t.Fatalf("CountUsers = %d, want 0", n)
	}
	u := &store.User{Email: "  Alice@Example.COM ", Name: "Alice", PasswordHash: "h", Role: store.RoleOwner}
	must(t, s.CreateUser(ctx, u))
	if u.ID == 0 || u.CreatedAt.IsZero() {
		t.Fatalf("CreateUser did not set ID/CreatedAt: %+v", u)
	}
	if u.Email != "alice@example.com" {
		t.Fatalf("email not normalised: %q", u.Email)
	}
	// duplicate email, any case
	wantErr(t, s.CreateUser(ctx, &store.User{Email: "ALICE@example.com", Role: store.RoleLearner}), store.ErrConflict)

	got, err := s.UserByID(ctx, u.ID)
	must(t, err)
	if got.Email != u.Email || got.Name != "Alice" || got.PasswordHash != "h" || got.Role != store.RoleOwner || !got.CreatedAt.Equal(u.CreatedAt) {
		t.Fatalf("UserByID = %+v, want %+v", got, u)
	}
	got, err = s.UserByEmail(ctx, "aLiCe@example.com")
	must(t, err)
	if got.ID != u.ID {
		t.Fatalf("UserByEmail id = %d", got.ID)
	}
	_, err = s.UserByID(ctx, u.ID+999)
	wantErr(t, err, store.ErrNotFound)
	_, err = s.UserByEmail(ctx, "nobody@example.com")
	wantErr(t, err, store.ErrNotFound)

	// default role
	b := &store.User{Email: "bob@example.com", Name: "Bob"}
	must(t, s.CreateUser(ctx, b))
	if b.Role != store.RoleLearner {
		t.Fatalf("default role = %q", b.Role)
	}
	if err := s.CreateUser(ctx, &store.User{Email: "c@example.com", Role: "admin"}); err == nil {
		t.Fatal("invalid role accepted")
	}
	n, err = s.CountUsers(ctx)
	must(t, err)
	if n != 2 {
		t.Fatalf("CountUsers = %d, want 2", n)
	}
}

func testSessions(t *testing.T, s store.Store) {
	u := mkUser(t, s, "s@example.com")
	now := time.Now()
	sess := &store.Session{TokenHash: "th1", UserID: u.ID, ExpiresAt: now.Add(time.Hour)}
	must(t, s.CreateSession(ctx, sess))
	if sess.CreatedAt.IsZero() {
		t.Fatal("CreatedAt not set")
	}
	wantErr(t, s.CreateSession(ctx, &store.Session{TokenHash: "th1", UserID: u.ID, ExpiresAt: now.Add(time.Hour)}), store.ErrConflict)

	got, err := s.SessionUser(ctx, "th1", now)
	must(t, err)
	if got.ID != u.ID {
		t.Fatalf("SessionUser = %d", got.ID)
	}
	_, err = s.SessionUser(ctx, "th1", now.Add(2*time.Hour))
	wantErr(t, err, store.ErrNotFound)
	_, err = s.SessionUser(ctx, "missing", now)
	wantErr(t, err, store.ErrNotFound)

	must(t, s.CreateSession(ctx, &store.Session{TokenHash: "expired", UserID: u.ID, ExpiresAt: now.Add(-time.Minute)}))
	_, err = s.SessionUser(ctx, "expired", now)
	wantErr(t, err, store.ErrNotFound)

	// session for unknown user
	wantErr(t, s.CreateSession(ctx, &store.Session{TokenHash: "nouser", UserID: u.ID + 999, ExpiresAt: now.Add(time.Hour)}), store.ErrNotFound)

	must(t, s.DeleteSession(ctx, "th1"))
	_, err = s.SessionUser(ctx, "th1", now)
	wantErr(t, err, store.ErrNotFound)
	must(t, s.DeleteSession(ctx, "th1")) // idempotent
}

func testAPITokens(t *testing.T, s store.Store) {
	u := mkUser(t, s, "t@example.com")
	o := mkUser(t, s, "other@example.com")
	t1 := &store.APIToken{UserID: u.ID, Name: "cli on laptop", TokenHash: "h1"}
	must(t, s.CreateAPIToken(ctx, t1))
	if t1.ID == 0 || t1.CreatedAt.IsZero() {
		t.Fatalf("token not filled: %+v", t1)
	}
	wantErr(t, s.CreateAPIToken(ctx, &store.APIToken{UserID: u.ID, Name: "dup", TokenHash: "h1"}), store.ErrConflict)
	t2 := &store.APIToken{UserID: u.ID, Name: "mcp", TokenHash: "h2"}
	must(t, s.CreateAPIToken(ctx, t2))
	must(t, s.CreateAPIToken(ctx, &store.APIToken{UserID: o.ID, Name: "x", TokenHash: "h3"}))

	before := time.Now().Add(-time.Second)
	gu, gt, err := s.TokenUser(ctx, "h1")
	must(t, err)
	if gu.ID != u.ID || gt.ID != t1.ID || gt.Name != "cli on laptop" {
		t.Fatalf("TokenUser = %+v %+v", gu, gt)
	}
	if gt.LastUsedAt == nil || gt.LastUsedAt.Before(before) {
		t.Fatalf("LastUsedAt not touched: %v", gt.LastUsedAt)
	}
	_, _, err = s.TokenUser(ctx, "nope")
	wantErr(t, err, store.ErrNotFound)

	list, err := s.ListAPITokens(ctx, u.ID)
	must(t, err)
	if len(list) != 2 {
		t.Fatalf("ListAPITokens len = %d", len(list))
	}
	var seen1 bool
	for _, x := range list {
		if x.UserID != u.ID {
			t.Fatalf("leaked token of user %d", x.UserID)
		}
		if x.ID == t1.ID {
			seen1 = true
			if x.LastUsedAt == nil {
				t.Fatal("LastUsedAt not persisted")
			}
		}
	}
	if !seen1 {
		t.Fatal("token 1 missing from list")
	}

	// cannot revoke someone else's token
	wantErr(t, s.RevokeAPIToken(ctx, o.ID, t1.ID), store.ErrNotFound)
	wantErr(t, s.RevokeAPIToken(ctx, u.ID, t1.ID+999), store.ErrNotFound)
	must(t, s.RevokeAPIToken(ctx, u.ID, t1.ID))
	must(t, s.RevokeAPIToken(ctx, u.ID, t1.ID)) // idempotent
	_, _, err = s.TokenUser(ctx, "h1")
	wantErr(t, err, store.ErrNotFound)
	_, _, err = s.TokenUser(ctx, "h2")
	must(t, err)
	list, err = s.ListAPITokens(ctx, u.ID)
	must(t, err)
	for _, x := range list {
		if x.ID == t1.ID && x.RevokedAt == nil {
			t.Fatal("RevokedAt not set")
		}
		if x.ID == t2.ID && x.RevokedAt != nil {
			t.Fatal("wrong token revoked")
		}
	}
	empty, err := s.ListAPITokens(ctx, u.ID+999)
	must(t, err)
	if len(empty) != 0 {
		t.Fatal("tokens for unknown user")
	}
}

func testDeviceCodes(t *testing.T, s store.Store) {
	u := mkUser(t, s, "d@example.com")
	exp := time.Now().Add(10 * time.Minute)
	d := &store.DeviceCode{DeviceCodeHash: "dh1", UserCode: "wdjb-mjht", ClientName: "fromscratch cli", ExpiresAt: exp}
	must(t, s.CreateDeviceCode(ctx, d))
	if d.Status != store.DevicePending || d.CreatedAt.IsZero() {
		t.Fatalf("defaults not applied: %+v", d)
	}
	wantErr(t, s.CreateDeviceCode(ctx, &store.DeviceCode{DeviceCodeHash: "dh1", UserCode: "OTHR-CODE", ExpiresAt: exp}), store.ErrConflict)
	wantErr(t, s.CreateDeviceCode(ctx, &store.DeviceCode{DeviceCodeHash: "dh2", UserCode: "WDJB-MJHT", ExpiresAt: exp}), store.ErrConflict)

	got, err := s.DeviceByUserCode(ctx, "WDJB-MJHT")
	must(t, err)
	if got.DeviceCodeHash != "dh1" || got.ClientName != "fromscratch cli" || got.UserID != nil || !got.ExpiresAt.Round(time.Millisecond).Equal(exp.Round(time.Millisecond)) {
		t.Fatalf("DeviceByUserCode = %+v", got)
	}
	got, err = s.DeviceByUserCode(ctx, "wdjb-mjht")
	must(t, err)
	if got.DeviceCodeHash != "dh1" {
		t.Fatal("user code lookup not case-insensitive")
	}
	_, err = s.DeviceByUserCode(ctx, "NOPE-NOPE")
	wantErr(t, err, store.ErrNotFound)
	_, err = s.DeviceByHash(ctx, "missing")
	wantErr(t, err, store.ErrNotFound)

	// pending -> consumed is not allowed
	wantErr(t, s.SetDeviceStatus(ctx, "dh1", store.DeviceConsumed, nil), store.ErrConflict)
	wantErr(t, s.SetDeviceStatus(ctx, "missing", store.DeviceApproved, &u.ID), store.ErrNotFound)
	if err := s.SetDeviceStatus(ctx, "dh1", "bogus", nil); err == nil {
		t.Fatal("bogus status accepted")
	}
	must(t, s.SetDeviceStatus(ctx, "dh1", store.DeviceApproved, &u.ID))
	got, err = s.DeviceByHash(ctx, "dh1")
	must(t, err)
	if got.Status != store.DeviceApproved || got.UserID == nil || *got.UserID != u.ID {
		t.Fatalf("after approve: %+v", got)
	}
	wantErr(t, s.SetDeviceStatus(ctx, "dh1", store.DeviceApproved, &u.ID), store.ErrConflict)
	wantErr(t, s.SetDeviceStatus(ctx, "dh1", store.DeviceDenied, nil), store.ErrConflict)
	must(t, s.SetDeviceStatus(ctx, "dh1", store.DeviceConsumed, nil))
	got, err = s.DeviceByHash(ctx, "dh1")
	must(t, err)
	if got.Status != store.DeviceConsumed || got.UserID == nil || *got.UserID != u.ID {
		t.Fatalf("after consume: %+v", got)
	}
	// consumed is terminal: the token is handed out only once
	wantErr(t, s.SetDeviceStatus(ctx, "dh1", store.DeviceConsumed, nil), store.ErrConflict)

	// deny path
	must(t, s.CreateDeviceCode(ctx, &store.DeviceCode{DeviceCodeHash: "dh3", UserCode: "DENY-ME00", ExpiresAt: exp}))
	must(t, s.SetDeviceStatus(ctx, "dh3", store.DeviceDenied, nil))
	got, err = s.DeviceByHash(ctx, "dh3")
	must(t, err)
	if got.Status != store.DeviceDenied || got.UserID != nil {
		t.Fatalf("after deny: %+v", got)
	}
	wantErr(t, s.SetDeviceStatus(ctx, "dh3", store.DeviceApproved, &u.ID), store.ErrConflict)

	// concurrent consume: exactly one wins
	must(t, s.CreateDeviceCode(ctx, &store.DeviceCode{DeviceCodeHash: "dh4", UserCode: "RACE-0000", ExpiresAt: exp}))
	must(t, s.SetDeviceStatus(ctx, "dh4", store.DeviceApproved, &u.ID))
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := s.SetDeviceStatus(ctx, "dh4", store.DeviceConsumed, nil)
			if err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			} else if !errors.Is(err, store.ErrConflict) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("consume winners = %d, want 1", wins)
	}
}

func testProgress(t *testing.T, s store.Store) {
	u := mkUser(t, s, "p@example.com")
	o := mkUser(t, s, "p2@example.com")
	must(t, s.SetProgress(ctx, &store.Progress{UserID: u.ID, LessonID: "linux/02-files", Status: store.ProgressStarted}))
	must(t, s.SetProgress(ctx, &store.Progress{UserID: u.ID, LessonID: "linux/01-shell", Status: store.ProgressStarted}))
	p := &store.Progress{UserID: u.ID, LessonID: "linux/01-shell", Status: store.ProgressCompleted}
	must(t, s.SetProgress(ctx, p))
	if p.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt not set")
	}
	must(t, s.SetProgress(ctx, &store.Progress{UserID: o.ID, LessonID: "linux/01-shell", Status: store.ProgressStarted}))

	list, err := s.ListProgress(ctx, u.ID)
	must(t, err)
	if len(list) != 2 {
		t.Fatalf("len = %d", len(list))
	}
	if list[0].LessonID != "linux/01-shell" || list[0].Status != store.ProgressCompleted || list[1].LessonID != "linux/02-files" {
		t.Fatalf("ListProgress = %+v", list)
	}
	list, err = s.ListProgress(ctx, o.ID)
	must(t, err)
	if len(list) != 1 || list[0].Status != store.ProgressStarted {
		t.Fatalf("other user = %+v", list)
	}
	wantErr(t, s.SetProgress(ctx, &store.Progress{UserID: u.ID + 999, LessonID: "x", Status: store.ProgressStarted}), store.ErrNotFound)
}

func testSkills(t *testing.T, s store.Store) {
	u := mkUser(t, s, "k@example.com")
	o := mkUser(t, s, "k2@example.com")
	must(t, s.RaiseSkill(ctx, u.ID, "linux.pipes", store.SkillCanExplain, store.Evidence{Source: "quiz", Ref: "linux/01", Note: "8/10"}))
	must(t, s.RaiseSkill(ctx, u.ID, "linux.pipes", store.SkillSeen, store.Evidence{Source: "manual", Ref: "r2"}))
	must(t, s.RaiseSkill(ctx, u.ID, "linux.pipes", store.SkillCanImplement, store.Evidence{Source: "lab", Ref: "r3"}))
	must(t, s.RaiseSkill(ctx, u.ID, "dsa.arrays", store.SkillSeen, store.Evidence{Source: "agent"}))
	must(t, s.RaiseSkill(ctx, o.ID, "linux.pipes", store.SkillInterviewReady, store.Evidence{Source: "interview"}))
	if err := s.RaiseSkill(ctx, u.ID, "x", 5, store.Evidence{}); err == nil {
		t.Fatal("level 5 accepted")
	}
	if err := s.RaiseSkill(ctx, u.ID, "x", -1, store.Evidence{}); err == nil {
		t.Fatal("level -1 accepted")
	}

	list, err := s.ListSkills(ctx, u.ID)
	must(t, err)
	if len(list) != 2 {
		t.Fatalf("len = %d: %+v", len(list), list)
	}
	if list[0].SkillID != "dsa.arrays" || list[1].SkillID != "linux.pipes" {
		t.Fatalf("order: %+v", list)
	}
	k := list[1]
	if k.Level != store.SkillCanImplement {
		t.Fatalf("level = %d, want max %d", k.Level, store.SkillCanImplement)
	}
	if len(k.Evidence) != 3 || k.Evidence[0].Ref != "linux/01" || k.Evidence[0].Note != "8/10" || k.Evidence[1].Ref != "r2" || k.Evidence[2].Source != "lab" {
		t.Fatalf("evidence = %+v", k.Evidence)
	}
	for _, e := range k.Evidence {
		if e.At.IsZero() {
			t.Fatal("evidence At not set")
		}
	}
	if k.UpdatedAt.IsZero() || k.UserID != u.ID {
		t.Fatalf("skill = %+v", k)
	}
	if list[0].Evidence == nil {
		t.Fatal("evidence must be non-nil")
	}
	other, err := s.ListSkills(ctx, o.ID)
	must(t, err)
	if len(other) != 1 || other[0].Level != store.SkillInterviewReady || len(other[0].Evidence) != 1 {
		t.Fatalf("other = %+v", other)
	}
	// explicit evidence time is kept
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	must(t, s.RaiseSkill(ctx, o.ID, "z", 0, store.Evidence{At: at, Source: "manual"}))
	other, err = s.ListSkills(ctx, o.ID)
	must(t, err)
	if !other[1].Evidence[0].At.Equal(at) || other[1].Level != 0 {
		t.Fatalf("z = %+v", other[1])
	}
	wantErr(t, s.RaiseSkill(ctx, u.ID+999, "x", 1, store.Evidence{}), store.ErrNotFound)
}

func testQuizAttempts(t *testing.T, s store.Store) {
	u := mkUser(t, s, "q@example.com")
	o := mkUser(t, s, "q2@example.com")
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 3; i++ {
		a := &store.QuizAttempt{UserID: u.ID, LessonID: "l1", Score: float64(i) / 2, Correct: i, Total: 2, Answers: []string{"a", fmt.Sprint(i)}, CreatedAt: base.Add(time.Duration(i) * time.Minute)}
		must(t, s.AddQuizAttempt(ctx, a))
		if a.ID == 0 {
			t.Fatal("ID not set")
		}
	}
	must(t, s.AddQuizAttempt(ctx, &store.QuizAttempt{UserID: u.ID, LessonID: "l2", Score: 1, Correct: 1, Total: 1}))
	must(t, s.AddQuizAttempt(ctx, &store.QuizAttempt{UserID: o.ID, LessonID: "l1", Score: 1, Correct: 1, Total: 1, Answers: []string{"x"}}))

	all, err := s.ListQuizAttempts(ctx, u.ID, "", 0)
	must(t, err)
	if len(all) != 4 || all[0].LessonID != "l2" {
		t.Fatalf("all = %+v", all)
	}
	if all[0].Answers == nil || len(all[0].Answers) != 0 {
		t.Fatalf("nil answers should read back as empty: %#v", all[0].Answers)
	}
	l1, err := s.ListQuizAttempts(ctx, u.ID, "l1", 2)
	must(t, err)
	if len(l1) != 2 || l1[0].Correct != 2 || l1[1].Correct != 1 {
		t.Fatalf("l1 = %+v", l1)
	}
	if l1[0].Score != 1 || l1[0].Total != 2 || len(l1[0].Answers) != 2 || l1[0].Answers[1] != "2" {
		t.Fatalf("fields: %+v", l1[0])
	}
	if !l1[0].CreatedAt.Equal(base.Add(2 * time.Minute).Truncate(time.Microsecond)) {
		t.Fatalf("CreatedAt = %v", l1[0].CreatedAt)
	}
	wantErr(t, s.AddQuizAttempt(ctx, &store.QuizAttempt{UserID: u.ID + 999, LessonID: "l1"}), store.ErrNotFound)
}

func testLabResults(t *testing.T, s store.Store) {
	u := mkUser(t, s, "lab@example.com")
	o := mkUser(t, s, "lab2@example.com")
	r1 := &store.LabResult{UserID: u.ID, LessonID: "l1", LabID: "lab-a", Passed: false, StepsPassed: 1, StepsTotal: 3, Output: "step 2 failed"}
	must(t, s.AddLabResult(ctx, r1))
	r2 := &store.LabResult{UserID: u.ID, LessonID: "l1", LabID: "lab-a", Passed: true, StepsPassed: 3, StepsTotal: 3, Output: "ok"}
	must(t, s.AddLabResult(ctx, r2))
	must(t, s.AddLabResult(ctx, &store.LabResult{UserID: u.ID, LessonID: "l2", LabID: "lab-b", Passed: true}))
	must(t, s.AddLabResult(ctx, &store.LabResult{UserID: o.ID, LessonID: "l1", LabID: "lab-a"}))
	if r1.ID == 0 || r2.ID <= r1.ID || r1.CreatedAt.IsZero() {
		t.Fatalf("ids: %d %d", r1.ID, r2.ID)
	}
	l1, err := s.ListLabResults(ctx, u.ID, "l1", 10)
	must(t, err)
	if len(l1) != 2 || l1[0].ID != r2.ID || !l1[0].Passed || l1[0].Output != "ok" || l1[1].StepsPassed != 1 || l1[1].LabID != "lab-a" {
		t.Fatalf("l1 = %+v", l1)
	}
	all, err := s.ListLabResults(ctx, u.ID, "", -1)
	must(t, err)
	if len(all) != 3 {
		t.Fatalf("all = %d", len(all))
	}
	wantErr(t, s.AddLabResult(ctx, &store.LabResult{UserID: u.ID + 999}), store.ErrNotFound)
}

func testEvents(t *testing.T, s store.Store) {
	u := mkUser(t, s, "e@example.com")
	o := mkUser(t, s, "e2@example.com")
	score := 0.75
	evs := []*store.LearnerEvent{
		{UserID: u.ID, Kind: store.EventQuestion, LessonID: "linux/pipes", Body: "Why does grep exit 1?"},
		{UserID: u.ID, Kind: store.EventStuck, LessonID: "dsa/arrays", Body: "two pointers confuse me"},
		{UserID: u.ID, Kind: store.EventResult, LessonID: "dsa/arrays", Body: "mock interview", Score: &score},
		{UserID: o.ID, Kind: store.EventNote, LessonID: "linux/pipes", Body: "GREP note from other"},
	}
	for _, e := range evs {
		must(t, s.AddEvent(ctx, e))
		if e.ID == 0 || e.CreatedAt.IsZero() {
			t.Fatal("event not filled")
		}
	}
	all, err := s.ListEvents(ctx, u.ID, "", 0)
	must(t, err)
	if len(all) != 3 || all[0].ID != evs[2].ID || all[2].ID != evs[0].ID {
		t.Fatalf("order: %+v", all)
	}
	if all[0].Score == nil || *all[0].Score != 0.75 || all[1].Score != nil || all[0].Kind != store.EventResult {
		t.Fatalf("score: %+v", all[0])
	}
	g, err := s.ListEvents(ctx, u.ID, "GREP", 0)
	must(t, err)
	if len(g) != 1 || g[0].ID != evs[0].ID {
		t.Fatalf("body search: %+v", g)
	}
	a, err := s.ListEvents(ctx, u.ID, "DSA/arr", 0)
	must(t, err)
	if len(a) != 2 {
		t.Fatalf("lesson search: %+v", a)
	}
	// LIKE metacharacters are literal
	pct, err := s.ListEvents(ctx, u.ID, "%", 0)
	must(t, err)
	if len(pct) != 0 {
		t.Fatalf("%% matched: %+v", pct)
	}
	us, err := s.ListEvents(ctx, u.ID, "_", 0)
	must(t, err)
	if len(us) != 0 {
		t.Fatalf("_ matched: %+v", us)
	}
	lim, err := s.ListEvents(ctx, u.ID, "", 1)
	must(t, err)
	if len(lim) != 1 || lim[0].ID != evs[2].ID {
		t.Fatalf("limit: %+v", lim)
	}
	wantErr(t, s.AddEvent(ctx, &store.LearnerEvent{UserID: u.ID + 999, Kind: "note"}), store.ErrNotFound)
}

func testProposals(t *testing.T, s store.Store) {
	owner := mkUser(t, s, "owner@example.com")
	u := mkUser(t, s, "pr@example.com")
	p1 := &store.Proposal{UserID: u.ID, Kind: "lesson", Target: "linux/01", Content: "diff", Reason: "typo"}
	must(t, s.AddProposal(ctx, p1))
	if p1.ID == 0 || p1.Status != store.ProposalOpen || p1.CreatedAt.IsZero() {
		t.Fatalf("p1 = %+v", p1)
	}
	p2 := &store.Proposal{UserID: u.ID, Kind: "ui", Target: "ui/app.css", Content: "css", Reason: "contrast", Status: store.ProposalApproved}
	must(t, s.AddProposal(ctx, p2))
	if p2.Status != store.ProposalOpen {
		t.Fatal("new proposal must start open")
	}

	got, err := s.GetProposal(ctx, p1.ID)
	must(t, err)
	if got.Kind != "lesson" || got.Target != "linux/01" || got.Content != "diff" || got.Reason != "typo" || got.ReviewerID != nil || got.DecidedAt != nil {
		t.Fatalf("GetProposal = %+v", got)
	}
	_, err = s.GetProposal(ctx, p1.ID+999)
	wantErr(t, err, store.ErrNotFound)

	open, err := s.ListProposals(ctx, store.ProposalOpen, 0)
	must(t, err)
	if len(open) != 2 || open[0].ID != p2.ID {
		t.Fatalf("open = %+v", open)
	}

	if err := s.DecideProposal(ctx, p1.ID, owner.ID, store.ProposalOpen, ""); err == nil {
		t.Fatal("decide with open accepted")
	}
	wantErr(t, s.DecideProposal(ctx, p1.ID+999, owner.ID, store.ProposalApproved, ""), store.ErrNotFound)
	must(t, s.DecideProposal(ctx, p1.ID, owner.ID, store.ProposalApproved, "nice"))
	wantErr(t, s.DecideProposal(ctx, p1.ID, owner.ID, store.ProposalRejected, "changed mind"), store.ErrConflict)
	must(t, s.DecideProposal(ctx, p2.ID, owner.ID, store.ProposalRejected, "no"))

	got, err = s.GetProposal(ctx, p1.ID)
	must(t, err)
	if got.Status != store.ProposalApproved || got.ReviewerID == nil || *got.ReviewerID != owner.ID || got.ReviewNote != "nice" || got.DecidedAt == nil {
		t.Fatalf("decided = %+v", got)
	}
	open, err = s.ListProposals(ctx, store.ProposalOpen, 0)
	must(t, err)
	if len(open) != 0 {
		t.Fatalf("open after decide = %+v", open)
	}
	appr, err := s.ListProposals(ctx, store.ProposalApproved, 0)
	must(t, err)
	if len(appr) != 1 || appr[0].ID != p1.ID {
		t.Fatalf("approved = %+v", appr)
	}
	all, err := s.ListProposals(ctx, "", 0)
	must(t, err)
	if len(all) != 2 {
		t.Fatalf("all = %+v", all)
	}
	wantErr(t, s.AddProposal(ctx, &store.Proposal{UserID: u.ID + 999, Kind: "fix"}), store.ErrNotFound)
}

func testJobs(t *testing.T, s store.Store) {
	u := mkUser(t, s, "j@example.com")
	o := mkUser(t, s, "j2@example.com")
	j := &store.Job{UserID: u.ID, Kind: store.JobExplainDeeper, LessonID: "linux/01", Prompt: "explain pipes", Status: store.JobDone}
	must(t, s.CreateJob(ctx, j))
	if j.ID == 0 || j.Status != store.JobQueued || j.CreatedAt.IsZero() {
		t.Fatalf("job = %+v", j)
	}
	got, err := s.GetJob(ctx, u.ID, j.ID)
	must(t, err)
	if got.Kind != store.JobExplainDeeper || got.Prompt != "explain pipes" || got.LessonID != "linux/01" || got.StartedAt != nil || got.FinishedAt != nil {
		t.Fatalf("GetJob = %+v", got)
	}
	_, err = s.GetJob(ctx, o.ID, j.ID)
	wantErr(t, err, store.ErrNotFound)
	_, err = s.ClaimNextJob(ctx, o.ID)
	wantErr(t, err, store.ErrNotFound)

	c, err := s.ClaimNextJob(ctx, u.ID)
	must(t, err)
	if c.ID != j.ID || c.Status != store.JobRunning || c.StartedAt == nil {
		t.Fatalf("claimed = %+v", c)
	}
	_, err = s.ClaimNextJob(ctx, u.ID)
	wantErr(t, err, store.ErrNotFound)

	must(t, s.AppendJobOutput(ctx, j.ID, "Pipes connect "))
	must(t, s.AppendJobOutput(ctx, j.ID, "stdout to stdin.\n"))
	must(t, s.AppendJobOutput(ctx, j.ID, ""))
	wantErr(t, s.AppendJobOutput(ctx, j.ID+999, "x"), store.ErrNotFound)
	got, err = s.GetJob(ctx, u.ID, j.ID)
	must(t, err)
	if got.Output != "Pipes connect stdout to stdin.\n" {
		t.Fatalf("output = %q", got.Output)
	}

	if err := s.FinishJob(ctx, j.ID, store.JobRunning, ""); err == nil {
		t.Fatal("finish with running accepted")
	}
	wantErr(t, s.FinishJob(ctx, j.ID+999, store.JobDone, ""), store.ErrNotFound)
	must(t, s.FinishJob(ctx, j.ID, store.JobFailed, "claude exited 1"))
	got, err = s.GetJob(ctx, u.ID, j.ID)
	must(t, err)
	if got.Status != store.JobFailed || got.Error != "claude exited 1" || got.FinishedAt == nil || got.FinishedAt.Before(*got.StartedAt) {
		t.Fatalf("finished = %+v", got)
	}
	wantErr(t, s.FinishJob(ctx, j.ID, store.JobDone, ""), store.ErrConflict)

	// a queued job can be cancelled and is then never claimed
	j2 := &store.Job{UserID: u.ID, Kind: store.JobAsk, Prompt: "q"}
	must(t, s.CreateJob(ctx, j2))
	must(t, s.FinishJob(ctx, j2.ID, store.JobCancelled, ""))
	_, err = s.ClaimNextJob(ctx, u.ID)
	wantErr(t, err, store.ErrNotFound)

	must(t, s.CreateJob(ctx, &store.Job{UserID: o.ID, Kind: store.JobStuck}))
	list, err := s.ListJobs(ctx, u.ID, 0)
	must(t, err)
	if len(list) != 2 || list[0].ID != j2.ID || list[1].ID != j.ID {
		t.Fatalf("ListJobs = %+v", list)
	}
	list, err = s.ListJobs(ctx, u.ID, 1)
	must(t, err)
	if len(list) != 1 {
		t.Fatalf("limit: %d", len(list))
	}
	wantErr(t, s.CreateJob(ctx, &store.Job{UserID: u.ID + 999, Kind: "ask"}), store.ErrNotFound)
}

func testClaimOrdering(t *testing.T, s store.Store) {
	u := mkUser(t, s, "o@example.com")
	base := time.Now().Add(-time.Hour)
	late := &store.Job{UserID: u.ID, Kind: "ask", Prompt: "late", CreatedAt: base.Add(2 * time.Second)}
	early := &store.Job{UserID: u.ID, Kind: "ask", Prompt: "early", CreatedAt: base.Add(1 * time.Second)}
	tieA := &store.Job{UserID: u.ID, Kind: "ask", Prompt: "tieA", CreatedAt: base.Add(3 * time.Second)}
	tieB := &store.Job{UserID: u.ID, Kind: "ask", Prompt: "tieB", CreatedAt: base.Add(3 * time.Second)}
	for _, j := range []*store.Job{late, early, tieA, tieB} {
		must(t, s.CreateJob(ctx, j))
	}
	for _, want := range []string{"early", "late", "tieA", "tieB"} {
		c, err := s.ClaimNextJob(ctx, u.ID)
		must(t, err)
		if c.Prompt != want {
			t.Fatalf("claimed %q, want %q", c.Prompt, want)
		}
	}
	_, err := s.ClaimNextJob(ctx, u.ID)
	wantErr(t, err, store.ErrNotFound)
}

func testClaimConcurrent(t *testing.T, s store.Store) {
	u := mkUser(t, s, "cc@example.com")
	o := mkUser(t, s, "cc2@example.com")
	want := map[int64]bool{}
	for i := 0; i < 10; i++ {
		j := &store.Job{UserID: u.ID, Kind: "ask", Prompt: fmt.Sprint(i)}
		must(t, s.CreateJob(ctx, j))
		want[j.ID] = true
	}
	must(t, s.CreateJob(ctx, &store.Job{UserID: o.ID, Kind: "ask"}))

	var mu sync.Mutex
	var claimed []int64
	var wg sync.WaitGroup
	for g := 0; g < 20; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				j, err := s.ClaimNextJob(ctx, u.ID)
				if errors.Is(err, store.ErrNotFound) {
					return
				}
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				claimed = append(claimed, j.ID)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	sort.Slice(claimed, func(i, j int) bool { return claimed[i] < claimed[j] })
	if len(claimed) != 10 {
		t.Fatalf("claimed %d jobs (%v), want 10", len(claimed), claimed)
	}
	for i, id := range claimed {
		if !want[id] {
			t.Fatalf("claimed foreign job %d", id)
		}
		if i > 0 && claimed[i-1] == id {
			t.Fatalf("job %d claimed twice", id)
		}
	}
	// other user's job untouched
	oj, err := s.ListJobs(ctx, o.ID, 0)
	must(t, err)
	if len(oj) != 1 || oj[0].Status != store.JobQueued {
		t.Fatalf("other user's job = %+v", oj)
	}
}

func testRequeueStale(t *testing.T, s store.Store) {
	u := mkUser(t, s, "r@example.com")
	j1 := &store.Job{UserID: u.ID, Kind: "ask", Prompt: "1"}
	j2 := &store.Job{UserID: u.ID, Kind: "ask", Prompt: "2"}
	j3 := &store.Job{UserID: u.ID, Kind: "ask", Prompt: "3"}
	for _, j := range []*store.Job{j1, j2, j3} {
		must(t, s.CreateJob(ctx, j))
	}
	_, err := s.ClaimNextJob(ctx, u.ID) // j1 running
	must(t, err)
	_, err = s.ClaimNextJob(ctx, u.ID) // j2 running
	must(t, err)
	must(t, s.AppendJobOutput(ctx, j1.ID, "partial"))
	must(t, s.FinishJob(ctx, j2.ID, store.JobDone, ""))

	n, err := s.RequeueStale(ctx, time.Now().Add(-time.Hour))
	must(t, err)
	if n != 0 {
		t.Fatalf("requeued %d fresh jobs", n)
	}
	n, err = s.RequeueStale(ctx, time.Now().Add(time.Minute))
	must(t, err)
	if n != 1 {
		t.Fatalf("requeued %d, want 1", n)
	}
	got, err := s.GetJob(ctx, u.ID, j1.ID)
	must(t, err)
	if got.Status != store.JobQueued || got.StartedAt != nil || got.Output != "" {
		t.Fatalf("requeued job = %+v", got)
	}
	got, err = s.GetJob(ctx, u.ID, j2.ID)
	must(t, err)
	if got.Status != store.JobDone {
		t.Fatalf("done job touched: %+v", got)
	}
	// j1 is the oldest queued job again
	c, err := s.ClaimNextJob(ctx, u.ID)
	must(t, err)
	if c.ID != j1.ID {
		t.Fatalf("claimed %d, want %d", c.ID, j1.ID)
	}
}

func testChangelog(t *testing.T, s store.Store) {
	u := mkUser(t, s, "cl@example.com")
	base := time.Now().Add(-time.Hour)
	c1 := &store.ChangelogEntry{Kind: "system", Summary: "first", CreatedAt: base}
	c2 := &store.ChangelogEntry{UserID: &u.ID, Kind: "proposal", Summary: "second", Ref: "proposal/1", CreatedAt: base.Add(time.Minute)}
	c3 := &store.ChangelogEntry{Kind: "deploy", Summary: "third"}
	for _, c := range []*store.ChangelogEntry{c1, c2, c3} {
		must(t, s.AddChangelog(ctx, c))
		if c.ID == 0 || c.CreatedAt.IsZero() {
			t.Fatal("entry not filled")
		}
	}
	list, err := s.ListChangelog(ctx, 0)
	must(t, err)
	if len(list) != 3 || list[0].Summary != "third" || list[1].Summary != "second" || list[2].Summary != "first" {
		t.Fatalf("order: %+v", list)
	}
	if list[1].UserID == nil || *list[1].UserID != u.ID || list[1].Ref != "proposal/1" || list[1].Kind != "proposal" || list[0].UserID != nil {
		t.Fatalf("fields: %+v", list[1])
	}
	list, err = s.ListChangelog(ctx, 2)
	must(t, err)
	if len(list) != 2 {
		t.Fatalf("limit: %d", len(list))
	}
	bad := int64(999999)
	wantErr(t, s.AddChangelog(ctx, &store.ChangelogEntry{UserID: &bad, Kind: "system"}), store.ErrNotFound)
}

func testLimits(t *testing.T, s store.Store) {
	u := mkUser(t, s, "lim@example.com")
	for i := 0; i < 120; i++ {
		must(t, s.AddEvent(ctx, &store.LearnerEvent{UserID: u.ID, Kind: store.EventNote, Body: fmt.Sprint(i)}))
	}
	l, err := s.ListEvents(ctx, u.ID, "", 0)
	must(t, err)
	if len(l) != 100 {
		t.Fatalf("default limit gave %d, want 100", len(l))
	}
	l, err = s.ListEvents(ctx, u.ID, "", 110)
	must(t, err)
	if len(l) != 110 {
		t.Fatalf("limit 110 gave %d", len(l))
	}
}

func testPracticeAttempts(t *testing.T, s store.Store) {
	u, other := mkUser(t, s, "p@example.com"), mkUser(t, s, "q@example.com")
	_, err := s.LatestPracticeAttempt(ctx, u.ID, "lab")
	wantErr(t, err, store.ErrNotFound)

	start := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	mk := func(userID int64) *store.PracticeAttempt {
		return &store.PracticeAttempt{UserID: userID, LessonID: "l", LabID: "lab", StartedAt: start,
			Deadline: start.Add(time.Hour), State: []byte(`{"n":1}`)}
	}
	wantErr(t, s.CreatePracticeAttempt(ctx, mk(999999)), store.ErrNotFound)
	a := mk(u.ID)
	must(t, s.CreatePracticeAttempt(ctx, a))
	if a.ID == 0 || a.Version == 0 {
		t.Fatalf("create did not set ID/Version: %+v", a)
	}
	// one open attempt per learner and lab; other learners are separate
	wantErr(t, s.CreatePracticeAttempt(ctx, mk(u.ID)), store.ErrConflict)
	must(t, s.CreatePracticeAttempt(ctx, mk(other.ID)))

	got, err := s.LatestPracticeAttempt(ctx, u.ID, "lab")
	must(t, err)
	if got.ID != a.ID || got.UserID != u.ID || got.LessonID != "l" || got.SubmittedAt != nil ||
		!got.StartedAt.Equal(start) || !got.Deadline.Equal(start.Add(time.Hour)) {
		t.Fatalf("latest = %+v", got)
	}

	stale := *got
	got.State = []byte(`{"n":2}`)
	must(t, s.UpdatePracticeAttempt(ctx, got))
	stale.State = []byte(`{"n":3}`)
	wantErr(t, s.UpdatePracticeAttempt(ctx, &stale), store.ErrConflict)
	// another learner's id never matches the row
	foreign := *got
	foreign.UserID = other.ID
	wantErr(t, s.UpdatePracticeAttempt(ctx, &foreign), store.ErrConflict)

	end := start.Add(10 * time.Minute)
	got.SubmittedAt = &end
	must(t, s.UpdatePracticeAttempt(ctx, got))
	got, err = s.LatestPracticeAttempt(ctx, u.ID, "lab")
	must(t, err)
	var state struct{ N int }
	must(t, json.Unmarshal(got.State, &state))
	if state.N != 2 || got.SubmittedAt == nil || !got.SubmittedAt.Equal(end) {
		t.Fatalf("after submit: state %s, submitted %v", got.State, got.SubmittedAt)
	}
	// submitted: a new attempt may start and becomes the latest
	b := mk(u.ID)
	must(t, s.CreatePracticeAttempt(ctx, b))
	got, err = s.LatestPracticeAttempt(ctx, u.ID, "lab")
	must(t, err)
	if got.ID != b.ID || got.ID == a.ID {
		t.Fatalf("latest = %d, want %d", got.ID, b.ID)
	}
}

// testPracticeConcurrent: of many simultaneous starts, or updates from the
// same version, exactly one wins.
func testPracticeConcurrent(t *testing.T, s store.Store) {
	u := mkUser(t, s, "race@example.com")
	now := time.Now()
	oneWins := func(what string, fn func() error) {
		t.Helper()
		errs := make([]error, 8)
		var wg sync.WaitGroup
		for i := range errs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = fn()
			}()
		}
		wg.Wait()
		won := 0
		for _, err := range errs {
			switch {
			case err == nil:
				won++
			case !errors.Is(err, store.ErrConflict):
				t.Fatalf("%s: %v", what, err)
			}
		}
		if won != 1 {
			t.Fatalf("%s: %d winners, want 1", what, won)
		}
	}
	oneWins("create", func() error {
		return s.CreatePracticeAttempt(ctx, &store.PracticeAttempt{UserID: u.ID, LessonID: "l", LabID: "lab",
			StartedAt: now, Deadline: now.Add(time.Hour), State: []byte(`{}`)})
	})
	cur, err := s.LatestPracticeAttempt(ctx, u.ID, "lab")
	must(t, err)
	oneWins("update", func() error {
		c := *cur
		return s.UpdatePracticeAttempt(ctx, &c)
	})
}
