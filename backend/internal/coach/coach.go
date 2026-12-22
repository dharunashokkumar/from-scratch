// Package coach lets the learner's own Claude Code run their path.
//
//	site -> job with a prompt -> fromscratch agent -> claude -p (read-only tools)
//	     <- text with @@@ blocks <- checked here, then stored for this learner
//
// Claude never writes to the platform by itself in these jobs: it answers, and
// this package decides what the answer may change. Everything it changes
// belongs to the one learner whose job it was. No AI runs on the server.
package coach

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/jobs"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// Limits.
const (
	MinAnswers    = 5 // before Claude may end the interview
	MaxAnswers    = 8 // after that it has to
	MaxAnswer     = 1500
	MaxTopic      = 200
	MaxItems      = 20
	LessonsPerDay = 5 // written lessons in 24 hours
	maxTries      = 2 // jobs per lesson: the first and one repair
)

// LookEvery is the pause between two looks in the background.
const LookEvery = 20 * time.Hour

// Refused is an error with a text for the learner.
type Refused struct{ Msg string }

func (e *Refused) Error() string { return e.Msg }

var (
	ErrBusy        = &Refused{"Claude is still working on the last thing. Wait for it, then try again."}
	ErrLessonLimit = &Refused{fmt.Sprintf("That is %d lessons in one day. Learn one of them first, then ask again tomorrow.", LessonsPerDay)}
	ErrNoInterview = &Refused{"No interview is waiting for an answer."}
	ErrNoTopic     = &Refused{"Write what the lesson should be about."}
)

type Service struct {
	Store store.Store
	Jobs  jobs.Hub
	Game  *game.Service
	Lib   func() *content.Library
	Log   *slog.Logger
	Now   func() time.Time

	mu    sync.Mutex
	built map[int64]*content.Lesson // own lessons never change once ready
}

// New builds the service and makes g show each learner their own plan.
func New(st store.Store, hub jobs.Hub, g *game.Service, lib func() *content.Library, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	s := &Service{Store: st, Jobs: hub, Game: g, Lib: lib, Log: log, Now: time.Now, built: map[int64]*content.Lesson{}}
	g.Personal = s.Library
	return s
}

// ---------- the learner's library ----------

// OwnID is the lesson id of an own lesson.
func OwnID(id int64) string { return "my-" + strconv.FormatInt(id, 10) }

const builtMax = 500 // built lessons kept in memory

func (s *Service) lesson(o *store.OwnLesson) *content.Lesson {
	s.mu.Lock()
	l := s.built[o.ID]
	s.mu.Unlock()
	if l != nil {
		return l
	}
	l, problems := content.BuildOwn(OwnID(o.ID), o.Title, o.Body, o.Practice)
	if len(problems) > 0 { // the rules became stricter since it was stored
		s.Log.Warn("own lesson left out", "lesson", o.ID, "problem", problems[0])
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.built) >= builtMax {
		clear(s.built)
	}
	s.built[o.ID] = l
	return l
}

func (s *Service) plan(ctx context.Context, userID int64) (*store.Plan, error) {
	p, err := s.Store.GetPlan(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return &store.Plan{UserID: userID}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load plan: %w", err)
	}
	return p, nil
}

// Library is lib with the learner's plan in front: their own lessons that the
// plan does not mention, then the plan in its order.
func (s *Service) Library(ctx context.Context, userID int64, lib *content.Library) (*content.Library, error) {
	p, err := s.plan(ctx, userID)
	if err != nil {
		return nil, err
	}
	own, err := s.Store.ListOwnLessons(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("load own lessons: %w", err)
	}
	mine := map[string]*content.Lesson{}
	inPlan := map[string]bool{}
	for _, it := range p.Items {
		inPlan[it.LessonID] = true
	}
	var ls []*content.Lesson
	for i := range own {
		if own[i].Status != store.OwnReady {
			continue
		}
		if l := s.lesson(&own[i]); l != nil {
			mine[l.ID] = l
			if !inPlan[l.ID] {
				ls = append(ls, l)
			}
		}
	}
	for _, it := range p.Items {
		if l := mine[it.LessonID]; l != nil {
			ls = append(ls, l)
		} else if l := lib.Lessons[it.LessonID]; l != nil {
			ls = append(ls, l)
		}
	}
	return lib.WithOwn("Made for you", p.Summary, ls), nil
}

