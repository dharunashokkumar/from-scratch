package learn

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// DedupeWindow: an identical (lesson_id, kind, score, notes) result from the
// same learner within this window is the same result (the learner kit may
// retry a call that failed offline).
const DedupeWindow = 10 * time.Minute

const (
	MaxTargetLen = 200
	MaxNotesLen  = 4000
	MaxKeyLen    = 128
)

// TargetKind says what a record_result lesson_id names.
type TargetKind string

const (
	TargetLesson TargetKind = "lesson" // a lesson id
	TargetLab    TargetKind = "lab"    // lab:<lab-id>
	TargetTopic  TargetKind = "topic"  // topic:<slug>
	TargetRound  TargetKind = "round"  // round:<round>
	TargetOther  TargetKind = "other"  // "gaps" (the kit's /quiz-me gaps)
)

// Target is a resolved record_result lesson_id.
type Target struct {
	Raw    string
	Kind   TargetKind
	Name   string          // the part after the prefix ("" for plain lesson ids)
	Lesson *content.Lesson // lesson ids, and lab:<id> when a lesson owns that lab
	Skills []string        // skills the result counts for (may be empty)
}

// UnknownLessonError: a plain lesson_id that is not in the library.
type UnknownLessonError struct{ ID string }

func (e *UnknownLessonError) Error() string { return fmt.Sprintf("unknown lesson id %q", e.ID) }

// InvalidError is a bad record_result argument; its message is meant for the
// caller as is.
type InvalidError struct{ Msg string }

func (e *InvalidError) Error() string { return e.Msg }

func invalidf(format string, a ...any) error { return &InvalidError{Msg: fmt.Sprintf(format, a...)} }

// ErrNoLibrary: a plain lesson id cannot be checked without the library.
var ErrNoLibrary = errors.New("the lesson library is not loaded on the server; try again later")

