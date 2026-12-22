// Package game holds XP, streaks, goals, badges, spaced review and friendly
// messages (docs/requests/platform-v2.md, sections 5 and 6).
//
//	game.go    the service: parts, XP, reviews, messages
//	streak.go  days, streak and week strip (pure functions)
//	path.go    the learner's path, the next part, weak lessons
//	badges.go  badges, all counted from stored events
//	nudge.go   which system message fits today
//	texts.go   the message texts
package game

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// Points per kind.
const (
	XPPart      = 10
	XPQuiz      = 20
	XPLab       = 30
	XPInterview = 10
	XPReview    = 10
)

// Defaults for a learner who never chose anything.
const (
	DefaultPath    = "placement"
	DefaultDailyXP = 20
)

// Limits for notes from the AI tutor.
const (
	MaxMessageRunes = 280
	MessagesPerDay  = 5
	messagesShown   = 5
)

// Goals are the daily XP goals a learner can pick.
var Goals = []int{10, 20, 30, 50}

// reviewDays: an exercise comes back after this many days; the index is the
// stage. A right answer at the last stage takes it off the list.
var reviewDays = []int{1, 3, 7, 16}

// InvalidError is a bad argument; its message is meant for the caller as is.
type InvalidError struct{ Msg string }

func (e *InvalidError) Error() string { return e.Msg }

func invalidf(format string, a ...any) error { return &InvalidError{Msg: fmt.Sprintf(format, a...)} }

// Errors a page or tool can tell apart.
var (
	ErrUnknownPart     = errors.New("this lesson has no such part")
	ErrUnknownExercise = errors.New("no such exercise")
	ErrMessageLimit    = &InvalidError{Msg: fmt.Sprintf("the learner already got %d notes today; try again tomorrow", MessagesPerDay)}
)

type Service struct {
	Store store.Store
	Learn *learn.Service
	Lib   func() *content.Library
	// Personal returns the library as one learner sees it: lib plus their own
	// lessons and plan. nil = everybody sees lib. Set it before serving.
	Personal func(ctx context.Context, userID int64, lib *content.Library) (*content.Library, error)
	Now      func() time.Time

	// Replaced in tests; nil means the content package.
	findExercise  func(lib *content.Library, id string) (*content.Exercise, *content.Lesson)
	checkExercise func(e *content.Exercise, raw string) (ok bool, want string)
}

// Prefs is what the learner chose in the welcome steps or settings.
type Prefs struct {
	PathID     string // placement | backend | devops
	Experience string // new | some | revising
	DailyXP    int
	Timezone   string // IANA name, default Asia/Kolkata
	RemindAt   string // "19:30" or "" = no calendar reminder
	Onboarded  bool   // finished (or skipped) the welcome steps
}

// Day is one day of the week strip.
type Day struct {
	Date  time.Time
	XP    int
	State string // done | rest (forgiven) | missed | today | future | before (the learner had not started yet)
}

type Badge struct {
	ID, Title, How string // How: "Finish 10 units"
	Earned         bool
	At             *time.Time
	Have, Need     int
}

type Message struct {
	ID       int64  // 0 = made on the fly (nudge.go), not stored
	From     string // tutor | system
	Text     string // plain text, untrusted when From is tutor
	LessonID string
	At       time.Time
}

// Message senders.
const (
	FromTutor  = "tutor"
	FromSystem = "system"
)

// Next is the one thing to do now.
type Next struct {
	Lesson *content.Lesson
	Part   *content.Part
	Track  *content.Track
}

// Summary is everything the header and home page need.
type Summary struct {
	Prefs      Prefs
	XPToday    int
	XPTotal    int
	GoalMet    bool
	Streak     int
	Best       int
	Week       []Day // Monday to Sunday of this week
	DueReviews int
	Next       *Next                      // nil when the path is finished
	Messages   []Message                  // the tutor's notes, newest first, then one from the system
	PartsDone  map[string]map[string]bool // lesson id -> part id -> done
	Crowned    map[string]bool            // lesson id -> lab passed
	UnitsDone  map[string]bool
}