// ---------- what the learner asks for ----------

// save writes p. A conflict means another request was faster.
func (s *Service) save(ctx context.Context, p *store.Plan) error {
	p.UpdatedAt = s.Now()
	err := s.Store.SavePlan(ctx, p)
	if errors.Is(err, store.ErrConflict) {
		return ErrBusy
	}
	if err != nil {
		return fmt.Errorf("save plan: %w", err)
	}
	return nil
}

// send queues a job and makes the plan wait for it.
func (s *Service) send(ctx context.Context, p *store.Plan, kind, prompt string) error {
	j := &store.Job{UserID: p.UserID, Kind: kind, Prompt: prompt, CreatedAt: s.Now()}
	if err := s.Jobs.Enqueue(ctx, j); err != nil {
		return fmt.Errorf("queue %s: %w", kind, err)
	}
	p.JobID, p.Problem = j.ID, ""
	if err := s.save(ctx, p); err != nil {
		if cerr := s.Jobs.Cancel(ctx, p.UserID, j.ID); cerr != nil {
			s.Log.Warn("cancel unused job", "job", j.ID, "err", cerr)
		}
		return err
	}
	return nil
}

// free loads the plan and refuses while a job of it is running.
func (s *Service) free(ctx context.Context, userID int64) (*store.Plan, error) {
	if err := s.Settle(ctx, userID); err != nil {
		return nil, err
	}
	p, err := s.plan(ctx, userID)
	if err == nil && p.JobID != 0 {
		err = ErrBusy
	}
	return p, err
}

// StartInterview begins the talk with Claude, or begins it again. The old plan
// stays in use until the new one is there.
func (s *Service) StartInterview(ctx context.Context, userID int64, auto bool) error {
	p, err := s.free(ctx, userID)
	if err != nil {
		return err
	}
	p.Status, p.Talk, p.Auto = store.PlanAsking, nil, auto
	return s.ask(ctx, p)
}

func (s *Service) ask(ctx context.Context, p *store.Plan) error {
	prefs, err := s.Game.Prefs(ctx, p.UserID)
	if err != nil {
		return err
	}
	return s.send(ctx, p, store.JobPathInterview, interviewPrompt(s.Lib(), prefs, p.Talk))
}

// Answer adds the learner's answer and asks for the next question.
func (s *Service) Answer(ctx context.Context, userID int64, text string) error {
	p, err := s.free(ctx, userID)
	if err != nil {
		return err
	}
	if p.Status != store.PlanAsking || len(p.Talk) == 0 || p.Talk[len(p.Talk)-1].Who != whoCoach {
		return ErrNoInterview
	}
	text = clip(strings.TrimSpace(text), MaxAnswer)
	if text == "" {
		text = "I don't know."
	}
	p.Talk = append(p.Talk, store.Turn{Who: whoLearner, Text: text})
	return s.ask(ctx, p)
}

// Again repeats the last interview job after a problem.
func (s *Service) Again(ctx context.Context, userID int64) error {
	p, err := s.free(ctx, userID)
	if err != nil {
		return err
	}
	if p.Status != store.PlanAsking {
		return ErrNoInterview
	}
	return s.ask(ctx, p)
}

// Paused reports whether p has a stopped interview that can go on.
func Paused(p *store.Plan) bool { return p.Status != store.PlanAsking && len(p.Talk) > 0 }