var reName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/+-]*$`)

// ResolveTarget maps a record_result lesson_id to what it counts for:
//
//	<lesson-id>    that lesson's skills (UnknownLessonError if not in lib)
//	lab:<lab-id>   the skills of the lesson owning that lab, else record only
//	topic:<slug>   skill <slug> if any lesson lists it, else record only
//	round:<round>  record only (mock rounds are not tied to skills)
//	gaps           record only (/quiz-me gaps)
func ResolveTarget(lib *content.Library, raw string) (Target, error) {
	raw = strings.TrimSpace(raw)
	t := Target{Raw: raw}
	switch {
	case raw == "":
		return t, invalidf("lesson_id must not be empty: a lesson id, round:<round>, topic:<slug> or lab:<lab-id>")
	case len(raw) > MaxTargetLen:
		return t, invalidf("lesson_id too long (max %d bytes)", MaxTargetLen)
	case raw == "gaps":
		t.Kind, t.Name = TargetOther, raw
		return t, nil
	}
	if prefix, name, ok := strings.Cut(raw, ":"); ok {
		name = strings.TrimSpace(name)
		if !reName.MatchString(name) {
			return t, invalidf("lesson_id %q: the part after %q must be a plain id (letters, digits, . _ / + -)", raw, prefix+":")
		}
		t.Name = name
		switch strings.ToLower(prefix) {
		case "round":
			t.Kind = TargetRound
		case "topic":
			t.Kind = TargetTopic
			if KnownSkill(lib, name) {
				t.Skills = []string{name}
			}
		case "lab":
			t.Kind = TargetLab
			if l := LessonForLab(lib, name); l != nil {
				t.Lesson, t.Skills = l, l.Skills
			}
		default:
			return t, invalidf("lesson_id %q: unknown prefix %q; use a lesson id, round:<round>, topic:<slug> or lab:<lab-id>", raw, prefix)
		}
		t.Raw = strings.ToLower(prefix) + ":" + name
		return t, nil
	}
	if lib == nil {
		return t, ErrNoLibrary
	}
	l := lib.Lessons[raw]
	if l == nil {
		return t, &UnknownLessonError{ID: raw}
	}
	t.Kind, t.Lesson, t.Skills = TargetLesson, l, l.Skills
	return t, nil
}

// KnownSkill reports whether any lesson in lib lists skill id.
func KnownSkill(lib *content.Library, id string) bool {
	if lib == nil {
		return false
	}
	for _, l := range lib.Lessons {
		for _, s := range l.Skills {
			if s == id {
				return true
			}
		}
	}
	return false
}

// LessonForLab returns the lesson whose lab has this id, or nil.
func LessonForLab(lib *content.Library, labID string) *content.Lesson {
	if lib == nil {
		return nil
	}
	for _, l := range lib.Lessons {
		if l.Lab != nil && l.Lab.ID == labID {
			return l
		}
	}
	return nil
}

// Result is one record_result call.
type Result struct {
	Target    string // raw lesson_id
	Kind      string // any kind NormalizeKind accepts
	Score     int    // 0-100 (see NormalizeScore)
	Notes     string
	ClientKey string // optional idempotency key
}

// Outcome is what Record did.
type Outcome struct {
	Target     string        `json:"lesson_id" jsonschema:"the lesson_id as recorded (prefix lower-cased)"`
	TargetKind TargetKind    `json:"target_kind" jsonschema:"lesson, lab, topic, round or other"`
	LessonID   string        `json:"lesson,omitempty" jsonschema:"the library lesson the result counts for, if any"`
	Kind       string        `json:"kind"`
	Score      int           `json:"score" jsonschema:"0-100"`
	Passed     bool          `json:"passed" jsonschema:"the check passed its bar (teach-check/quiz >= 70, lab passed with <= 1 hint, mock/drill >= 67)"`
	Duplicate  bool          `json:"duplicate" jsonschema:"same client_key, or identical result within 10 minutes: nothing new was stored"`
	Changes    []SkillChange `json:"changes" jsonschema:"one entry per skill the result counts for; from == to when unchanged"`
}

var reKey = regexp.MustCompile(`^[A-Za-z0-9._:-]+$`)

// Record stores a result from the learner's Claude (record_result) and
// applies the level rules. lib may be nil for prefixed targets.
func (s *Service) Record(ctx context.Context, userID int64, lib *content.Library, r Result) (Outcome, error) {
	k, ok := NormalizeKind(r.Kind)
	if !ok {
		return Outcome{}, invalidf("kind must be one of %s (old names interview, explain, other still work), got %q", strings.Join(Kinds, ", "), r.Kind)
	}
	r.Kind = k
	if r.Score < 0 || r.Score > 100 {
		return Outcome{}, invalidf("score must be from 0 to 100, got %d", r.Score)
	}
	if len(r.Notes) > MaxNotesLen {
		return Outcome{}, invalidf("notes too long (%d bytes, max %d)", len(r.Notes), MaxNotesLen)
	}
	r.ClientKey = strings.TrimSpace(r.ClientKey)
	if r.ClientKey != "" && (len(r.ClientKey) > MaxKeyLen || !reKey.MatchString(r.ClientKey)) {
		return Outcome{}, invalidf("client_key must be 1-%d characters of letters, digits, . _ : -", MaxKeyLen)
	}
	t, err := ResolveTarget(lib, r.Target)
	if err != nil {
		return Outcome{}, err
	}
	return s.record(ctx, userID, t, r)
}

func keyTag(key string) string { return " [client_key=" + key + "]" }

func stripKey(body string) string {
	if i := strings.Index(body, " [client_key="); i >= 0 {
		return body[:i]
	}
	return body
}

func (s *Service) record(ctx context.Context, userID int64, t Target, r Result) (Outcome, error) {
	now := s.now()
	notes := strings.TrimSpace(r.Notes)
	c := check{kind: r.Kind, score: r.Score}
	if r.Kind == KindLab {
		c.labPass = labPassFromNotes(r.Score, notes)
	}
	if r.Kind == KindMock || r.Kind == KindDrill {
		c.aiPair = isAIPair(notes)
	}
	out := Outcome{Target: t.Raw, TargetKind: t.Kind, Kind: r.Kind, Score: r.Score, Passed: c.passed(), Changes: []SkillChange{}}
	eventLesson := t.Raw
	body := r.Kind + ": " + notes
	if t.Lesson != nil {
		out.LessonID = t.Lesson.ID
		if t.Raw != t.Lesson.ID {
			eventLesson = t.Lesson.ID
			body = r.Kind + " [" + t.Raw + "]: " + notes
		}
	}

	dup, err := s.duplicate(ctx, userID, eventLesson, body, r.ClientKey, r.Score, now)
	if err != nil {
		return out, err
	}
	if dup {
		out.Duplicate = true
		have, err := s.skillMap(ctx, userID)
		if err != nil {
			return out, err
		}
		for _, id := range t.Skills {
			lv := 0
			if sk, ok := have[id]; ok {
				lv = EffectiveLevel(sk)
			}
			out.Changes = append(out.Changes, SkillChange{Skill: id, From: lv, To: lv, Reason: "duplicate result, already recorded"})
		}
		return out, nil
	}

	stored := body
	if r.ClientKey != "" {
		stored += keyTag(r.ClientKey)
	}
	frac := float64(r.Score) / 100
	if err := s.Store.AddEvent(ctx, &store.LearnerEvent{UserID: userID, Kind: store.EventResult, LessonID: eventLesson, Body: stored, Score: &frac, CreatedAt: now}); err != nil {
		return out, err
	}
	if t.Lesson != nil {
		st := store.ProgressStarted
		if r.Kind == KindLab && c.labPass {
			st = store.ProgressCompleted
		}
		if err := s.progress(ctx, userID, t.Lesson.ID, st); err != nil {
			return out, err
		}
	}
	ch, err := s.apply(ctx, userID, t.Skills, c, r.Kind, t.Raw, notes)
	if err != nil {
		return out, err
	}
	if ch != nil {
		out.Changes = ch
	}
	return out, nil
}

// duplicate: same client key ever recorded, or (no key) an identical result
// event within DedupeWindow.
func (s *Service) duplicate(ctx context.Context, userID int64, lessonID, body, key string, score int, now time.Time) (bool, error) {
	if key != "" {
		tag := keyTag(key)
		evs, err := s.Store.ListEvents(ctx, userID, tag, 20)
		if err != nil {
			return false, err
		}
		for _, e := range evs {
			if e.Kind == store.EventResult && strings.HasSuffix(e.Body, tag) {
				return true, nil
			}
		}
		return false, nil
	}
	evs, err := s.Store.ListEvents(ctx, userID, lessonID, 50)
	if err != nil {
		return false, err
	}
	for _, e := range evs {
		if e.Kind != store.EventResult || e.LessonID != lessonID || e.Score == nil {
			continue
		}
		if age := now.Sub(e.CreatedAt); age > DedupeWindow || age < -time.Minute {
			continue
		}
		if int(*e.Score*100+0.5) == score && stripKey(e.Body) == body {
			return true, nil
		}
	}
	return false, nil
}