// Reward is what one finished part earned.
type Reward struct {
	XP          int // 0 when it was already earned
	XPToday     int
	GoalJustMet bool
	Streak      int
	StreakUp    bool // first XP today
	UnitDone    bool // this part finished the unit
	NewBadges   []Badge
	Next        *Next
}

func New(st store.Store, l *learn.Service, lib func() *content.Library) *Service {
	return &Service{Store: st, Learn: l, Lib: lib, Now: time.Now}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) lib() *content.Library {
	if s.Lib != nil {
		if l := s.Lib(); l != nil {
			return l
		}
	}
	return &content.Library{}
}

// LibFor is the library as this learner sees it.
func (s *Service) LibFor(ctx context.Context, userID int64) (*content.Library, error) {
	if s.Personal == nil {
		return s.lib(), nil
	}
	lib, err := s.Personal(ctx, userID, s.lib())
	if err != nil {
		return nil, fmt.Errorf("load personal lessons: %w", err)
	}
	return lib, nil
}

func (s *Service) learn() *learn.Service {
	if s.Learn != nil {
		return s.Learn
	}
	return &learn.Service{Store: s.Store, Now: s.Now}
}

func (s *Service) finder() func(*content.Library, string) (*content.Exercise, *content.Lesson) {
	if s.findExercise != nil {
		return s.findExercise
	}
	return (*content.Library).Exercise
}

func (s *Service) exercise(ctx context.Context, userID int64, id string) (*content.Exercise, error) {
	find := s.finder()
	lib, err := s.LibFor(ctx, userID)
	if err != nil {
		return nil, err
	}
	e, _ := find(lib, id)
	return e, nil
}

// ---------- preferences ----------

func (s *Service) Prefs(ctx context.Context, userID int64) (Prefs, error) {
	p, err := s.Store.GetPrefs(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return Prefs{PathID: DefaultPath, DailyXP: DefaultDailyXP, Timezone: DefaultTimezone}, nil
	}
	if err != nil {
		return Prefs{}, fmt.Errorf("load preferences: %w", err)
	}
	return Prefs{PathID: p.PathID, Experience: p.Experience, DailyXP: p.DailyXP, Timezone: p.Timezone, RemindAt: p.RemindAt, Onboarded: p.Onboarded}, nil
}

var reClock = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// SavePrefs checks and stores the learner's choices. Empty path, goal and
// timezone take the defaults, an unknown timezone too (it comes from the
// browser, not from the learner). Other bad values are an *InvalidError.
func (s *Service) SavePrefs(ctx context.Context, userID int64, p Prefs) error {
	if p.PathID == "" {
		p.PathID = DefaultPath
	}
	if p.DailyXP == 0 {
		p.DailyXP = DefaultDailyXP
	}
	if paths := s.lib().Paths; len(paths) > 0 && s.lib().Path(p.PathID) == nil {
		ids := make([]string, 0, len(paths))
		for _, x := range paths {
			ids = append(ids, x.ID)
		}
		return invalidf("path must be one of %s", strings.Join(ids, ", "))
	}
	if !slices.Contains(Goals, p.DailyXP) {
		return invalidf("the daily goal must be 10, 20, 30 or 50 XP")
	}
	if !slices.Contains([]string{"", "new", "some", "revising"}, p.Experience) {
		return invalidf("experience must be new, some or revising")
	}
	if p.RemindAt != "" && !reClock.MatchString(p.RemindAt) {
		return invalidf("the reminder time must look like 19:30")
	}
	if _, ok := zone(p.Timezone); !ok {
		p.Timezone = DefaultTimezone
	}
	err := s.Store.SavePrefs(ctx, &store.Prefs{UserID: userID, PathID: p.PathID, Experience: p.Experience, DailyXP: p.DailyXP,
		Timezone: p.Timezone, RemindAt: p.RemindAt, Onboarded: p.Onboarded, UpdatedAt: s.now()})
	if err != nil {
		return fmt.Errorf("save preferences: %w", err)
	}
	return nil
}

// ---------- the learner's state ----------

// state is one read of a learner's game data.
type state struct {
	now   time.Time
	prefs Prefs
	loc   *time.Location
	today civil
	days  []store.XPDay
	run   run
	parts []store.PartDone
	done  map[string]map[string]bool // finished parts by lesson, without store.UnitPart
	units map[string]bool
	path  []unit
	lib   *content.Library
}