// ContinueInterview goes on with a stopped interview: at the open question, or
// with the next one when the learner stopped while Claude was thinking.
func (s *Service) ContinueInterview(ctx context.Context, userID int64) error {
	p, err := s.free(ctx, userID)
	if err != nil {
		return err
	}
	if p.Status == store.PlanAsking {
		return nil // a second click
	}
	if !Paused(p) {
		return ErrNoInterview
	}
	p.Status, p.Problem = store.PlanAsking, ""
	if p.Talk[len(p.Talk)-1].Who == whoCoach {
		return s.save(ctx, p)
	}
	return s.ask(ctx, p)
}

// StopInterview leaves the talk without a new plan. The answers stay, so that
// ContinueInterview can go on; a talk without any answer is dropped.
func (s *Service) StopInterview(ctx context.Context, userID int64) error {
	p, err := s.plan(ctx, userID)
	if err != nil || p.Status != store.PlanAsking {
		return err
	}
	job := p.JobID
	p.Status, p.JobID, p.Problem = store.PlanNone, 0, ""
	if answersIn(p.Talk) == 0 {
		p.Talk = nil
	}
	if len(p.Items) > 0 {
		p.Status = store.PlanReady
	}
	if err := s.save(ctx, p); err != nil || job == 0 {
		return err
	}
	return s.Jobs.Cancel(ctx, userID, job)
}

// SetAuto allows or stops the daily look in the background.
func (s *Service) SetAuto(ctx context.Context, userID int64, on bool) error {
	p, err := s.plan(ctx, userID)
	if err != nil {
		return err
	}
	p.Auto = on
	return s.save(ctx, p)
}

// Look asks Claude to read the learner's results and adjust the plan.
func (s *Service) Look(ctx context.Context, userID int64) error {
	p, err := s.free(ctx, userID)
	if err != nil {
		return err
	}
	if p.Status == store.PlanAsking {
		return ErrBusy
	}
	own, err := s.Store.ListOwnLessons(ctx, userID)
	if err != nil {
		return fmt.Errorf("load own lessons: %w", err)
	}
	now := s.Now()
	p.CoachedAt = &now
	return s.send(ctx, p, store.JobCoach, coachPrompt(s.Lib(), p, own))
}

// Ask has a lesson written about topic, for this learner only.
func (s *Service) Ask(ctx context.Context, userID int64, topic, why string) error {
	topic, why = line(topic, MaxTopic), line(why, 300)
	if topic == "" {
		return ErrNoTopic
	}
	l := &store.OwnLesson{UserID: userID, Topic: topic, Why: why, Status: store.OwnWriting, CreatedAt: s.Now()}
	ok, err := s.Store.AddOwnLesson(ctx, l, s.Now().Add(-24*time.Hour), LessonsPerDay)
	if err != nil {
		return fmt.Errorf("save lesson request: %w", err)
	}
	if !ok {
		return ErrLessonLimit
	}
	return s.write(ctx, l, writePrompt(s.Lib(), l, nil))
}

func (s *Service) write(ctx context.Context, l *store.OwnLesson, prompt string) error {
	from := l.JobID
	j := &store.Job{UserID: l.UserID, Kind: store.JobWriteLesson, Prompt: prompt, CreatedAt: s.Now()}
	err := s.Jobs.Enqueue(ctx, j)
	if err != nil {
		l.Status, l.Problem = store.OwnFailed, "It could not be sent to your Claude Code. Ask again later."
	} else {
		l.JobID, l.Tries = j.ID, l.Tries+1
	}
	if uerr := s.Store.UpdateOwnLesson(ctx, l, from); uerr != nil {
		if err == nil { // deleted meanwhile, or another caller was faster: nobody waits for this job
			if cerr := s.Jobs.Cancel(ctx, l.UserID, j.ID); cerr != nil {
				s.Log.Warn("cancel unused job", "job", j.ID, "err", cerr)
			}
		}
		return fmt.Errorf("update lesson: %w", uerr)
	}
	if err != nil {
		return fmt.Errorf("queue lesson: %w", err)
	}
	return nil
}

