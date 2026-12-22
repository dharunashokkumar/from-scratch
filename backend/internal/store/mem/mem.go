// Package mem is an in-memory implementation of store.Store for unit tests.
//
// It mirrors the semantics of store/pg exactly (both run the storetest
// conformance suite): ErrNotFound/ErrConflict, user scoping, newest-first
// listings, atomic job claiming, skill max-level semantics. Goroutine-safe.
package mem

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// DefaultLimit is used when a List* call passes limit <= 0.
const DefaultLimit = 100

// MaxLimit caps every List* call.
const MaxLimit = 1000

// Store is the in-memory store.
type Store struct {
	mu sync.Mutex

	nextID int64

	users     map[int64]*store.User
	sessions  map[string]*store.Session
	tokens    map[int64]*store.APIToken
	devices   map[string]*store.DeviceCode
	oauth     oauthState // oauth.go
	progress  map[progressKey]*store.Progress
	skills    map[progressKey]*store.Skill
	quizzes   []*store.QuizAttempt
	labs      []*store.LabResult
	practice  []*store.PracticeAttempt // by ID, oldest first
	events    []*store.LearnerEvent
	proposals map[int64]*store.Proposal
	jobs      map[int64]*store.Job
	changelog []*store.ChangelogEntry
	game      gameData
	coach     coachData
}

type progressKey struct {
	userID int64
	id     string
}

var _ store.Store = (*Store)(nil)

// New returns an empty in-memory store.
func New() *Store {
	return &Store{
		users:     map[int64]*store.User{},
		sessions:  map[string]*store.Session{},
		tokens:    map[int64]*store.APIToken{},
		devices:   map[string]*store.DeviceCode{},
		progress:  map[progressKey]*store.Progress{},
		skills:    map[progressKey]*store.Skill{},
		proposals: map[int64]*store.Proposal{},
		jobs:      map[int64]*store.Job{},
		game:      newGameData(),
	}
}

// now matches Postgres timestamptz precision (microseconds).
func now() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }

func norm(t time.Time) time.Time {
	if t.IsZero() {
		return now()
	}
	return t.UTC().Truncate(time.Microsecond)
}

func limitOf(n int) int {
	if n <= 0 {
		return DefaultLimit
	}
	if n > MaxLimit {
		return MaxLimit
	}
	return n
}

func (s *Store) id() int64 { s.nextID++; return s.nextID }

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}

func cloneInt(p *int64) *int64 {
	if p == nil {
		return nil
	}
	c := *p
	return &c
}

// newer reports whether (a, aid) sorts before (b, bid) in newest-first order.
func newer(a time.Time, aid int64, b time.Time, bid int64) bool {
	if !a.Equal(b) {
		return a.After(b)
	}
	return aid > bid
}

// ---------- users ----------

func (s *Store) CreateUser(ctx context.Context, u *store.User) error {
	email := strings.ToLower(strings.TrimSpace(u.Email))
	if u.Role == "" {
		u.Role = store.RoleLearner
	}
	if u.Role != store.RoleOwner && u.Role != store.RoleLearner {
		return fmt.Errorf("store: invalid role %q", u.Role)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.users {
		if x.Email == email {
			return store.ErrConflict
		}
	}
	u.Email = email
	u.ID = s.id()
	u.CreatedAt = norm(u.CreatedAt)
	c := *u
	s.users[u.ID] = &c
	return nil
}

func (s *Store) UserByID(ctx context.Context, id int64) (*store.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	if !ok {
		return nil, store.ErrNotFound
	}
	c := *u
	return &c, nil
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*store.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.users {
		if u.Email == email {
			c := *u
			return &c, nil
		}
	}
	return nil, store.ErrNotFound
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.users), nil
}

// ---------- sessions ----------

func (s *Store) CreateSession(ctx context.Context, sess *store.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[sess.UserID]; !ok {
		return store.ErrNotFound
	}
	if _, ok := s.sessions[sess.TokenHash]; ok {
		return store.ErrConflict
	}
	sess.CreatedAt = norm(sess.CreatedAt)
	sess.ExpiresAt = sess.ExpiresAt.UTC().Truncate(time.Microsecond)
	c := *sess
	s.sessions[sess.TokenHash] = &c
	return nil
}

func (s *Store) SessionUser(ctx context.Context, tokenHash string, at time.Time) (*store.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[tokenHash]
	if !ok || !sess.ExpiresAt.After(at) {
		return nil, store.ErrNotFound
	}
	u, ok := s.users[sess.UserID]
	if !ok {
		return nil, store.ErrNotFound
	}
	c := *u
	return &c, nil
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, tokenHash)
	return nil
}