func (s *Service) load(ctx context.Context, userID int64) (*state, error) {
	p, err := s.Prefs(ctx, userID)
	if err != nil {
		return nil, err
	}
	lib, err := s.LibFor(ctx, userID)
	if err != nil {
		return nil, err
	}
	st := &state{now: s.now(), prefs: p, lib: lib, done: map[string]map[string]bool{}, units: map[string]bool{}}
	st.loc, _ = zone(p.Timezone)
	st.today = civilOf(st.now.In(st.loc))
	if st.days, err = s.Store.ListXPDays(ctx, userID); err != nil {
		return nil, fmt.Errorf("load XP: %w", err)
	}
	st.run = runOf(st.days, st.today)
	if st.parts, err = s.Store.ListParts(ctx, userID); err != nil {
		return nil, fmt.Errorf("load finished parts: %w", err)
	}
	for _, d := range st.parts {
		if d.PartID == store.UnitPart {
			st.units[d.LessonID] = true
			continue
		}
		if st.done[d.LessonID] == nil {
			st.done[d.LessonID] = map[string]bool{}
		}
		st.done[d.LessonID][d.PartID] = true
	}
	for id, parts := range st.done {
		if l := st.lib.Lessons[id]; l != nil && requiredDone(l, parts) {
			st.units[id] = true
		}
	}
	st.path = pathUnits(st.lib, p.PathID)
	return st, nil
}

func (st *state) xpTotal() int {
	n := 0
	for _, d := range st.days {
		n += d.XP
	}
	return n
}