// Delete removes an own lesson, also one that is still being written.
func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	own, err := s.Store.ListOwnLessons(ctx, userID)
	if err != nil {
		return err
	}
	if err := s.Store.DeleteOwnLesson(ctx, userID, id); err != nil {
		return err
	}
	for _, l := range own {
		if l.ID == id && l.Status == store.OwnWriting && l.JobID != 0 {
			return s.Jobs.Cancel(ctx, userID, l.JobID)
		}
	}
	return nil
}

// ---------- what comes back ----------

func over(st store.JobStatus) bool {
	return st == store.JobDone || st == store.JobFailed || st == store.JobCancelled
}

// finished returns the job if it is over, or nil while it runs.
func (s *Service) finished(ctx context.Context, userID, id int64) (*store.Job, error) {
	j, err := s.Store.GetJob(ctx, userID, id)
	if errors.Is(err, store.ErrNotFound) {
		return &store.Job{ID: id, Status: store.JobFailed, Error: "the job is gone"}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load job: %w", err)
	}
	if !over(j.Status) {
		return nil, nil
	}
	return j, nil
}

// Settle applies every finished job of the learner. It may run at the same
// time in several places: each result is applied once.
func (s *Service) Settle(ctx context.Context, userID int64) error {
	p, err := s.plan(ctx, userID)
	if err != nil {
		return err
	}
	if p.JobID != 0 {
		j, err := s.finished(ctx, userID, p.JobID)
		if err != nil {
			return err
		}
		if j != nil {
			if err := s.applyPlan(ctx, p, j); err != nil && !errors.Is(err, ErrBusy) {
				return err
			}
		}
	}
	own, err := s.Store.ListOwnLessons(ctx, userID)
	if err != nil {
		return fmt.Errorf("load own lessons: %w", err)
	}
	for i := range own {
		if own[i].Status != store.OwnWriting {
			continue
		}
		if err := s.applyLesson(ctx, &own[i]); err != nil && !errors.Is(err, store.ErrConflict) {
			return err
		}
	}
	return nil
}

func (s *Service) applyPlan(ctx context.Context, p *store.Plan, j *store.Job) error {
	b := blocks(j.Output)
	p.JobID, p.Problem = 0, ""
	if j.Status != store.JobDone {
		p.Problem = "Claude Code did not finish this step."
		if j.Status == store.JobCancelled {
			p.Problem = "This step was stopped."
		}
		return s.save(ctx, p)
	}
	own, err := s.Store.ListOwnLessons(ctx, p.UserID)
	if err != nil {
		return fmt.Errorf("load own lessons: %w", err)
	}
	items := planItems(s.Lib(), own, b["plan"])

	if j.Kind == store.JobPathInterview {
		answers := answersIn(p.Talk)
		switch {
		case len(items) >= 3 && answers >= MinAnswers:
			p.Status, p.MadeBy, p.Items, p.Talk = store.PlanReady, store.PlanByClaude, items, nil
			p.Summary = line(b["summary"], 600)
			now := s.Now()
			p.CoachedAt = &now
			if err := s.save(ctx, p); err != nil {
				return err
			}
			if topic, why := topicOf(b["write"]); topic != "" {
				s.try("write a lesson", s.Ask(ctx, p.UserID, topic, why))
			}
			return nil
		case b["question"] != "" && answers < MaxAnswers:
			p.Talk = append(p.Talk, store.Turn{Who: whoCoach, Text: clip(b["question"], 1200), Choices: choices(b["choices"])})
		default:
			p.Problem = "The answer from Claude Code had no question and no plan in it."
		}
		return s.save(ctx, p)
	}

	// A look in the background.
	note, topic, why := line(b["note"], game.MaxMessageRunes), "", ""
	if len(items) >= 3 {
		p.Status, p.MadeBy, p.Items = store.PlanReady, store.PlanByClaude, items
	}
	if sum := line(b["summary"], 600); sum != "" && len(p.Items) > 0 {
		p.Summary = sum
	}
	if note == "" && len(items) < 3 {
		p.Problem = "Claude Code looked, but its answer had no note and no plan in it."
	}
	if err := s.save(ctx, p); err != nil { // first: only one caller gets past this
		return err
	}
	if note != "" {
		s.try("leave a note", s.Game.LeaveMessage(ctx, p.UserID, note, ""))
	}
	if topic, why = topicOf(b["write"]); topic != "" {
		s.try("write a lesson", s.Ask(ctx, p.UserID, topic, why))
	}
	return nil
}

