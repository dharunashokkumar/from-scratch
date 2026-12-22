package content

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Bite-size view of a lesson (docs/requests/platform-v2.md, sections 2 to 4).
// The loader fills Lesson.Parts and Library.Paths.

// Part kinds. Part ids are "see", "see-2".. (the step-by-step trace, when
// the first part would be too long), "learn-1".."learn-n", "do", "quiz", "interview".
const (
	PartSee       = "see"
	PartLearn     = "learn"
	PartDo        = "do"
	PartQuiz      = "quiz"
	PartInterview = "interview"
)

// Part is one 2 to 6 minute node on the map.
type Part struct {
	ID       string
	Kind     string
	Title    string // from the lesson text, e.g. "The kernel and its four jobs"
	Minutes  int
	Optional bool // do, interview: never block the path
	Cards    []Card
}

// Card kinds.
const (
	CardRead      = "read"
	CardExercise  = "exercise"
	CardQuiz      = "quiz"
	CardInterview = "interview"
	CardLab       = "lab"
)

// Card is one screen. Exactly one of HTML, Exercise, Interview is set
// (CardQuiz uses Exercise too, built from quiz.yaml; CardLab uses Lesson.Lab).
type Card struct {
	Kind      string
	Title     string
	HTML      template.HTML
	Exercise  *Exercise
	Interview *InterviewQ
	More      bool // goes on from the card before it, same title

	head  string // heading text cut out of the body, as written
	words int
	units int // blocks that may not be separated count as one
	chunk int // 1-based ### chunk of "## Learn"
}

// Exercise is one practice.yaml entry, or a quiz question in the same shape.
//
// Answer and Explain are secret until the learner has answered, and so is the
// order of Pairs (left i belongs to right i) and After: never send them to
// the browser with the question.
type Exercise struct {
	ID      string      `yaml:"-"` // stable: "<lesson-id>/x-<hash of type+q>" or "<lesson-id>/q-<index>"
	After   string      `yaml:"after"`
	Type    string      `yaml:"type"` // mcq|truefalse|fill|order|match|output|short
	Q       string      `yaml:"q"`
	Code    string      `yaml:"code"`
	Options []string    `yaml:"options"`
	Pairs   [][2]string `yaml:"pairs"`
	Answer  any         `yaml:"answer"`
	Explain string      `yaml:"explain"`
}

// Path is one goal from content/paths.yaml.
type Path struct {
	ID       string        `yaml:"id"`
	Title    string        `yaml:"title"`
	Summary  string        `yaml:"summary"`
	Sections []PathSection `yaml:"sections"`
}

// PathSection is a titled group of tracks.
type PathSection struct {
	Title    string   `yaml:"title"`
	TrackIDs []string `yaml:"tracks"`
	Tracks   []*Track `yaml:"-"` // resolved by the loader; unknown ids are a problem
}

// Part returns the part with this id, or nil.
func (l *Lesson) Part(id string) *Part {
	for i := range l.Parts {
		if l.Parts[i].ID == id {
			return &l.Parts[i]
		}
	}
	return nil
}