// ---------- API tokens ----------

func (s *Store) CreateAPIToken(ctx context.Context, t *store.APIToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[t.UserID]; !ok {
		return store.ErrNotFound
	}
	for _, x := range s.tokens {
		if x.TokenHash == t.TokenHash {
			return store.ErrConflict
		}
	}
	t.ID = s.id()
	t.CreatedAt = norm(t.CreatedAt)
	t.LastUsedAt = nil
	t.RevokedAt = nil
	c := *t
	s.tokens[t.ID] = &c
	return nil
}

func cloneToken(t *store.APIToken) *store.APIToken {
	c := *t
	c.LastUsedAt = cloneTime(t.LastUsedAt)
	c.RevokedAt = cloneTime(t.RevokedAt)
	return &c
}

func (s *Store) TokenUser(ctx context.Context, tokenHash string) (*store.User, *store.APIToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tokens {
		if t.TokenHash != tokenHash {
			continue
		}
		if t.RevokedAt != nil {
			return nil, nil, store.ErrNotFound
		}
		u, ok := s.users[t.UserID]
		if !ok {
			return nil, nil, store.ErrNotFound
		}
		n := now()
		t.LastUsedAt = &n
		uc := *u
		return &uc, cloneToken(t), nil
	}
	return nil, nil, store.ErrNotFound
}

func (s *Store) ListAPITokens(ctx context.Context, userID int64) ([]store.APIToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.APIToken{}
	for _, t := range s.tokens {
		if t.UserID == userID {
			out = append(out, *cloneToken(t))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return newer(out[i].CreatedAt, out[i].ID, out[j].CreatedAt, out[j].ID)
	})
	return out, nil
}

func (s *Store) RevokeAPIToken(ctx context.Context, userID, tokenID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tokens[tokenID]
	if !ok || t.UserID != userID {
		return store.ErrNotFound
	}
	if t.RevokedAt == nil {
		n := now()
		t.RevokedAt = &n
	}
	return nil
}

// ---------- device codes ----------

func cloneDevice(d *store.DeviceCode) *store.DeviceCode {
	c := *d
	c.UserID = cloneInt(d.UserID)
	return &c
}

