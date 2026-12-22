package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

const (
	historyDefault  = 20
	historyMax      = 100
	historyScan     = 500 // rows read per source before filtering/merging
	searchDefault   = 10
	searchMax       = 50
	maxProposal     = 200 * 1024
	maxReason       = 4000
	maxTarget       = 300
	reviewPath      = "/review-queue"
	snippetRadius   = 80
	didYouMeanCount = 5
)

func ts(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func levelName(l int) string {
	if l >= 0 && l < len(store.SkillLevelNames) {
		return store.SkillLevelNames[l]
	}
	return fmt.Sprintf("level %d", l)
}

// ---------------------------------------------------------------- my_state

type NoInput struct{}

type EvidenceOut struct {
	At     string `json:"at"`
	Source string `json:"source"`
	Ref    string `json:"ref,omitempty"`
	Note   string `json:"note,omitempty"`
}

type SkillOut struct {
	ID           string       `json:"id"`
	Level        int          `json:"level" jsonschema:"0 unseen, 1 seen, 2 can explain, 3 can implement, 4 interview-ready"`
	LevelName    string       `json:"level_name"`
	LastEvidence *EvidenceOut `json:"last_evidence,omitempty"`
	UpdatedAt    string       `json:"updated_at,omitempty"`
}

// skillOut reports the effective level (learn.EffectiveLevel), which can be
// below the stored one after a failed recheck.
func skillOut(s store.Skill) SkillOut {
	lv := learn.EffectiveLevel(s)
	o := SkillOut{ID: s.SkillID, Level: lv, LevelName: levelName(lv), UpdatedAt: ts(s.UpdatedAt)}
	if n := len(s.Evidence); n > 0 {
		e := s.Evidence[n-1]
		o.LastEvidence = &EvidenceOut{At: ts(e.At), Source: e.Source, Ref: e.Ref, Note: e.Note}
	}
	return o
}

// StateOut is the learner snapshot plus streak, goal and next part.
type StateOut struct {
	learn.State
	game.Snapshot
}

func nextLine(n *game.NextPart) string {
	s := fmt.Sprintf("%s part=%s %q in %q", n.LessonID, n.Part, n.PartTitle, n.LessonTitle)
	if n.Minutes > 0 {
		s += fmt.Sprintf(" (%d min)", n.Minutes)
	}
	return s
}

func (t *tools) myState(ctx context.Context, _ *mcp.CallToolRequest, _ NoInput) (*mcp.CallToolResult, StateOut, error) {
	var out StateOut
	if t.d.Learn == nil {
		return nil, out, errNoLearn
	}
	lib, libErr := t.lib()
	var err error
	if out.State, err = t.d.Learn.State(ctx, t.user.ID, lib); err != nil {
		return nil, out, internal("reading learner state", err)
	}
	if out.Snapshot, err = t.d.Game.Snapshot(ctx, t.user.ID); err != nil {
		return nil, out, internal("reading streak and goal", err)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Learner: %s <%s> (%s)\n", out.User.Name, out.User.Email, out.User.Role)
	fmt.Fprintf(&b, "Path %s: streak %d, XP today %d of %d, reviews due %d\n", out.Path, out.Streak, out.XPToday, out.DailyGoal, out.DueReviews)
	if out.NextPart != nil {
		fmt.Fprintf(&b, "Teach next: %s\n", nextLine(out.NextPart))
	} else if libErr == nil {
		b.WriteString("Teach next: no open part on this path\n")
	}
	for _, w := range out.WeakSkills {
		fmt.Fprintf(&b, "Weak: %s (%s) last score %d\n", w.LessonID, strings.Join(w.Skills, ", "), w.Score)
	}
	fmt.Fprintf(&b, "Now: track=%s lesson=%s goal=%s deadline=%s\n", out.Now.Track, out.Now.Lesson, out.Now.Goal, out.Now.Deadline)
	if libErr != nil {
		b.WriteString("Lesson library not loaded; track progress unavailable.\n")
	}
	for _, tp := range out.Tracks {
		fmt.Fprintf(&b, "Track %s: %d/%d completed, %d in progress\n", tp.ID, tp.Completed, tp.Total, tp.Started)
	}
	if len(out.Skills) == 0 {
		b.WriteString("Skills: none recorded yet\n")
	} else {
		ids := make([]string, 0, len(out.Skills))
		for id := range out.Skills {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		parts := make([]string, 0, len(ids))
		for _, id := range ids {
			sk := out.Skills[id]
			parts = append(parts, fmt.Sprintf("%s=%d (%s, %d evidence)", id, sk.Level, sk.Updated, sk.EvidenceCount))
		}
		fmt.Fprintf(&b, "Skills (0-4): %s\n", strings.Join(parts, ", "))
	}
	if len(out.NextLessons) > 0 {
		parts := make([]string, 0, len(out.NextLessons))
		for _, n := range out.NextLessons {
			parts = append(parts, fmt.Sprintf("%s (%s, %d min)", n.ID, n.Title, n.Minutes))
		}
		fmt.Fprintf(&b, "Next: %s\n", strings.Join(parts, "; "))
	}
	if len(out.RecentResults) > 0 {
		parts := make([]string, 0, len(out.RecentResults))
		for _, r := range out.RecentResults {
			parts = append(parts, fmt.Sprintf("%s %s %d", r.Kind, r.Ref, r.Score))
		}
		fmt.Fprintf(&b, "Recent: %s\n", strings.Join(parts, "; "))
	}
	fmt.Fprintf(&b, "Pending proposals: %d; open jobs: %d", out.PendingProposals, out.OpenJobs)
	return textResult(b.String()), out, nil
}

// ---------------------------------------------------------------- my_history

type HistoryIn struct {
	Query string `json:"query,omitempty" jsonschema:"case-insensitive substring on lesson id or text; empty = everything"`
	Limit int    `json:"limit,omitempty" jsonschema:"max items (default 20, max 100)"`
}

type HistoryItem struct {
	At       string   `json:"at"`
	Type     string   `json:"type" jsonschema:"event, quiz or lab"`
	Kind     string   `json:"kind,omitempty" jsonschema:"event kind: question, stuck, explain, note, result"`
	LessonID string   `json:"lesson_id,omitempty"`
	Text     string   `json:"text"`
	Score    *float64 `json:"score,omitempty" jsonschema:"0..1 fraction (x100 for the 0-100 record_result scale)"`
	ID       int64    `json:"id"`

	at time.Time
}

type HistoryOut struct {
	Query string        `json:"query"`
	Items []HistoryItem `json:"items"`
}

func (t *tools) myHistory(ctx context.Context, _ *mcp.CallToolRequest, in HistoryIn) (*mcp.CallToolResult, HistoryOut, error) {
	uid := t.user.ID
	limit := in.Limit
	if limit <= 0 {
		limit = historyDefault
	}
	if limit > historyMax {
		limit = historyMax
	}
	q := strings.TrimSpace(in.Query)
	lq := strings.ToLower(q)
	match := func(fields ...string) bool {
		if lq == "" {
			return true
		}
		for _, f := range fields {
			if strings.Contains(strings.ToLower(f), lq) {
				return true
			}
		}
		return false
	}
	out := HistoryOut{Query: q, Items: []HistoryItem{}}
	st := t.d.Store

	evs, err := st.ListEvents(ctx, uid, q, limit)
	if err != nil {
		return nil, out, internal("reading events", err)
	}
	for _, e := range evs {
		if e.UserID != 0 && e.UserID != uid {
			continue
		}
		out.Items = append(out.Items, HistoryItem{At: ts(e.CreatedAt), at: e.CreatedAt, Type: "event", Kind: e.Kind, LessonID: e.LessonID, Text: e.Body, Score: e.Score, ID: e.ID})
	}
	qa, err := st.ListQuizAttempts(ctx, uid, "", historyScan)
	if err != nil {
		return nil, out, internal("reading quiz attempts", err)
	}
	for _, a := range qa {
		if (a.UserID != 0 && a.UserID != uid) || !match(a.LessonID) {
			continue
		}
		sc := a.Score
		out.Items = append(out.Items, HistoryItem{At: ts(a.CreatedAt), at: a.CreatedAt, Type: "quiz", LessonID: a.LessonID,
			Text: fmt.Sprintf("quiz %d/%d correct", a.Correct, a.Total), Score: &sc, ID: a.ID})
	}
	lr, err := st.ListLabResults(ctx, uid, "", historyScan)
	if err != nil {
		return nil, out, internal("reading lab results", err)
	}
	for _, r := range lr {
		if (r.UserID != 0 && r.UserID != uid) || !match(r.LessonID, r.LabID, r.Output) {
			continue
		}
		res := "failed"
		if r.Passed {
			res = "passed"
		}
		out.Items = append(out.Items, HistoryItem{At: ts(r.CreatedAt), at: r.CreatedAt, Type: "lab", LessonID: r.LessonID,
			Text: fmt.Sprintf("lab %s %s (%d/%d steps)", r.LabID, res, r.StepsPassed, r.StepsTotal), ID: r.ID})
	}
	sort.SliceStable(out.Items, func(i, j int) bool { return out.Items[i].at.After(out.Items[j].at) })
	if len(out.Items) > limit {
		out.Items = out.Items[:limit]
	}

	var b strings.Builder
	if q == "" {
		fmt.Fprintf(&b, "%d history items (newest first)", len(out.Items))
	} else {
		fmt.Fprintf(&b, "%d history items matching %q (newest first)", len(out.Items), q)
	}
	for _, it := range out.Items {
		fmt.Fprintf(&b, "\n- %s [%s", it.At, it.Type)
		if it.Kind != "" {
			b.WriteString(":" + it.Kind)
		}
		b.WriteString("]")
		if it.LessonID != "" {
			b.WriteString(" " + it.LessonID)
		}
		if it.Score != nil {
			fmt.Fprintf(&b, " score=%.0f", *it.Score*100)
		}
		b.WriteString(": " + oneLine(it.Text, 160))
	}
	return textResult(b.String()), out, nil
}

// ---------------------------------------------------------------- record_result

type RecordIn struct {
	LessonID  string  `json:"lesson_id" jsonschema:"a lesson id (linux-permissions), round:<round>, topic:<slug>, lab:<lab-id> or gaps"`
	Part      string  `json:"part,omitempty" jsonschema:"part of the lesson this check was about, from my_state next_part: see, learn-1, ... Leave out for a whole-lesson quiz, lab or mock"`
	Kind      string  `json:"kind" jsonschema:"teach-check, quiz, lab, mock or drill (old names: explain = teach-check, interview = mock)"`
	Score     float64 `json:"score" jsonschema:"0-100. A non-whole value between 0 and 1 (0.8) is read as an old-style fraction; 0 and 1 are percentages"`
	Notes     string  `json:"notes,omitempty" jsonschema:"what was tested and how it went; for labs include passed=<p>/<t>; hints=<h>"`
	ClientKey string  `json:"client_key,omitempty" jsonschema:"optional idempotency key: a retry with the same key is recorded once"`
}

type RecordOut struct {
	LessonID   string              `json:"lesson_id" jsonschema:"the lesson_id as recorded"`
	TargetKind string              `json:"target_kind" jsonschema:"lesson, lab, topic, round or other"`
	Lesson     string              `json:"lesson,omitempty" jsonschema:"library lesson the result counts for, if any"`
	Kind       string              `json:"kind"`
	Score      int                 `json:"score" jsonschema:"0-100"`
	Passed     bool                `json:"passed" jsonschema:"teach-check/quiz >= 70, lab passed with <= 1 hint, mock/drill >= 67"`
	Duplicate  bool                `json:"duplicate" jsonschema:"already recorded (same client_key, or identical within 10 minutes); nothing new stored"`
	Recorded   bool                `json:"recorded"`
	Changes    []learn.SkillChange `json:"changes" jsonschema:"per skill: level before and after, and why"`
	Skills     []SkillOut          `json:"skills" jsonschema:"current levels of the skills this result counts for"`
	XP         int                 `json:"xp" jsonschema:"XP paid for this result; 0 when it was paid before or nothing was finished"`
	XPToday    int                 `json:"xp_today"`
	Streak     int                 `json:"streak"`
	GoalMet    bool                `json:"goal_just_met" jsonschema:"this result reached the daily goal"`
	PartDone   string              `json:"part_done,omitempty" jsonschema:"the part this result finished on the learner's map"`
	UnitDone   bool                `json:"unit_done" jsonschema:"that was the last part of the lesson"`
	NextPart   *game.NextPart      `json:"next_part,omitempty"`
}

func (t *tools) recordResult(ctx context.Context, _ *mcp.CallToolRequest, in RecordIn) (*mcp.CallToolResult, RecordOut, error) {
	out := RecordOut{Changes: []learn.SkillChange{}, Skills: []SkillOut{}}
	if t.d.Learn == nil {
		return nil, out, errNoLearn
	}
	score, err := learn.NormalizeScore(in.Score)
	if err != nil {
		return nil, out, err
	}
	lib, err := t.libFor(ctx)
	if err != nil && !errors.Is(err, errNoLibrary) { // prefixed ids (round:, topic:, lab:) work without the library
		return nil, out, err
	}
	in.Part = strings.TrimSpace(in.Part)
	if err := checkPart(lib, in); err != nil {
		return nil, out, err
	}
	oc, err := t.d.Learn.Record(ctx, t.user.ID, lib, learn.Result{Target: in.LessonID, Kind: in.Kind, Score: score, Notes: in.Notes, ClientKey: in.ClientKey})
	if err != nil {
		var ul *learn.UnknownLessonError
		var bad *learn.InvalidError
		switch {
		case errors.As(err, &ul):
			return nil, out, unknownLesson(lib, ul.ID)
		case errors.As(err, &bad), errors.Is(err, learn.ErrNoLibrary):
			return nil, out, err
		}
		return nil, out, internal("recording result", err)
	}
	out.LessonID, out.TargetKind, out.Lesson, out.Kind, out.Score = oc.Target, string(oc.TargetKind), oc.LessonID, oc.Kind, oc.Score
	out.Passed, out.Duplicate, out.Recorded = oc.Passed, oc.Duplicate, !oc.Duplicate
	if oc.Changes != nil {
		out.Changes = oc.Changes
	}

	if err := t.reward(ctx, lib, in, oc, &out); err != nil {
		return nil, out, internal("the result is stored, but paying XP", err)
	}

	skills, err := t.d.Store.ListSkills(ctx, t.user.ID)
	if err != nil {
		return nil, out, internal("reading skills", err)
	}
	have := map[string]store.Skill{}
	for _, s := range skills {
		have[s.SkillID] = s
	}
	for _, c := range out.Changes {
		s, ok := have[c.Skill]
		if !ok {
			s = store.Skill{SkillID: c.Skill}
		}
		out.Skills = append(out.Skills, skillOut(s))
	}

	var b strings.Builder
	if out.Duplicate {
		fmt.Fprintf(&b, "Already recorded: %s %d for %s (duplicate, nothing new stored).", out.Kind, out.Score, out.LessonID)
	} else {
		fmt.Fprintf(&b, "Recorded %s %d for %s.", out.Kind, out.Score, out.LessonID)
		if out.Passed {
			b.WriteString(" Passed.")
		} else {
			b.WriteString(" Below the bar.")
		}
	}
	if len(out.Changes) == 0 {
		b.WriteString(" No library skill is tied to this id, so no levels changed.")
	} else {
		parts := make([]string, 0, len(out.Changes))
		for _, c := range out.Changes {
			p := fmt.Sprintf("%s %d->%d", c.Skill, c.From, c.To)
			if c.Reason != "" {
				p += " (" + c.Reason + ")"
			}
			parts = append(parts, p)
		}
		b.WriteString(" Skills: " + strings.Join(parts, ", ") + ".")
	}
	if out.XP > 0 {
		fmt.Fprintf(&b, " +%d XP, %d today.", out.XP, out.XPToday)
	}
	if out.UnitDone {
		b.WriteString(" Unit finished.")
	}
	if out.GoalMet {
		b.WriteString(" Daily goal reached.")
	}
	if out.NextPart != nil {
		b.WriteString(" Next: " + nextLine(out.NextPart) + ".")
	}
	return textResult(b.String()), out, nil
}

// checkPart rejects a part that the lesson does not have, before anything is
// stored. Unknown lesson ids are left to learn.Record.
func checkPart(lib *content.Library, in RecordIn) error {
	if in.Part == "" || lib == nil {
		return nil
	}
	l := lib.Lessons[strings.TrimSpace(in.LessonID)]
	if l == nil {
		if strings.Contains(in.LessonID, ":") {
			return errors.New("part only works with a plain lesson id")
		}
		return nil
	}
	if l.Part(in.Part) == nil {
		ids := make([]string, 0, len(l.Parts))
		for _, p := range l.Parts {
			ids = append(ids, p.ID)
		}
		return fmt.Errorf("lesson %s has no part %q; parts: %s", l.ID, in.Part, strings.Join(ids, ", "))
	}
	return nil
}

// partFor is the part of the map that a passed result finishes, or "": a
// teach-back or quiz about one see/learn part, the whole-lesson quiz, the lab,
// or a mock about the interview part.
func partFor(l *content.Lesson, kind, part string) string {
	k := part
	if p := l.Part(part); p != nil {
		k = p.Kind
	}
	switch {
	case kind == learn.KindLab && l.Lab != nil:
		return content.PartDo
	case (k == content.PartSee || k == content.PartLearn) && (kind == learn.KindTeachCheck || kind == learn.KindQuiz):
		return part
	case kind == learn.KindQuiz && (k == "" || k == content.PartQuiz):
		return content.PartQuiz
	case kind == learn.KindMock && k == content.PartInterview:
		return content.PartInterview
	}
	return ""
}

// reward pays XP and marks the part for a passed result, and fills the game
// fields of out. Paying is idempotent, so a retry after a failure repairs it.
func (t *tools) reward(ctx context.Context, lib *content.Library, in RecordIn, oc learn.Outcome, out *RecordOut) error {
	if lib != nil && oc.LessonID != "" && oc.Passed && (oc.TargetKind == learn.TargetLesson || oc.Kind == learn.KindLab) {
		l := lib.Lessons[oc.LessonID]
		ok, err := t.sameResult(ctx, in, oc)
		if err != nil {
			return err
		}
		if part := partFor(l, oc.Kind, in.Part); part != "" && ok {
			r, err := t.d.Game.Credit(ctx, t.user.ID, l, part)
			if err != nil {
				return err
			}
			out.XP, out.GoalMet, out.UnitDone, out.PartDone = r.XP, r.GoalJustMet, r.UnitDone, part
		}
	}
	sn, err := t.d.Game.Snapshot(ctx, t.user.ID)
	if err != nil {
		return err
	}
	out.XPToday, out.Streak, out.NextPart = sn.XPToday, sn.Streak, sn.NextPart
	return nil
}

// sameResult: a new result, or a true retry of a stored one. A client_key that
// was used before for another result is a duplicate that must not pay.
func (t *tools) sameResult(ctx context.Context, in RecordIn, oc learn.Outcome) (bool, error) {
	key := strings.TrimSpace(in.ClientKey)
	if !oc.Duplicate || key == "" {
		return true, nil
	}
	evs, err := t.d.Store.ListEvents(ctx, t.user.ID, "[client_key="+key+"]", 20)
	if err != nil {
		return false, err
	}
	for _, e := range evs {
		if e.Kind == store.EventResult && e.LessonID == oc.LessonID && strings.HasPrefix(e.Body, oc.Kind) &&
			e.Score != nil && int(*e.Score*100+0.5) == oc.Score {
			return true, nil
		}
	}
	return false, nil
}

// ---------------------------------------------------------------- leave_message

type MessageIn struct {
	Message  string `json:"message" jsonschema:"plain text, at most 280 characters"`
	LessonID string `json:"lesson_id,omitempty" jsonschema:"optional: the lesson the note is about"`
}

type MessageOut struct {
	Saved bool `json:"saved"`
}

func (t *tools) leaveMessage(ctx context.Context, _ *mcp.CallToolRequest, in MessageIn) (*mcp.CallToolResult, MessageOut, error) {
	var out MessageOut
	if id := strings.TrimSpace(in.LessonID); id != "" {
		lib, err := t.libFor(ctx)
		if err != nil {
			return nil, out, err
		}
		if lib.Lessons[id] == nil {
			return nil, out, unknownLesson(lib, id)
		}
	}
	if err := t.d.Game.LeaveMessage(ctx, t.user.ID, in.Message, in.LessonID); err != nil {
		return nil, out, gameErr("saving the note", err)
	}
	out.Saved = true
	return textResult("Saved. The learner sees the note on their home page."), out, nil
}

// gameErr passes messages meant for the caller and wraps everything else.
func gameErr(what string, err error) error {
	var bad *game.InvalidError
	if errors.As(err, &bad) {
		return bad
	}
	return internal(what, err)
}

// ---------------------------------------------------------------- set_goal

type GoalIn struct {
	DailyXP int    `json:"daily_xp,omitempty" jsonschema:"10, 20, 30 or 50"`
	Path    string `json:"path,omitempty" jsonschema:"placement, backend or devops"`
}

type GoalOut struct {
	DailyXP  int            `json:"daily_xp"`
	Path     string         `json:"path"`
	NextPart *game.NextPart `json:"next_part,omitempty"`
}

func (t *tools) setGoal(ctx context.Context, _ *mcp.CallToolRequest, in GoalIn) (*mcp.CallToolResult, GoalOut, error) {
	var out GoalOut
	in.Path = strings.ToLower(strings.TrimSpace(in.Path))
	if in.DailyXP == 0 && in.Path == "" {
		return nil, out, errors.New("give daily_xp, path or both")
	}
	p, err := t.d.Game.Prefs(ctx, t.user.ID)
	if err != nil {
		return nil, out, internal("reading the goal", err)
	}
	if in.DailyXP != 0 {
		p.DailyXP = in.DailyXP
	}
	if in.Path != "" {
		p.PathID = in.Path
	}
	if err := t.d.Game.SavePrefs(ctx, t.user.ID, p); err != nil {
		return nil, out, gameErr("saving the goal", err)
	}
	sn, err := t.d.Game.Snapshot(ctx, t.user.ID)
	if err != nil {
		return nil, out, internal("reading the next part", err)
	}
	out = GoalOut{DailyXP: sn.DailyGoal, Path: sn.Path, NextPart: sn.NextPart}
	text := fmt.Sprintf("Goal: %d XP a day on the path %s.", out.DailyXP, out.Path)
	if out.NextPart != nil {
		text += " Next: " + nextLine(out.NextPart) + "."
	}
	return textResult(text), out, nil
}

// ---------------------------------------------------------------- get_lesson

type LessonIn struct {
	ID string `json:"id" jsonschema:"lesson id, e.g. linux-permissions"`
}

type SectionOut struct {
	Key      string `json:"key" jsonschema:"why, picture, learn, do, check, interview, or a slug of the heading"`
	Heading  string `json:"heading"`
	Markdown string `json:"markdown"`
}

type DiagramOut struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Source string `json:"source"`
}

type QuizQOut struct {
	Index   int      `json:"index"`
	Type    string   `json:"type" jsonschema:"mcq, short or order"`
	Q       string   `json:"q"`
	Options []string `json:"options,omitempty"`
}

type InterviewQOut struct {
	Question  string   `json:"question"`
	Mode      string   `json:"mode" jsonschema:"no-ai or ai-pair"`
	FollowUps []string `json:"follow_ups,omitempty"`
	Answer    string   `json:"answer,omitempty" jsonschema:"model answer as plain text; only when answers_hidden is false"`
}

type PartOut struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Minutes  int    `json:"minutes"`
	Optional bool   `json:"optional,omitempty"`
}

type LessonOut struct {
	ID             string          `json:"id"`
	Title          string          `json:"title"`
	Track          string          `json:"track"`
	Level          int             `json:"level"`
	Minutes        int             `json:"minutes"`
	Prerequisites  []string        `json:"prerequisites"`
	Skills         []string        `json:"skills"`
	InterviewModes []string        `json:"interview_modes"`
	Parts          []PartOut       `json:"parts" jsonschema:"the lesson in small steps, in order; teach one at a time"`
	Body           string          `json:"body" jsonschema:"raw lesson.md body (markdown, no frontmatter)"`
	Sections       []SectionOut    `json:"sections"`
	Diagrams       []DiagramOut    `json:"diagrams"`
	Lab            *content.Lab    `json:"lab,omitempty"`
	Quiz           []QuizQOut      `json:"quiz" jsonschema:"questions only; answers and explanations are never returned"`
	Interview      []InterviewQOut `json:"interview"`
	AnswersHidden  bool            `json:"answers_hidden"`
	AnswersNote    string          `json:"answers_note"`
}

func (t *tools) getLesson(ctx context.Context, _ *mcp.CallToolRequest, in LessonIn) (*mcp.CallToolResult, LessonOut, error) {
	var out LessonOut
	lib, err := t.libFor(ctx)
	if err != nil {
		return nil, out, err
	}
	id := strings.TrimSpace(in.ID)
	l := lib.Lessons[id]
	if l == nil {
		return nil, out, unknownLesson(lib, id)
	}
	out = LessonOut{
		ID: l.ID, Title: l.Title, Track: l.Track, Level: l.Level, Minutes: l.Minutes,
		Prerequisites:  nonNil(l.Prerequisites),
		Skills:         nonNil(l.Skills),
		InterviewModes: nonNil(l.InterviewModes),
		Parts:          []PartOut{},
		Body:           l.Body,
		Sections:       splitSections(l.Body),
		Diagrams:       []DiagramOut{},
		Lab:            l.Lab,
		Quiz:           []QuizQOut{},
		Interview:      []InterviewQOut{},
	}
	for _, p := range l.Parts {
		out.Parts = append(out.Parts, PartOut{ID: p.ID, Title: p.Title, Minutes: p.Minutes, Optional: p.Optional})
	}
	for _, d := range l.Diagrams {
		out.Diagrams = append(out.Diagrams, DiagramOut{Name: d.Name, File: d.File, Source: d.Source})
	}
	if l.Quiz != nil {
		for i, q := range l.Quiz.Questions {
			out.Quiz = append(out.Quiz, QuizQOut{Index: i, Type: q.Type, Q: q.Q, Options: q.Options})
		}
	}

	// Model answers only once the learner can explain every skill of the lesson.
	show, low, err := t.canSeeAnswers(ctx, l)
	if err != nil {
		return nil, out, err
	}
	out.AnswersHidden = !show
	switch {
	case len(l.Interview) == 0:
		out.AnswersNote = "This lesson has no interview questions."
	case show:
		out.AnswersNote = "Model answers included: the learner is at level 2 (can explain) or above on every skill of this lesson."
	default:
		out.AnswersNote = fmt.Sprintf("Model answers hidden until the learner reaches level 2 (can explain) on every skill of this lesson; below that: %s. Pass the quiz (>= 70) or a teach-back (teach-check >= 70) to unlock.", strings.Join(low, ", "))
	}
	for _, q := range l.Interview {
		iq := InterviewQOut{Question: q.Question, Mode: q.Mode, FollowUps: q.FollowUps}
		if show {
			iq.Answer = htmlToText(string(q.Answer))
		}
		out.Interview = append(out.Interview, iq)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# %s (%s)\ntrack=%s level=%d minutes=%d skills=[%s] prerequisites=[%s]\n\n%s",
		l.Title, l.ID, l.Track, l.Level, l.Minutes, strings.Join(l.Skills, ", "), strings.Join(l.Prerequisites, ", "), strings.TrimSpace(l.Body))
	if len(out.Parts) > 0 {
		b.WriteString("\n\nParts:")
		for _, p := range out.Parts {
			fmt.Fprintf(&b, "\n- %s: %s", p.ID, p.Title)
		}
	}
	if l.Lab != nil {
		fmt.Fprintf(&b, "\n\nLab %s (%s, env %s): %d steps", l.Lab.ID, l.Lab.Kind, l.Lab.Env, len(l.Lab.Steps))
	}
	if len(out.Quiz) > 0 {
		fmt.Fprintf(&b, "\nQuiz: %d questions (answers not shown)", len(out.Quiz))
	}
	if len(out.Interview) > 0 {
		fmt.Fprintf(&b, "\nInterview: %d questions. %s", len(out.Interview), out.AnswersNote)
	}
	return textResult(b.String()), out, nil
}

// canSeeAnswers reports whether every lesson skill is >= can-explain, and the
// skills that are below.
func (t *tools) canSeeAnswers(ctx context.Context, l *content.Lesson) (bool, []string, error) {
	if len(l.Skills) == 0 {
		return true, nil, nil
	}
	skills, err := t.d.Store.ListSkills(ctx, t.user.ID)
	if err != nil {
		return false, nil, internal("reading skills", err)
	}
	lvl := map[string]int{}
	for _, s := range skills {
		lvl[s.SkillID] = learn.EffectiveLevel(s)
	}
	var low []string
	for _, sk := range l.Skills {
		if lvl[sk] < store.SkillCanExplain {
			low = append(low, fmt.Sprintf("%s=%d", sk, lvl[sk]))
		}
	}
	return len(low) == 0, low, nil
}

// ---------------------------------------------------------------- search_lessons

type SearchIn struct {
	Q     string `json:"q" jsonschema:"words to search for in lesson id, title, skills and body"`
	Track string `json:"track,omitempty" jsonschema:"only lessons of this track id"`
	Limit int    `json:"limit,omitempty" jsonschema:"max results (default 10, max 50)"`
}

type SearchHit struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Track   string  `json:"track"`
	Level   int     `json:"level"`
	Minutes int     `json:"minutes"`
	Snippet string  `json:"snippet"`
	Score   float64 `json:"score"`
}