func (s *Service) try(what string, err error) {
	if err != nil {
		s.Log.Info("coach: could not "+what, "err", err)
	}
}

func (s *Service) applyLesson(ctx context.Context, l *store.OwnLesson) error {
	from := l.JobID
	fail := func(problem string) error {
		l.Status, l.Problem = store.OwnFailed, problem
		return s.Store.UpdateOwnLesson(ctx, l, from)
	}
	if from == 0 { // the server stopped between saving and queueing
		if s.Now().Sub(l.CreatedAt) > 2*time.Minute {
			return fail("It was never sent to your Claude Code. Ask again.")
		}
		return nil
	}
	j, err := s.finished(ctx, l.UserID, from)
	if err != nil || j == nil {
		return err
	}
	if j.Status == store.JobCancelled {
		return fail("It was stopped.")
	}
	var problems []string
	if j.Status == store.JobFailed {
		problems = []string{"the last try ended with an error before the lesson was complete"}
	} else {
		b := blocks(j.Output)
		var built *content.Lesson
		title := line(b["title"], 90)
		if built, problems = content.BuildOwn(OwnID(l.ID), title, b["lesson"], b["exercises"]); len(problems) == 0 {
			l.Title, l.Body, l.Practice, l.Status, l.Problem = built.Title, b["lesson"], b["exercises"], store.OwnReady, ""
			return s.Store.UpdateOwnLesson(ctx, l, from)
		}
	}
	if l.Tries >= maxTries {
		s.Log.Info("own lesson failed", "lesson", l.ID, "problems", len(problems))
		return fail("The lesson did not pass our checks (" + clip(problems[0], 160) + ").")
	}
	return s.write(ctx, l, writePrompt(s.Lib(), l, problems))
}

// ---------- in the background ----------

// JobDone is the hub's OnDone hook.
func (s *Service) JobDone(userID, _ int64) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := s.Settle(ctx, userID); err != nil {
		s.Log.Error("coach: apply finished jobs", "user", userID, "err", err)
	}
}

// Maybe takes the daily look if the learner allowed it, the last one is long
// enough ago and they learned something since. Call it when an agent connects
// and from time to time while it stays connected.
func (s *Service) Maybe(ctx context.Context, userID int64) error {
	p, err := s.plan(ctx, userID)
	if err != nil || !p.Auto || p.Status != store.PlanReady || p.JobID != 0 {
		return err
	}
	last := p.UpdatedAt
	if p.CoachedAt != nil {
		last = *p.CoachedAt
	}
	if s.Now().Sub(last) < LookEvery {
		return nil
	}
	parts, err := s.Store.ListParts(ctx, userID)
	if err != nil {
		return fmt.Errorf("load finished parts: %w", err)
	}
	if len(parts) == 0 || !parts[len(parts)-1].DoneAt.After(last) {
		return nil
	}
	if err := s.Look(ctx, userID); err != nil && !errors.Is(err, ErrBusy) {
		return err
	}
	return nil
}

// AgentOnline is the hub's OnAgent hook.
func (s *Service) AgentOnline(userID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := s.Maybe(ctx, userID); err != nil {
		s.Log.Error("coach: look at progress", "user", userID, "err", err)
	}
}

// Run calls Maybe for every connected learner until ctx ends.
func (s *Service) Run(ctx context.Context, every time.Duration, online func() []int64) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			for _, id := range online() {
				s.AgentOnline(id)
			}
		}
	}
}