func (s *Store) CreateDeviceCode(ctx context.Context, d *store.DeviceCode) error {
	d.UserCode = strings.ToUpper(strings.TrimSpace(d.UserCode))
	if d.Status == "" {
		d.Status = store.DevicePending
	}
	if !validDeviceStatus(d.Status) {
		return fmt.Errorf("store: invalid device status %q", d.Status)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if d.UserID != nil {
		if _, ok := s.users[*d.UserID]; !ok {
			return store.ErrNotFound
		}
	}
	if _, ok := s.devices[d.DeviceCodeHash]; ok {
		return store.ErrConflict
	}
	for _, x := range s.devices {
		if x.UserCode == d.UserCode {
			return store.ErrConflict
		}
	}
	d.CreatedAt = norm(d.CreatedAt)
	d.ExpiresAt = d.ExpiresAt.UTC().Truncate(time.Microsecond)
	s.devices[d.DeviceCodeHash] = cloneDevice(d)
	return nil
}

func (s *Store) DeviceByUserCode(ctx context.Context, userCode string) (*store.DeviceCode, error) {
	userCode = strings.ToUpper(strings.TrimSpace(userCode))
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range s.devices {
		if d.UserCode == userCode {
			return cloneDevice(d), nil
		}
	}
	return nil, store.ErrNotFound
}

func (s *Store) DeviceByHash(ctx context.Context, hash string) (*store.DeviceCode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.devices[hash]
	if !ok {
		return nil, store.ErrNotFound
	}
	return cloneDevice(d), nil
}

func validDeviceStatus(st store.DeviceStatus) bool {
	switch st {
	case store.DevicePending, store.DeviceApproved, store.DeviceDenied, store.DeviceConsumed:
		return true
	}
	return false
}

// DeviceTransitionOK reports whether a device code may move from -> to.
// pending -> approved | denied; approved -> consumed. Everything else is a conflict.
func DeviceTransitionOK(from, to store.DeviceStatus) bool {
	switch from {
	case store.DevicePending:
		return to == store.DeviceApproved || to == store.DeviceDenied
	case store.DeviceApproved:
		return to == store.DeviceConsumed
	}
	return false
}

func (s *Store) SetDeviceStatus(ctx context.Context, hash string, status store.DeviceStatus, userID *int64) error {
	if !validDeviceStatus(status) {
		return fmt.Errorf("store: invalid device status %q", status)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.devices[hash]
	if !ok {
		return store.ErrNotFound
	}
	if userID != nil {
		if _, ok := s.users[*userID]; !ok {
			return store.ErrNotFound
		}
	}
	if !DeviceTransitionOK(d.Status, status) {
		return store.ErrConflict
	}
	d.Status = status
	if userID != nil {
		d.UserID = cloneInt(userID)
	}
	return nil
}

// ---------- progress + skills ----------

func (s *Store) SetProgress(ctx context.Context, p *store.Progress) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[p.UserID]; !ok {
		return store.ErrNotFound
	}
	p.UpdatedAt = norm(p.UpdatedAt)
	c := *p
	s.progress[progressKey{p.UserID, p.LessonID}] = &c
	return nil
}

func (s *Store) ListProgress(ctx context.Context, userID int64) ([]store.Progress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.Progress{}
	for k, p := range s.progress {
		if k.userID == userID {
			out = append(out, *p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LessonID < out[j].LessonID })
	return out, nil
}

func cloneSkill(k *store.Skill) store.Skill {
	c := *k
	c.Evidence = append([]store.Evidence{}, k.Evidence...)
	return c
}

func (s *Store) RaiseSkill(ctx context.Context, userID int64, skillID string, level int, ev store.Evidence) error {
	if level < store.SkillUnseen || level > store.SkillInterviewReady {
		return fmt.Errorf("store: skill level %d out of range 0..4", level)
	}
	ev.At = norm(ev.At)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[userID]; !ok {
		return store.ErrNotFound
	}
	key := progressKey{userID, skillID}
	k, ok := s.skills[key]
	if !ok {
		k = &store.Skill{UserID: userID, SkillID: skillID, Level: level, Evidence: []store.Evidence{}}
		s.skills[key] = k
	}
	if level > k.Level {
		k.Level = level
	}
	k.Evidence = append(k.Evidence, ev)
	k.UpdatedAt = now()
	return nil
}

func (s *Store) ListSkills(ctx context.Context, userID int64) ([]store.Skill, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.Skill{}
	for k, sk := range s.skills {
		if k.userID == userID {
			out = append(out, cloneSkill(sk))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SkillID < out[j].SkillID })
	return out, nil
}

// ---------- quiz attempts + lab results ----------

func (s *Store) AddQuizAttempt(ctx context.Context, a *store.QuizAttempt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[a.UserID]; !ok {
		return store.ErrNotFound
	}
	a.ID = s.id()
	a.CreatedAt = norm(a.CreatedAt)
	if a.Answers == nil {
		a.Answers = []string{}
	}
	c := *a
	c.Answers = append([]string{}, a.Answers...)
	s.quizzes = append(s.quizzes, &c)
	return nil
}

func (s *Store) ListQuizAttempts(ctx context.Context, userID int64, lessonID string, limit int) ([]store.QuizAttempt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.QuizAttempt{}
	for _, a := range s.quizzes {
		if a.UserID == userID && (lessonID == "" || a.LessonID == lessonID) {
			c := *a
			c.Answers = append([]string{}, a.Answers...)
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return newer(out[i].CreatedAt, out[i].ID, out[j].CreatedAt, out[j].ID)
	})
	if l := limitOf(limit); len(out) > l {
		out = out[:l]
	}
	return out, nil
}

func (s *Store) AddLabResult(ctx context.Context, r *store.LabResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[r.UserID]; !ok {
		return store.ErrNotFound
	}
	r.ID = s.id()
	r.CreatedAt = norm(r.CreatedAt)
	c := *r
	s.labs = append(s.labs, &c)
	return nil
}

func (s *Store) ListLabResults(ctx context.Context, userID int64, lessonID string, limit int) ([]store.LabResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.LabResult{}
	for _, r := range s.labs {
		if r.UserID == userID && (lessonID == "" || r.LessonID == lessonID) {
			out = append(out, *r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return newer(out[i].CreatedAt, out[i].ID, out[j].CreatedAt, out[j].ID)
	})
	if l := limitOf(limit); len(out) > l {
		out = out[:l]
	}
	return out, nil
}

// ---------- practice attempts ----------

func clonePractice(a *store.PracticeAttempt) *store.PracticeAttempt {
	c := *a
	c.SubmittedAt = cloneTime(a.SubmittedAt)
	c.State = append([]byte(nil), a.State...)
	return &c
}

func normPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := norm(*t)
	return &v
}

func (s *Store) CreatePracticeAttempt(ctx context.Context, a *store.PracticeAttempt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[a.UserID]; !ok {
		return store.ErrNotFound
	}
	for _, p := range s.practice {
		if a.SubmittedAt == nil && p.SubmittedAt == nil && p.UserID == a.UserID && p.LabID == a.LabID {
			return store.ErrConflict
		}
	}
	a.ID, a.Version = s.id(), 1
	a.StartedAt, a.Deadline, a.SubmittedAt = norm(a.StartedAt), norm(a.Deadline), normPtr(a.SubmittedAt)
	s.practice = append(s.practice, clonePractice(a))
	return nil
}

func (s *Store) LatestPracticeAttempt(ctx context.Context, userID int64, labID string) (*store.PracticeAttempt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.practice) - 1; i >= 0; i-- {
		if p := s.practice[i]; p.UserID == userID && p.LabID == labID {
			return clonePractice(p), nil
		}
	}
	return nil, store.ErrNotFound
}

func (s *Store) UpdatePracticeAttempt(ctx context.Context, a *store.PracticeAttempt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.practice {
		if p.ID == a.ID && p.UserID == a.UserID && p.Version == a.Version {
			p.Version++
			p.SubmittedAt = normPtr(a.SubmittedAt)
			p.State = append([]byte(nil), a.State...)
			a.Version, a.SubmittedAt = p.Version, cloneTime(p.SubmittedAt)
			return nil
		}
	}
	return store.ErrConflict
}

// ---------- learner events ----------

func cloneEvent(e *store.LearnerEvent) store.LearnerEvent {
	c := *e
	if e.Score != nil {
		v := *e.Score
		c.Score = &v
	}
	return c
}

func (s *Store) AddEvent(ctx context.Context, e *store.LearnerEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[e.UserID]; !ok {
		return store.ErrNotFound
	}
	e.ID = s.id()
	e.CreatedAt = norm(e.CreatedAt)
	c := cloneEvent(e)
	s.events = append(s.events, &c)
	return nil
}

func (s *Store) ListEvents(ctx context.Context, userID int64, query string, limit int) ([]store.LearnerEvent, error) {
	q := strings.ToLower(query)
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.LearnerEvent{}
	for _, e := range s.events {
		if e.UserID != userID {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(e.Body), q) && !strings.Contains(strings.ToLower(e.LessonID), q) {
			continue
		}
		out = append(out, cloneEvent(e))
	}
	sort.Slice(out, func(i, j int) bool {
		return newer(out[i].CreatedAt, out[i].ID, out[j].CreatedAt, out[j].ID)
	})
	if l := limitOf(limit); len(out) > l {
		out = out[:l]
	}
	return out, nil
}

// ---------- proposals ----------

func cloneProposal(p *store.Proposal) *store.Proposal {
	c := *p
	c.ReviewerID = cloneInt(p.ReviewerID)
	c.DecidedAt = cloneTime(p.DecidedAt)
	return &c
}

func (s *Store) AddProposal(ctx context.Context, p *store.Proposal) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[p.UserID]; !ok {
		return store.ErrNotFound
	}
	p.ID = s.id()
	p.CreatedAt = norm(p.CreatedAt)
	p.Status = store.ProposalOpen
	p.ReviewerID = nil
	p.ReviewNote = ""
	p.DecidedAt = nil
	s.proposals[p.ID] = cloneProposal(p)
	return nil
}