type SearchOut struct {
	Q     string      `json:"q"`
	Track string      `json:"track,omitempty"`
	Total int         `json:"total" jsonschema:"matches before the limit"`
	Hits  []SearchHit `json:"hits"`
}

func (t *tools) searchLessons(ctx context.Context, _ *mcp.CallToolRequest, in SearchIn) (*mcp.CallToolResult, SearchOut, error) {
	out := SearchOut{Q: strings.TrimSpace(in.Q), Track: strings.TrimSpace(in.Track), Hits: []SearchHit{}}
	if out.Q == "" {
		return nil, out, errors.New("q must not be empty")
	}
	lib, err := t.libFor(ctx)
	if err != nil {
		return nil, out, err
	}
	if out.Track != "" && !hasTrack(lib, out.Track) {
		ids := make([]string, 0, len(lib.Tracks))
		for _, tr := range lib.Tracks {
			ids = append(ids, tr.ID)
		}
		return nil, out, fmt.Errorf("unknown track %q; tracks: %s", out.Track, strings.Join(ids, ", "))
	}
	limit := in.Limit
	if limit <= 0 {
		limit = searchDefault
	}
	if limit > searchMax {
		limit = searchMax
	}
	hits := searchLib(lib, out.Q, out.Track)
	out.Total = len(hits)
	if len(hits) > limit {
		hits = hits[:limit]
	}
	out.Hits = append(out.Hits, hits...)

	var b strings.Builder
	fmt.Fprintf(&b, "%d lessons match %q", out.Total, out.Q)
	if out.Track != "" {
		fmt.Fprintf(&b, " in track %s", out.Track)
	}
	if out.Total > len(out.Hits) {
		fmt.Fprintf(&b, " (showing %d)", len(out.Hits))
	}
	for _, h := range out.Hits {
		fmt.Fprintf(&b, "\n- %s: %s [%s, level %d, %d min] %s", h.ID, h.Title, h.Track, h.Level, h.Minutes, h.Snippet)
	}
	return textResult(b.String()), out, nil
}