func (s *Service) Summary(ctx context.Context, userID int64) (*Summary, error) {
	st, err := s.load(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := &Summary{
		Prefs: st.prefs, XPToday: st.run.xp[st.today], XPTotal: st.xpTotal(),
		Streak: st.run.Streak, Best: st.run.Best, Week: st.run.week(st.today, st.loc),
		Next: st.next(), PartsDone: map[string]map[string]bool{}, Crowned: map[string]bool{}, UnitsDone: st.units,
	}
	out.GoalMet = out.XPToday >= st.prefs.DailyXP
	for id, parts := range st.done {
		out.PartsDone[id] = parts
		if parts[content.PartDo] {
			out.Crowned[id] = true
		}
	}
	// A finished unit shows every required part as done, also one finished
	// before lessons had parts.
	for id := range st.units {
		l := st.lib.Lessons[id]
		if l == nil {
			continue
		}
		for i := range l.Parts {
			if l.Parts[i].Optional {
				continue
			}
			if out.PartsDone[id] == nil {
				out.PartsDone[id] = map[string]bool{}
			}
			out.PartsDone[id][l.Parts[i].ID] = true
		}
	}
	due, err := s.dueIn(ctx, st.lib, userID, 0)
	if err != nil {
		return nil, err
	}
	out.DueReviews = len(due)

	ms, err := s.Store.ListMessages(ctx, userID, messagesShown)
	if err != nil {
		return nil, fmt.Errorf("load messages: %w", err)
	}
	for _, m := range ms {
		out.Messages = append(out.Messages, Message{ID: m.ID, From: FromTutor, Text: m.Body, LessonID: m.LessonID, At: m.CreatedAt})
	}
	n, ok, err := s.nudgeFor(ctx, userID, st, out.DueReviews)
	if err != nil {
		return nil, err
	}
	if ok {
		out.Messages = append(out.Messages, n)
	}
	return out, nil
}

func (s *Service) Badges(ctx context.Context, userID int64) ([]Badge, error) {
	st, err := s.load(ctx, userID)
	if err != nil {
		return nil, err
	}
	return st.badges(), nil
}

// ---------- exercises and review ----------

// startOf is the start of the learner's day, days after today.
func (s *Service) startOf(ctx context.Context, userID int64, days int) (time.Time, error) {
	p, err := s.Prefs(ctx, userID)
	if err != nil {
		return time.Time{}, err
	}
	loc, _ := zone(p.Timezone)
	return (civilOf(s.now().In(loc)) + civil(days)).in(loc), nil
}

// toReview puts an exercise on the review list for tomorrow.
func (s *Service) toReview(ctx context.Context, userID int64, exerciseID string) error {
	due, err := s.startOf(ctx, userID, reviewDays[0])
	if err != nil {
		return err
	}
	if err := s.Store.PutReview(ctx, &store.ReviewItem{UserID: userID, ExerciseID: exerciseID, DueAt: due, UpdatedAt: s.now()}); err != nil {
		return fmt.Errorf("add to review list: %w", err)
	}
	return nil
}

// AnswerExercise checks one answer. A wrong one goes to the review list; when
// the exercise is already there and due, a right one moves it on. A right
// answer before the due day changes nothing: trying again in the same sitting
// is not a review.
func (s *Service) AnswerExercise(ctx context.Context, userID int64, exerciseID, raw string) (ok bool, want, explain string, err error) {
	e, err := s.exercise(ctx, userID, exerciseID)
	if err != nil {
		return false, "", "", err
	}
	if e == nil {
		return false, "", "", ErrUnknownExercise
	}
	check := s.checkExercise
	if check == nil {
		check = content.CheckExercise
	}
	ok, want = check(e, raw)
	if !ok {
		return false, want, e.Explain, s.toReview(ctx, userID, exerciseID)
	}
	r, err := s.Store.GetReview(ctx, userID, exerciseID)
	if errors.Is(err, store.ErrNotFound) {
		return true, want, e.Explain, nil
	}
	if err != nil {
		return true, want, e.Explain, fmt.Errorf("load review: %w", err)
	}
	now := s.now()
	if r.DueAt.After(now) {
		return true, want, e.Explain, nil
	}
	if next := r.Stage + 1; next < len(reviewDays) {
		due, err := s.startOf(ctx, userID, reviewDays[next])
		if err != nil {
			return true, want, e.Explain, err
		}
		_, err = s.Store.MoveReview(ctx, userID, exerciseID, r.Stage, next, now, due)
		return true, want, e.Explain, err
	}
	_, err = s.Store.DropReview(ctx, userID, exerciseID, r.Stage, now)
	return true, want, e.Explain, err
}

// DueReviews returns up to limit exercise ids due now, oldest first; limit 0
// returns all of them. Exercises that left the library are skipped.
func (s *Service) DueReviews(ctx context.Context, userID int64, limit int) ([]string, error) {
	lib, err := s.LibFor(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.dueIn(ctx, lib, userID, limit)
}

// dueIn is DueReviews with the learner's library already loaded.
func (s *Service) dueIn(ctx context.Context, lib *content.Library, userID int64, limit int) ([]string, error) {
	find := s.finder()
	rs, err := s.Store.ListDueReviews(ctx, userID, s.now(), 1000)
	if err != nil {
		return nil, fmt.Errorf("load due reviews: %w", err)
	}
	var out []string
	for _, r := range rs {
		if limit > 0 && len(out) == limit {
			break
		}
		if e, _ := find(lib, r.ExerciseID); e != nil {
			out = append(out, r.ExerciseID)
		}
	}
	return out, nil
}

// FinishReview pays a finished review session, once a day.
func (s *Service) FinishReview(ctx context.Context, userID int64) (Reward, error) {
	before, err := s.load(ctx, userID)
	if err != nil {
		return Reward{}, err
	}
	return s.pay(ctx, userID, before, store.XPKindReview, before.today.utc().Format(time.DateOnly), XPReview, nil)
}

// ---------- parts ----------

// pay writes one XP event, runs mark (progress that belongs to it, may be nil)
// and describes the result. Every step can be repeated safely, so a call that
// failed half way is fixed by calling again.
func (s *Service) pay(ctx context.Context, userID int64, before *state, kind, ref string, xp int, mark func() (unitDone bool, err error)) (Reward, error) {
	paid, dayXP, err := s.Store.AddXP(ctx, &store.XPEvent{UserID: userID, Kind: kind, Ref: ref, XP: xp, Day: before.today.utc(), CreatedAt: before.now})
	if err != nil {
		return Reward{}, fmt.Errorf("add XP: %w", err)
	}
	r := Reward{XPToday: dayXP}
	if mark != nil {
		if r.UnitDone, err = mark(); err != nil {
			return Reward{}, err
		}
	}
	if paid {
		r.XP = xp
		r.StreakUp = dayXP == xp
		r.GoalJustMet = dayXP >= before.prefs.DailyXP && dayXP-xp < before.prefs.DailyXP
	}
	after, err := s.load(ctx, userID)
	if err != nil {
		return Reward{}, err
	}
	r.Streak, r.Next = after.run.Streak, after.next()
	had := map[string]bool{}
	for _, b := range before.badges() {
		had[b.ID] = b.Earned
	}
	for _, b := range after.badges() {
		if b.Earned && !had[b.ID] {
			r.NewBadges = append(r.NewBadges, b)
		}
	}
	return r, nil
}

// credit pays and marks one part that is known to be finished. l may be nil
// for a lab whose lesson left the library.
func (s *Service) credit(ctx context.Context, userID int64, lessonID string, l *content.Lesson, partID string) (Reward, error) {
	before, err := s.load(ctx, userID)
	if err != nil {
		return Reward{}, err
	}
	kind, ref, xp := store.XPKindPart, lessonID+"/"+partID, XPPart
	switch partID {
	case content.PartQuiz:
		kind, ref, xp = store.XPKindQuiz, lessonID, XPQuiz
	case content.PartDo:
		kind, ref, xp = store.XPKindLab, lessonID, XPLab
	case content.PartInterview:
		kind, ref, xp = store.XPKindInterview, lessonID, XPInterview
	}
	return s.pay(ctx, userID, before, kind, ref, xp, func() (bool, error) {
		return s.markPart(ctx, userID, lessonID, l, partID)
	})
}

// markPart stores the part and, when it was the last required one, the unit.
func (s *Service) markPart(ctx context.Context, userID int64, lessonID string, l *content.Lesson, partID string) (unitDone bool, err error) {
	now := s.now()
	if _, err := s.Store.MarkPart(ctx, &store.PartDone{UserID: userID, LessonID: lessonID, PartID: partID, DoneAt: now}); err != nil {
		return false, fmt.Errorf("mark part: %w", err)
	}
	if l == nil {
		return false, nil
	}
	ps, err := s.Store.ListParts(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("load finished parts: %w", err)
	}
	have := map[string]bool{}
	for _, p := range ps {
		if p.LessonID == lessonID {
			have[p.PartID] = true
		}
	}
	if have[store.UnitPart] || !requiredDone(l, have) {
		return false, nil
	}
	if err := s.Store.SetProgress(ctx, &store.Progress{UserID: userID, LessonID: lessonID, Status: store.ProgressCompleted, UpdatedAt: now}); err != nil {
		return false, fmt.Errorf("complete lesson: %w", err)
	}
	// Last: only one of two racing calls gets true, and a call that failed
	// before this line is repeated in full.
	unitDone, err = s.Store.MarkPart(ctx, &store.PartDone{UserID: userID, LessonID: lessonID, PartID: store.UnitPart, DoneAt: now})
	if err != nil {
		return false, fmt.Errorf("mark unit: %w", err)
	}
	return unitDone, nil
}

// FinishPart marks a part done and pays XP once. For the quiz part, answers
// holds one raw answer per quiz.yaml question and learn.SubmitQuiz scores it;
// below 70 nothing is marked and passed is false. The lab part ("do") is only
// marked by LabPassed; finishing it here before that gives passed false.
func (s *Service) FinishPart(ctx context.Context, userID int64, l *content.Lesson, partID string, answers []string) (r Reward, passed bool, err error) {
	if l == nil {
		return Reward{}, false, ErrUnknownPart
	}
	p := l.Part(partID)
	if p == nil {
		return Reward{}, false, ErrUnknownPart
	}
	if err := s.learn().Viewed(ctx, userID, l); err != nil {
		return Reward{}, false, fmt.Errorf("mark lesson started: %w", err)
	}
	passed = true
	switch p.Kind {
	case content.PartQuiz:
		res, err := s.learn().SubmitQuiz(ctx, userID, l, answers)
		if err != nil {
			return Reward{}, false, fmt.Errorf("score quiz: %w", err)
		}
		if err := s.reviewWrong(ctx, userID, p, res); err != nil {
			return Reward{}, false, err
		}
		passed = int(res.Score*100+0.5) >= learn.PassExplain
	case content.PartDo:
		st, err := s.load(ctx, userID)
		if err != nil {
			return Reward{}, false, err
		}
		passed = st.done[l.ID][content.PartDo]
	}
	if passed {
		r, err = s.credit(ctx, userID, l.ID, l, partID)
		return r, err == nil, err
	}
	st, err := s.load(ctx, userID)
	if err != nil {
		return Reward{}, false, err
	}
	return Reward{XPToday: st.run.xp[st.today], Streak: st.run.Streak, Next: st.next()}, false, nil
}

// reviewWrong puts the wrong quiz answers on the review list. The quiz part
// has one card per question, in quiz.yaml order.
func (s *Service) reviewWrong(ctx context.Context, userID int64, p *content.Part, res content.QuizResult) error {
	var ids []string
	for _, c := range p.Cards {
		if c.Kind == content.CardQuiz && c.Exercise != nil {
			ids = append(ids, c.Exercise.ID)
		}
	}
	if len(ids) != len(res.PerQ) {
		return nil
	}
	for i, q := range res.PerQ {
		if !q.Correct && ids[i] != "" {
			if err := s.toReview(ctx, userID, ids[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

// LabPassed pays the lab XP; call it after every passed lab result (web, CLI, MCP).
func (s *Service) LabPassed(ctx context.Context, userID int64, lessonID string) error {
	lib, err := s.LibFor(ctx, userID)
	if err != nil {
		return err
	}
	_, err = s.credit(ctx, userID, lessonID, lib.Lessons[lessonID], content.PartDo)
	return err
}

// Credit marks a part done on the word of a checked result from elsewhere: a
// quiz, lab or teach-back the learner passed with their AI tutor. It does not
// score anything and does not touch skills; learn.Record already did.
func (s *Service) Credit(ctx context.Context, userID int64, l *content.Lesson, partID string) (Reward, error) {
	if l == nil {
		return Reward{}, ErrUnknownPart
	}
	return s.credit(ctx, userID, l.ID, l, partID)
}

// ---------- messages ----------

// LeaveMessage stores a note from the learner's AI tutor (max 280 characters, 5 a day).
func (s *Service) LeaveMessage(ctx context.Context, userID int64, text, lessonID string) error {
	text = cleanText(text)
	lessonID = strings.TrimSpace(lessonID)
	n := utf8.RuneCountInString(text)
	lib, err := s.LibFor(ctx, userID)
	if err != nil {
		return err
	}
	switch {
	case n == 0:
		return invalidf("the message is empty")
	case n > MaxMessageRunes:
		return invalidf("the message has %d characters; the limit is %d", n, MaxMessageRunes)
	case lessonID != "" && lib.Lessons[lessonID] == nil:
		return invalidf("unknown lesson id %q", lessonID)
	}
	since, err := s.startOf(ctx, userID, 0)
	if err != nil {
		return err
	}
	ok, err := s.Store.AddMessage(ctx, &store.LearnerMessage{UserID: userID, Body: text, LessonID: lessonID, CreatedAt: s.now()}, since, MessagesPerDay)
	if err != nil {
		return fmt.Errorf("save message: %w", err)
	}
	if !ok {
		return ErrMessageLimit
	}
	return nil
}

// DismissMessage hides a note. Another learner's note gives store.ErrNotFound;
// id 0 (a system message, never stored) is accepted and does nothing.
func (s *Service) DismissMessage(ctx context.Context, userID, id int64) error {
	if id == 0 {
		return nil
	}
	return s.Store.DismissMessage(ctx, userID, id)
}

// cleanText makes one line of plain text: control characters and the invisible
// marks that reverse or hide text are removed, white space is collapsed.
// Joiners stay: Indian scripts and emoji need them.
func cleanText(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r),
			r == 0x061C, r == 0x200B, r == 0x200E, r == 0x200F, r == 0xFEFF,
			r >= 0x202A && r <= 0x202E, r >= 0x2060 && r <= 0x206F,
			r >= 0xE0000 && r <= 0xE007F:
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	return strings.Join(strings.Fields(s), " ")
}
