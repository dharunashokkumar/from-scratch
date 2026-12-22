package content

import "html/template"

// Bite-size view of a lesson (docs/requests/platform-v2.md, sections 2 to 4).
// The loader fills Lesson.Parts and Library.Paths.

// Part kinds. Part ids are "see", "learn-1".."learn-n", "do", "quiz", "interview".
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
}

// Exercise is one practice.yaml entry, or a quiz question in the same shape.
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
func (lib *Library) Exercise(id string) (*Exercise, *Lesson) { return nil, nil }

// CheckExercise scores one raw answer. raw: mcq/fill/output = option index;
// truefalse = "true"/"false"; order = "2,0,1"; match = for each left item in
// order, the index of the chosen right item in Pairs, "0,2,1"; short = text.
// want is the right answer as readable text.
func CheckExercise(e *Exercise, raw string) (ok bool, want string) { return false, "" }