func hasTrack(lib *content.Library, id string) bool {
	for _, tr := range lib.Tracks {
		if tr.ID == id {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- propose_change

// proposalKinds: the harness spec's kinds, plus interview (older clients).
// ui and feature content is plain text (problem / change / acceptance test).
var proposalKinds = []string{"lesson", "fix", "lab", "quiz", "diagram", "ui", "feature", "interview"}

type ProposeIn struct {
	Kind          string `json:"kind" jsonschema:"lesson, fix, lab, quiz, diagram, ui or feature (interview also accepted)"`
	Target        string `json:"target" jsonschema:"lesson id or repo path the change is about"`
	DiffOrContent string `json:"diff_or_content" jsonschema:"unified diff or full new content (max 200 KiB); for ui and feature plain text: problem, change, acceptance test"`
	Reason        string `json:"reason" jsonschema:"why: what the learner hit and how this helps"`
}

type ProposeOut struct {
	ID        int64  `json:"id"`
	Status    string `json:"status"`
	ReviewURL string `json:"review_url"`
	Message   string `json:"message"`
}

func (t *tools) proposeChange(ctx context.Context, _ *mcp.CallToolRequest, in ProposeIn) (*mcp.CallToolResult, ProposeOut, error) {
	var out ProposeOut
	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	target := strings.TrimSpace(in.Target)
	reason := strings.TrimSpace(in.Reason)
	switch {
	case !contains(proposalKinds, kind):
		return nil, out, fmt.Errorf("kind must be one of %s, got %q", strings.Join(proposalKinds, ", "), in.Kind)
	case target == "":
		return nil, out, errors.New("target must not be empty (lesson id or path)")
	case len(target) > maxTarget:
		return nil, out, fmt.Errorf("target too long (max %d bytes)", maxTarget)
	case strings.TrimSpace(in.DiffOrContent) == "":
		return nil, out, errors.New("diff_or_content must not be empty")
	case len(in.DiffOrContent) > maxProposal:
		return nil, out, fmt.Errorf("diff_or_content is %d bytes; the limit is %d (200 KiB). Split it into smaller proposals", len(in.DiffOrContent), maxProposal)
	case reason == "":
		return nil, out, errors.New("reason must not be empty")
	case len(reason) > maxReason:
		return nil, out, fmt.Errorf("reason too long (max %d bytes)", maxReason)
	}
	now := t.now()
	p := &store.Proposal{
		UserID: t.user.ID, Kind: kind, Target: target, Content: in.DiffOrContent, Reason: reason,
		Status: store.ProposalOpen, CreatedAt: now,
	}
	if err := t.d.Store.AddProposal(ctx, p); err != nil {
		return nil, out, internal("saving proposal", err)
	}
	uid := t.user.ID
	who := t.user.Name
	if who == "" {
		who = t.user.Email
	}
	if err := t.d.Store.AddChangelog(ctx, &store.ChangelogEntry{
		UserID: &uid, Kind: "proposal", CreatedAt: now,
		Summary: fmt.Sprintf("%s proposed a %s change to %s: %s", who, kind, target, oneLine(reason, 140)),
		Ref:     fmt.Sprintf("proposal:%d", p.ID),
	}); err != nil {
		return nil, out, internal("writing changelog", err)
	}
	out = ProposeOut{
		ID: p.ID, Status: string(store.ProposalOpen), ReviewURL: reviewPath,
		Message: fmt.Sprintf("Proposal #%d (%s for %s) is queued. The owner reviews it on the website at %s; nothing has been applied.", p.ID, kind, target, reviewPath),
	}
	return textResult(out.Message), out, nil
}

// ---------------------------------------------------------------- helpers

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func unknownLesson(lib *content.Library, id string) error {
	if id == "" {
		return errors.New("lesson id must not be empty; use search_lessons to find one")
	}
	sug := closeIDs(lib, id, didYouMeanCount)
	if len(sug) == 0 {
		return fmt.Errorf("unknown lesson id %q; use search_lessons to find one", id)
	}
	return fmt.Errorf("unknown lesson id %q; did you mean: %s?", id, strings.Join(sug, ", "))
}
