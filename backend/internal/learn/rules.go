package learn

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// Level rules (docs/harness/DESIGN.md section 2.2; the same table is in the
// learner kit's TUTOR.md). Scores are 0-100.
//
//	to 1 seen            lesson viewed on the website, or taught (any teach-check),
//	                     or any passing check (free: does not use the session raise)
//	to 2 can explain     from 1: teach-check or quiz >= 70
//	to 3 can implement   from 2: lab passed by its checker with <= 1 hint
//	                     (notes "passed=p/t; hints=h" when the kit sends them,
//	                     else score >= 85; website lab runs: the checker's passed flag)
//	to 4 interview-ready from 3: No-AI mock or drill >= 67 (rubric overall >= 3/4,
//	                     score = round((overall-1)/3*100)), at least 7 days after the
//	                     skill reached 3. Notes that say "ai-pair" never raise to 4.
//	down 1 (floor 1)     a mock or drill < 33 (rubric overall < 2: a question at 1/4),
//	                     or a failed recheck: quiz/teach-check < 70 or lab < 50 on a
//	                     skill at level >= 2 whose last change or last pass was at
//	                     least 3 days ago.
//
// Never more than one raise above level 1 per skill per session (except 0 -> 1).
// The server has no session concept, so a session is SessionWindow: a raise to
// level >= 2 blocks further raises of that skill for SessionWindow. At most one
// down per skill per SessionWindow too.
const (
	PassExplain    = 70 // quiz / teach-check
	PassLabScore   = 85 // lab score when the notes carry no step/hint counts
	PassMock       = 67 // mock / drill: rubric overall >= 3.0 of 4
	FailMock       = 33 // mock / drill below this: down 1
	FailLabRecheck = 50

	SessionWindow = 6 * time.Hour
	RecheckAfter  = 3 * 24 * time.Hour
	Level4Wait    = 7 * 24 * time.Hour
)

// PassScore is the old 0..1 quiz pass mark, kept for callers that still read
// it; it now equals PassExplain/100.
const PassScore = float64(PassExplain) / 100

// Result kinds accepted by Record.
const (
	KindTeachCheck = "teach-check"
	KindQuiz       = "quiz"
	KindLab        = "lab"
	KindMock       = "mock"
	KindDrill      = "drill"
	KindOther      = "other" // legacy: records, only marks skills seen
	kindView       = "view"  // website lesson view (internal)
)

// Kinds are the result kinds of the harness spec, in display order.
var Kinds = []string{KindTeachCheck, KindQuiz, KindLab, KindMock, KindDrill}

// kindAliases maps old record_result kinds to the current ones.
var kindAliases = map[string]string{
	"interview": KindMock,
	"explain":   KindTeachCheck,
	"teach":     KindTeachCheck,
	"teachback": KindTeachCheck,
	"other":     KindOther,
}

// NormalizeKind lower-cases k and maps old aliases (interview -> mock,
// explain -> teach-check, other stays other). ok is false for unknown kinds.
func NormalizeKind(k string) (string, bool) {
	k = strings.ToLower(strings.TrimSpace(k))
	for _, x := range Kinds {
		if k == x {
			return k, true
		}
	}
	if a, ok := kindAliases[k]; ok {
		return a, true
	}
	return "", false
}

// NormalizeScore turns a record_result score into an integer 0-100.
//
// Rule: the harness sends integers 0-100. A value strictly between 0 and 1
// that is not a whole number (0.8, 0.55) is an old-style fraction and is
// multiplied by 100. Every other value, including exactly 0 and 1, is already
// a percentage (1 means 1%, not 100%). Values are rounded to the nearest
// integer; anything outside 0-100 is an error.
func NormalizeScore(v float64) (int, error) {
	if v != v { // NaN
		return 0, invalidf("score must be a number from 0 to 100")
	}
	if v > 0 && v < 1 {
		v *= 100
	}
	if v < 0 || v > 100 {
		return 0, invalidf("score must be from 0 to 100 (a 0..1 fraction like 0.8 is also accepted), got %v", v)
	}
	return int(v + 0.5), nil
}

// check is one piece of evidence about a skill.
type check struct {
	kind    string
	score   int
	labPass bool // lab: passed by its checker with <= 1 hint
	aiPair  bool // mock/drill run in AI-pair mode: never raises to 4
}

func (c check) passed() bool {
	switch c.kind {
	case kindView:
		return true
	case KindTeachCheck, KindQuiz:
		return c.score >= PassExplain
	case KindLab:
		return c.labPass
	case KindMock, KindDrill:
		return c.score >= PassMock
	}
	return false
}

var (
	reLabSteps = regexp.MustCompile(`(?i)\bpassed\s*=\s*(\d+)\s*/\s*(\d+)`)
	reLabHints = regexp.MustCompile(`(?i)\bhints\s*=\s*(\d+)`)
)

// labPassFromNotes applies "lab passed by its checker with <= 1 hint" to a
// record_result call: the kit's notes carry "passed=p/t; hints=h"; without
// them the score formula (100*p/t - 15*hints) needs >= 85.
func labPassFromNotes(score int, notes string) bool {
	full := score >= PassLabScore
	if m := reLabSteps.FindStringSubmatch(notes); m != nil {
		p, _ := strconv.Atoi(m[1])
		t, _ := strconv.Atoi(m[2])
		full = t > 0 && p == t
		if h := reLabHints.FindStringSubmatch(notes); h != nil {
			n, _ := strconv.Atoi(h[1])
			return full && n <= 1
		}
		return full && score >= PassLabScore
	}
	if h := reLabHints.FindStringSubmatch(notes); h != nil {
		n, _ := strconv.Atoi(h[1])
		return full && n <= 1
	}
	return full
}