// Path returns the path with this id, or nil.
func (lib *Library) Path(id string) *Path {
	for _, p := range lib.Paths {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// Exercise finds an exercise by id anywhere in the library, or nil.
func (lib *Library) Exercise(id string) (*Exercise, *Lesson) {
	lid, _, ok := strings.Cut(id, "/")
	if !ok {
		return nil, nil
	}
	l := lib.Lesson(lid)
	if l == nil {
		return nil, nil
	}
	for i := range l.Parts {
		for j := range l.Parts[i].Cards {
			if e := l.Parts[i].Cards[j].Exercise; e != nil && e.ID == id {
				return e, l
			}
		}
	}
	return nil, nil
}

// CheckExercise scores one raw answer. raw: mcq/fill/output = option index;
// truefalse = "true"/"false"; order = "2,0,1"; match = for each left item in
// order, the index of the chosen right item in Pairs, "0,2,1"; short = text.
// want is the right answer as readable text.
func CheckExercise(e *Exercise, raw string) (ok bool, want string) {
	raw = strings.TrimSpace(raw)
	switch e.Type {
	case ExTrueFalse:
		b, _ := e.Answer.(bool)
		want = "False"
		if b {
			want = "True"
		}
		return strings.EqualFold(raw, want), want
	case ExMatch:
		pairs := make([]string, len(e.Pairs))
		for i, p := range e.Pairs {
			pairs[i] = p[0] + " = " + p[1]
		}
		want = strings.Join(pairs, "; ")
		got, valid := parseIntList(raw)
		if !valid || len(got) != len(e.Pairs) {
			return false, want
		}
		for i, g := range got {
			if g != i {
				return false, want
			}
		}
		return true, want
	case ExFill, ExOutput:
		return scoreOne(&Question{Type: QuizMCQ, Options: e.Options, Answer: e.Answer}, raw)
	}
	return scoreOne(&Question{Type: e.Type, Options: e.Options, Answer: e.Answer}, raw)
}

// Exercise types beside the quiz types mcq, order and short.
const (
	ExTrueFalse = "truefalse"
	ExFill      = "fill"
	ExMatch     = "match"
	ExOutput    = "output"
)

// ---------------------------------------------------------------- building

// Part sizes in words of reading.
const (
	partMin  = 350 // a part may end at the next heading from here on
	partMax  = 600 // and does not grow past this, unless one card does
	partTiny = 150 // a shorter last part joins the one before it
	seeMax   = 700
)

const wordsPerMinute = 130 // slow, careful reading

// buildParts fills l.Parts from the sections, lab, quiz and practice exercises.
func buildParts(l *Lesson, practice []Exercise) {
	dm := make(map[string]*Diagram, len(l.Diagrams))
	for i := range l.Diagrams {
		dm[l.Diagrams[i].File] = &l.Diagrams[i]
	}
	li := newLessonIDs()
	doc := func(key string) *mdDoc { return parseSection(l.source[key], dm, li) }

	whyDoc, picDoc, simplyDoc, learnDoc := doc("why"), doc("picture"), doc("simply"), doc("learn")
	see := whyDoc.cards(SectionTitles["why"], "", whyDoc.blocks())
	see = append(see, picDoc.cards("The picture", "", picDoc.blocks())...)
	explain, trace := simplyDoc.simplyCards()
	see = append(see, explain...)

	bySee := []Card{}
	byHead := map[string][]Card{}
	for i := range practice {
		e := &practice[i]
		c := Card{Kind: CardExercise, Exercise: e}
		if e.After == PartSee {
			bySee = append(bySee, c)
		} else {
			byHead[headKey(e.After)] = append(byHead[headKey(e.After)], c)
		}
	}

	l.Parts = nil
	if wordsOf(see)+wordsOf(trace) <= seeMax || len(trace) == 0 {
		l.addPart(PartSee, PartSee, "The big picture", append(append(see, trace...), bySee...))
	} else {
		l.addPart(PartSee, PartSee, "The big picture", see)
		n, from, w := 2, 0, 0
		for i, c := range trace { // two long traces are two parts
			if i > from && w+c.words > seeMax && w >= partMin {
				l.addPart(PartSee+"-"+strconv.Itoa(n), PartSee, trace[from].Title, trace[from:i:i])
				n, from, w = n+1, i, 0
			}
			w += c.words
		}
		l.addPart(PartSee+"-"+strconv.Itoa(n), PartSee, trace[from].Title, append(trace[from:len(trace):len(trace)], bySee...))
	}

	cards := learnDoc.learnCards(l.Title)
	pos, head := 0, "" // position in cards, heading of the current chunk
	for i, g := range groupCards(cards) {
		var out []Card
		for _, c := range g {
			if !c.More {
				head = c.head
			}
			out = append(out, c)
			pos++
			// exercises follow the last card of their chunk
			if pos == len(cards) || cards[pos].chunk != c.chunk {
				out = append(out, byHead[headKey(head)]...)
				delete(byHead, headKey(head))
			}
		}
		l.addPart(PartLearn+"-"+strconv.Itoa(i+1), PartLearn, partTitle(g), out)
	}

	if l.Lab != nil {
		l.addPart(PartDo, PartDo, "Try it yourself", []Card{{Kind: CardLab, Title: l.Lab.Title}})
	}
	if l.Quiz != nil {
		var qs []Card
		for i, q := range l.Quiz.Questions {
			qs = append(qs, Card{Kind: CardQuiz, Exercise: &Exercise{ID: l.ID + "/q-" + strconv.Itoa(i),
				Type: q.Type, Q: q.Q, Options: q.Options, Answer: q.Answer, Explain: q.Explain}})
		}
		l.addPart(PartQuiz, PartQuiz, "Quiz", qs)
	}
	var iq []Card
	for i := range l.Interview {
		iq = append(iq, Card{Kind: CardInterview, Interview: &l.Interview[i]})
	}
	l.addPart(PartInterview, PartInterview, "Interview questions", iq)
}

func (l *Lesson) addPart(id, kind, title string, cards []Card) {
	if len(cards) == 0 {
		return
	}
	p := Part{ID: id, Kind: kind, Title: title, Cards: cards, Optional: kind == PartDo || kind == PartInterview}
	halves := 0
	for _, c := range cards {
		switch c.Kind {
		case CardExercise, CardQuiz:
			halves++
		case CardInterview:
			halves += 3
		case CardLab:
			halves += max(10, 5*len(l.Lab.Steps))
		}
	}
	p.Minutes = max(1, (wordsOf(cards)+wordsPerMinute/2)/wordsPerMinute+(halves+1)/2)
	l.Parts = append(l.Parts, p)
}

func wordsOf(cards []Card) int {
	n := 0
	for _, c := range cards {
		n += c.words
	}
	return n
}

// groupCards puts whole chunks together up to partMax words; a chunk longer
// than that is cut between its cards.
func groupCards(cards []Card) [][]Card {
	var out [][]Card
	start, w := 0, 0
	for i, c := range cards {
		fresh := i > 0 && c.chunk != cards[i-1].chunk
		if i > start && ((fresh && w >= partMin) || (w+c.words > partMax && (fresh || w >= partMin))) {
			out = append(out, cards[start:i:i])
			start, w = i, 0
		}
		w += c.words
	}
	if start < len(cards) {
		last := cards[start:]
		if n := len(out); n > 0 && w < partTiny && wordsOf(out[n-1])+w <= partMax+partTiny {
			out[n-1] = cards[start-len(out[n-1]):]
		} else {
			out = append(out, last)
		}
	}
	return out
}

func partTitle(g []Card) string { return g[0].Title }

// ---------------------------------------------------------------- practice.yaml

type practiceFile struct {
	Exercises []Exercise `yaml:"exercises"`
}

func loadPracticeFile(root, dir string, l *Lesson) ([]Exercise, []Problem) {
	path := filepath.Join(dir, "practice.yaml")
	rp := relPath(root, path)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []Problem{{rp, SevError, err.Error()}}
	}
	return parsePractice(data, rp, l)
}

func parsePractice(data []byte, rp string, l *Lesson) ([]Exercise, []Problem) {
	var f practiceFile
	ps := decodeYAML(data, &f, rp)
	if hasError(ps) {
		return nil, ps
	}
	heads := map[string]bool{}
	for _, c := range parseSection(l.source["learn"], nil, newLessonIDs()).learnChunks() {
		heads[headKey(c.head)] = true
	}
	ids := map[string]bool{}
	for i := range f.Exercises {
		e := &f.Exercises[i]
		bad := func(format string, a ...any) {
			ps = append(ps, Problem{rp, SevError, fmt.Sprintf("exercise %d: ", i+1) + fmt.Sprintf(format, a...)})
		}
		if e.After != PartSee && !heads[headKey(e.After)] {
			bad("after %q is not a heading in Learn (or: see)", e.After)
		}
		if strings.TrimSpace(e.Q) == "" || strings.TrimSpace(e.Explain) == "" {
			bad("q and explain are required")
		}
		if msg := normaliseExercise(e); msg != "" {
			bad("%s", msg)
		}
		sum := sha256.Sum256([]byte(e.Type + "\x00" + e.Q + "\x00" + e.Code))
		e.ID = l.ID + "/x-" + hex.EncodeToString(sum[:])[:10]
		if ids[e.ID] {
			bad("same question twice")
		}
		ids[e.ID] = true
	}
	return f.Exercises, ps
}

// normaliseExercise converts Answer to bool, int or []int and returns what is
// wrong, or "".
func normaliseExercise(e *Exercise) string {
	e.Type = strings.ToLower(strings.TrimSpace(e.Type))
	n := len(e.Options)
	switch e.Type {
	case ExTrueFalse:
		if _, ok := e.Answer.(bool); !ok {
			return "answer must be true or false"
		}
	case ExMatch:
		if len(e.Pairs) < 2 {
			return "match needs at least 2 pairs"
		}
		l, r := map[string]bool{}, map[string]bool{}
		for _, p := range e.Pairs {
			if l[p[0]] || r[p[1]] || p[0] == "" || p[1] == "" {
				return "both sides of the pairs must be unique and not empty"
			}
			l[p[0]], r[p[1]] = true, true
		}
	case QuizMCQ, ExFill, ExOutput:
		i, ok := asInt(e.Answer)
		if !ok || i < 0 || i >= n || n < 2 {
			return "answer must be the index of one of at least 2 options"
		}
		e.Answer = i
		if e.Type == ExFill && !strings.Contains(e.Q, "___") {
			return "fill needs ___ in q"
		}
		if e.Type == ExOutput && strings.TrimSpace(e.Code) == "" {
			return "output needs code"
		}
	case QuizOrder:
		order, ok := asInts(e.Answer)
		seen := map[int]bool{}
		for _, i := range order {
			seen[i] = i >= 0 && i < n
		}
		if !ok || n < 2 || len(order) != n || len(seen) != n {
			return "answer must list every option index once"
		}
		for _, in := range seen {
			if !in {
				return "answer must list every option index once"
			}
		}
		e.Answer = order
	default:
		return fmt.Sprintf("unknown type %q", e.Type)
	}
	return ""
}

// ---------------------------------------------------------------- paths.yaml

// loadPaths reads content/paths.yaml. Without it the library has one path
// with every track, so the site always has something to follow.
func loadPaths(lib *Library) []Problem {
	const rp = "paths.yaml"
	var f struct {
		Paths []*Path `yaml:"paths"`
	}
	var ps []Problem
	data, err := os.ReadFile(filepath.Join(lib.Root, rp))
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		ps = append(ps, Problem{rp, SevError, err.Error()})
	default:
		ps = decodeYAML(data, &f, rp)
	}
	if hasError(ps) {
		f.Paths = nil
	}
	seen := map[string]bool{}
	for _, p := range f.Paths {
		if p == nil || p.ID == "" || p.Title == "" || seen[p.ID] {
			ps = append(ps, Problem{rp, SevError, "every path needs a unique id and a title"})
			continue
		}
		seen[p.ID] = true
		inPath := map[string]bool{}
		var secs []PathSection
		for _, s := range p.Sections {
			for _, id := range s.TrackIDs {
				t := lib.Track(id)
				if t == nil {
					ps = append(ps, Problem{rp, SevWarning, fmt.Sprintf("path %s: unknown track %q left out", p.ID, id)})
					continue
				}
				if inPath[id] {
					ps = append(ps, Problem{rp, SevWarning, fmt.Sprintf("path %s lists track %q twice", p.ID, id)})
					continue
				}
				inPath[id] = true
				s.Tracks = append(s.Tracks, t)
			}
			if len(s.Tracks) > 0 {
				secs = append(secs, s)
			}
		}
		p.Sections = secs
		if len(secs) > 0 {
			lib.Paths = append(lib.Paths, p)
		}
	}
	if len(lib.Paths) == 0 && len(lib.Tracks) > 0 {
		lib.Paths = []*Path{{ID: "all", Title: "Everything", Summary: "Every track, one after the other.",
			Sections: []PathSection{{Title: "All tracks", Tracks: lib.Tracks}}}}
	}
	return ps
}