func (s *Store) ListProposals(ctx context.Context, status store.ProposalStatus, limit int) ([]store.Proposal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.Proposal{}
	for _, p := range s.proposals {
		if status == "" || p.Status == status {
			out = append(out, *cloneProposal(p))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return newer(out[i].CreatedAt, out[i].ID, out[j].CreatedAt, out[j].ID)
	})
	if l := limitOf(limit); len(out) > l {
		out = out[:l]
	}
	return out, nil
}

func (s *Store) GetProposal(ctx context.Context, id int64) (*store.Proposal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.proposals[id]
	if !ok {
		return nil, store.ErrNotFound
	}
	return cloneProposal(p), nil
}

func (s *Store) DecideProposal(ctx context.Context, id, reviewerID int64, status store.ProposalStatus, note string) error {
	if status != store.ProposalApproved && status != store.ProposalRejected {
		return fmt.Errorf("store: invalid decision %q", status)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.proposals[id]
	if !ok {
		return store.ErrNotFound
	}
	if _, ok := s.users[reviewerID]; !ok {
		return store.ErrNotFound
	}
	if p.Status != store.ProposalOpen {
		return store.ErrConflict
	}
	n := now()
	p.Status = status
	p.ReviewerID = &reviewerID
	p.ReviewNote = note
	p.DecidedAt = &n
	return nil
}

// ---------- jobs ----------

func cloneJob(j *store.Job) *store.Job {
	c := *j
	c.StartedAt = cloneTime(j.StartedAt)
	c.FinishedAt = cloneTime(j.FinishedAt)
	return &c
}

func (s *Store) CreateJob(ctx context.Context, j *store.Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[j.UserID]; !ok {
		return store.ErrNotFound
	}
	j.ID = s.id()
	j.CreatedAt = norm(j.CreatedAt)
	j.Status = store.JobQueued
	j.Output = ""
	j.Error = ""
	j.StartedAt = nil
	j.FinishedAt = nil
	s.jobs[j.ID] = cloneJob(j)
	return nil
}

func (s *Store) GetJob(ctx context.Context, userID, id int64) (*store.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	if !ok || j.UserID != userID {
		return nil, store.ErrNotFound
	}
	return cloneJob(j), nil
}

func (s *Store) ListJobs(ctx context.Context, userID int64, limit int) ([]store.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.Job{}
	for _, j := range s.jobs {
		if j.UserID == userID {
			out = append(out, *cloneJob(j))
		}
	}
	sort.Slice(out, func(i, k int) bool {
		return newer(out[i].CreatedAt, out[i].ID, out[k].CreatedAt, out[k].ID)
	})
	if l := limitOf(limit); len(out) > l {
		out = out[:l]
	}
	return out, nil
}

func (s *Store) ClaimNextJob(ctx context.Context, userID int64) (*store.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var best *store.Job
	for _, j := range s.jobs {
		if j.UserID != userID || j.Status != store.JobQueued {
			continue
		}
		if best == nil || j.CreatedAt.Before(best.CreatedAt) || (j.CreatedAt.Equal(best.CreatedAt) && j.ID < best.ID) {
			best = j
		}
	}
	if best == nil {
		return nil, store.ErrNotFound
	}
	n := now()
	best.Status = store.JobRunning
	best.StartedAt = &n
	return cloneJob(best), nil
}

func (s *Store) AppendJobOutput(ctx context.Context, id int64, chunk string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	if !ok {
		return store.ErrNotFound
	}
	j.Output += chunk
	return nil
}

func finalJobStatus(st store.JobStatus) bool {
	return st == store.JobDone || st == store.JobFailed || st == store.JobCancelled
}

func (s *Store) FinishJob(ctx context.Context, id int64, status store.JobStatus, errMsg string) error {
	if !finalJobStatus(status) {
		return fmt.Errorf("store: invalid final job status %q", status)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	if !ok {
		return store.ErrNotFound
	}
	if finalJobStatus(j.Status) {
		return store.ErrConflict
	}
	n := now()
	j.Status = status
	j.Error = errMsg
	j.FinishedAt = &n
	return nil
}

func (s *Store) RequeueStale(ctx context.Context, cutoff time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, j := range s.jobs {
		if j.Status == store.JobRunning && j.StartedAt != nil && j.StartedAt.Before(cutoff) {
			j.Status = store.JobQueued
			j.StartedAt = nil
			j.Output = ""
			n++
		}
	}
	return n, nil
}

// ---------- changelog ----------

func (s *Store) AddChangelog(ctx context.Context, c *store.ChangelogEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.UserID != nil {
		if _, ok := s.users[*c.UserID]; !ok {
			return store.ErrNotFound
		}
	}
	c.ID = s.id()
	c.CreatedAt = norm(c.CreatedAt)
	cc := *c
	cc.UserID = cloneInt(c.UserID)
	s.changelog = append(s.changelog, &cc)
	return nil
}

func (s *Store) ListChangelog(ctx context.Context, limit int) ([]store.ChangelogEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []store.ChangelogEntry{}
	for _, c := range s.changelog {
		cc := *c
		cc.UserID = cloneInt(c.UserID)
		out = append(out, cc)
	}
	sort.Slice(out, func(i, j int) bool {
		return newer(out[i].CreatedAt, out[i].ID, out[j].CreatedAt, out[j].ID)
	})
	if l := limitOf(limit); len(out) > l {
		out = out[:l]
	}
	return out, nil
}

func (s *Store) Ping(ctx context.Context) error { return nil }

func (s *Store) Close() {}