func isAIPair(notes string) bool {
	n := strings.ToLower(notes)
	return strings.Contains(n, "ai-pair") || strings.Contains(n, "ai pair")
}

// ---------------------------------------------------------------- evidence history

// Evidence written by this package starts with a marker
//
//	L<from>-><to> <pass|fail> ...
//
// so levels can be recomputed from the evidence list alone (the store only
// raises levels; a down is stored as evidence with to < from).
var reMarker = regexp.MustCompile(`^L([0-4])->([0-4]) (pass|fail)\b`)

type marker struct {
	from, to int
	pass     bool
}

func parseMarker(note string) (marker, bool) {
	m := reMarker.FindStringSubmatch(note)
	if m == nil {
		return marker{}, false
	}
	return marker{from: int(m[1][0] - '0'), to: int(m[2][0] - '0'), pass: m[3] == "pass"}, true
}

func markerNote(from, to int, pass bool, score int, withScore bool, notes string) string {
	res := "fail"
	if pass {
		res = "pass"
	}
	s := fmt.Sprintf("L%d->%d %s", from, to, res)
	if withScore {
		s += fmt.Sprintf(" score=%d", score)
	}
	if notes = strings.TrimSpace(notes); notes != "" {
		s += " | " + oneLine(notes, 200)
	}
	return s
}

// history is what the rules need to know about one skill.
type history struct {
	level      int       // effective level
	lastRaise2 time.Time // last raise to a level >= 2
	reached3   time.Time // when the skill last went 2 -> 3 (zero = unknown)
	lastActive time.Time // last level change or last passed check
	lastDown   time.Time
	count      int
	updated    time.Time // newest evidence time (else the row's UpdatedAt)
}

// historyOf replays a skill's evidence (oldest first). Evidence without a
// marker (written before these rules) counts as a pass at its time; such a
// skill keeps its stored level until marked evidence exists.
func historyOf(sk *store.Skill) history {
	var h history
	if sk == nil {
		return h
	}
	h.level = sk.Level
	h.count = len(sk.Evidence)
	marked := false
	for _, e := range sk.Evidence {
		if e.At.After(h.updated) {
			h.updated = e.At
		}
		m, ok := parseMarker(e.Note)
		if !ok {
			if e.At.After(h.lastActive) {
				h.lastActive = e.At
			}
			continue
		}
		marked = true
		h.level = m.to
		if m.to != m.from || m.pass {
			if e.At.After(h.lastActive) {
				h.lastActive = e.At
			}
		}
		if m.to > m.from && m.to >= 2 && e.At.After(h.lastRaise2) {
			h.lastRaise2 = e.At
		}
		if m.from < 3 && m.to >= 3 {
			h.reached3 = e.At
		}
		if m.to < m.from && e.At.After(h.lastDown) {
			h.lastDown = e.At
		}
	}
	if !marked {
		h.level = sk.Level
	}
	if h.updated.IsZero() {
		h.updated = sk.UpdatedAt
	}
	if h.reached3.IsZero() && h.level >= 3 {
		// Reached 3 before markers existed: date it by the newest legacy evidence.
		h.reached3 = h.lastActive
	}
	return h
}

// EffectiveLevel is the skill's level under the rules: the newest marked
// evidence, or the stored level for skills without marked evidence.
func EffectiveLevel(sk store.Skill) int { return historyOf(&sk).level }

// decide returns the new level for a skill with history h after check c at now.
func decide(h history, c check, now time.Time) (int, string) {
	lvl := h.level
	pass := c.passed()

	// Downs.
	if lvl >= 2 && c.kind != kindView && c.kind != KindOther {
		failMock := (c.kind == KindMock || c.kind == KindDrill) && c.score < FailMock
		recheck := !h.lastActive.IsZero() && now.Sub(h.lastActive) >= RecheckAfter
		failRecheck := false
		switch c.kind {
		case KindQuiz, KindTeachCheck:
			failRecheck = recheck && c.score < PassExplain
		case KindLab:
			failRecheck = recheck && !c.labPass && c.score < FailLabRecheck
		}
		if (failMock || failRecheck) && (h.lastDown.IsZero() || now.Sub(h.lastDown) >= SessionWindow) {
			if failMock {
				return lvl - 1, "failed mock/drill"
			}
			return lvl - 1, "failed recheck"
		}
	}

	why := ""
	// 0 -> 1 is free.
	if lvl == 0 && (pass || c.kind == KindTeachCheck || c.kind == KindOther) {
		lvl, why = 1, "seen"
	}
	if c.kind == kindView || c.kind == KindOther {
		return lvl, why
	}
	to, reason := lvl, ""
	switch lvl {
	case 1:
		if (c.kind == KindQuiz || c.kind == KindTeachCheck) && c.score >= PassExplain {
			to, reason = 2, "can explain"
		}
	case 2:
		if c.kind == KindLab && c.labPass {
			to, reason = 3, "can implement"
		}
	case 3:
		if (c.kind == KindMock || c.kind == KindDrill) && c.score >= PassMock {
			switch {
			case c.aiPair:
				return lvl, "ai-pair never raises to 4"
			case h.reached3.IsZero() || now.Sub(h.reached3) < Level4Wait:
				return lvl, "level 4 needs 7 days at level 3"
			default:
				to, reason = 4, "interview-ready"
			}
		}
	}
	if to == lvl {
		return lvl, why
	}
	if !h.lastRaise2.IsZero() && now.Sub(h.lastRaise2) < SessionWindow {
		return lvl, "one raise per session; check again in a later session"
	}
	return to, reason
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max]) + "..."
	}
	return s
}
