// Package content loads, validates and renders the lesson library in
// content/tracks/** (format defined in docs/CONTRACT.md).
//
// SKELETON (owned by platform core). The loader workstream fills in
// loader.go, validate.go, render.go, quiz.go; other packages depend only on
// the types and function signatures declared here.
package content

import (
	"html/template"
	"time"
)

// Library is the whole loaded content tree.
type Library struct {
	Root    string             // absolute path of the content/ dir
	Tracks  []*Track           // sorted by Track.ID for stable output
	Lessons map[string]*Lesson // by lesson id
	Paths   []*Path            // content/paths.yaml, in file order
}

// Track is content/tracks/<track>/track.yaml plus its lessons.
type Track struct {
	ID            string   `yaml:"id"`
	Title         string   `yaml:"title"`
	Summary       string   `yaml:"summary"`
	Order         []string `yaml:"order"`
	Prerequisites []string `yaml:"prerequisites"`
	Language      string   `yaml:"language"` // optional, e.g. cpp
	Compiler      string   `yaml:"compiler"` // optional, e.g. g++ -std=c++20

	Dir     string    `yaml:"-"`
	Lessons []*Lesson `yaml:"-"` // in Order
}

// Lesson is one content/tracks/<track>/<NN-lesson-id>/ folder.
type Lesson struct {
	ID             string   `yaml:"id"`
	Title          string   `yaml:"title"`
	Track          string   `yaml:"track"`
	Level          int      `yaml:"level"`
	Minutes        int      `yaml:"minutes"`
	Prerequisites  []string `yaml:"prerequisites"`
	Skills         []string `yaml:"skills"`
	InterviewModes []string `yaml:"interview_modes"`

	Dir  string `yaml:"-"`
	Body string `yaml:"-"` // raw markdown body without frontmatter

	// Sections: rendered HTML per contract section, keyed by canonical key:
	// "why", "picture", "learn", "do", "check", "interview".
	Sections map[string]template.HTML `yaml:"-"`
	HTML     template.HTML            `yaml:"-"` // whole body rendered

	Diagrams  []Diagram    `yaml:"-"`
	Lab       *Lab         `yaml:"-"` // nil if no lab.yaml
	Quiz      *Quiz        `yaml:"-"` // nil if no quiz.yaml
	Interview []InterviewQ `yaml:"-"`
	Parts     []Part       `yaml:"-"` // bite-size view, see parts.go

	source   map[string]string // section key -> markdown (unknown headings folded in)
	practice []Exercise        // practice.yaml
}

// Diagram is a diagram*.d2 (or *.mmd) file next to lesson.md.
type Diagram struct {
	Name   string        // "diagram" or "diagram-<name>"
	File   string        // file name, e.g. diagram.d2
	Source string        // raw source
	SVG    template.HTML // rendered SVG; empty if renderer unavailable
}

// Lab is lab.yaml.
type Lab struct {
	ID      string    `yaml:"id" json:"id"`
	Kind    string    `yaml:"kind" json:"kind"` // terminal|cpp|sql|go|design|break-fix
	Env     string    `yaml:"env" json:"env"`   // docker:ubuntu-24.04 | local | cpp:g++-14 | sqlite
	Steps   []LabStep `yaml:"steps" json:"steps"`
	Starter string    `yaml:"starter" json:"starter,omitempty"` // cpp: starter file name
	Tests   []LabTest `yaml:"tests" json:"tests,omitempty"`     // cpp
	Setup   string    `yaml:"setup" json:"setup,omitempty"`     // break-fix
	Goal    string    `yaml:"goal" json:"goal,omitempty"`       // break-fix
	Check   string    `yaml:"check" json:"check,omitempty"`     // break-fix

	StarterSource string `yaml:"-" json:"starter_source,omitempty"` // contents of Starter if present

	// Optional fields used by the content workstreams (added by the loader).
	Title            string   `yaml:"title" json:"title,omitempty"`
	Compile          string   `yaml:"compile" json:"compile,omitempty"` // cpp: compile command
	IO               string   `yaml:"io" json:"io,omitempty"`           // cpp: input/output format description
	Needs            []string `yaml:"needs" json:"needs,omitempty"`     // container capabilities, e.g. NET_ADMIN
	Hints            []string `yaml:"hints" json:"hints,omitempty"`     // break-fix: progressive hints
	Rubric           []string `yaml:"rubric" json:"rubric,omitempty"`   // break-fix/design: what a good answer shows
	Solution         string   `yaml:"solution" json:"-"`                // model solution; never serialised (do not leak before attempt)
	TimeLimitMinutes int      `yaml:"time_limit_minutes" json:"time_limit_minutes,omitempty"`
	Bugs             int      `yaml:"bugs" json:"bugs,omitempty"`                         // bug-squash labs: number of planted bugs
	MayPassEarly     bool     `yaml:"may_pass_early" json:"may_pass_early,omitempty"`     // checks may pass before the learner acts (setup-dependent)
	Tools            []string `yaml:"tools" json:"tools,omitempty"`                       // helper commands setup installs (shown on the lab page)
	GoalAfterSteps   bool     `yaml:"goal_after_steps" json:"goal_after_steps,omitempty"` // break-fix with steps: run the steps first, then the goal check

	// Optional practice-set fields (aptitude-style labs; see practice.go).
	Sections []LabSection `yaml:"sections" json:"sections,omitempty"` // timed sections, run back to back in order
	Marking  *Marking     `yaml:"marking" json:"marking,omitempty"`   // score per correct / wrong / blank answer

	// Filled by the loader (never in YAML). Practice is true when every
	// step's check compares a lab-hash fingerprint (see practice.go); then
	// every step has Answers16 and Sections is set (from the YAML field, or
	// derived from "[Section X: Name (N Qs, M min)]" prompt headers).
	Practice      bool   `yaml:"-" json:"-"`
	PracticeSalt  string `yaml:"-" json:"-"` // e.g. "fs-apt:<lab id>"
	PracticeIntro string `yaml:"-" json:"-"` // intro text of /lab/questions.txt (no CLI instructions)
}

// LabSection is one timed block of a practice set. Steps is [from, to],
// 1-based and inclusive.
type LabSection struct {
	Name    string `yaml:"name" json:"name"`
	Steps   []int  `yaml:"steps" json:"steps"`
	Minutes int    `yaml:"minutes" json:"minutes"`
}

// Marking is lab-level scoring for practice sets. A missing field takes the
// default (correct 1, wrong 0, blank 0); see Lab.Scoring.
type Marking struct {
	Correct *float64 `yaml:"correct" json:"correct,omitempty"`
	Wrong   *float64 `yaml:"wrong" json:"wrong,omitempty"`
	Blank   *float64 `yaml:"blank" json:"blank,omitempty"`
}

// Scoring is Marking with the defaults applied.
type Scoring struct {
	Correct, Wrong, Blank float64
}

type LabStep struct {
	Prompt string `yaml:"prompt" json:"prompt"`
	Hint   string `yaml:"hint" json:"hint,omitempty"`
	Check  string `yaml:"check" json:"check"`

	Solution string   `yaml:"solution" json:"-"`                  // model answer for this step; never serialised
	Internet bool     `yaml:"internet" json:"internet,omitempty"` // step needs network access
	Rubric   []string `yaml:"rubric" json:"rubric,omitempty"`     // what a strong answer has; shown after the step passes

	// Practice sets only (filled by the loader): accepted answer
	// fingerprints, first 16 hex chars of the salted SHA-256 (see practice.go).
	Answers16 []string `yaml:"-" json:"-"`
}

type LabTest struct {
	Name     string `yaml:"name" json:"name,omitempty"`
	Input    string `yaml:"input" json:"input"`
	Expected string `yaml:"expected" json:"expected"`
}

// Quiz is quiz.yaml.
type Quiz struct {
	Questions []Question `yaml:"questions"`
}

// Question: Answer is an int index for mcq, a string for short, and a list of
// indexes (the correct order of Options) for order. Kept as any and
// normalised by the loader.
type Question struct {
	Type    string   `yaml:"type"` // mcq|short|order
	Q       string   `yaml:"q"`
	Options []string `yaml:"options"`
	Answer  any      `yaml:"answer"`
	Explain string   `yaml:"explain"`

	// Accept lists extra accepted answers for short questions (merged into
	// Answer by the loader).
	Accept []string `yaml:"accept"`
}

// InterviewQ is one "### Q:" block of interview.md.
type InterviewQ struct {
	Question  string
	Mode      string // no-ai | ai-pair
	Answer    template.HTML
	FollowUps []string
}

// Problem is one validation finding.
type Problem struct {
	Path     string // file path relative to content root
	Severity string // "error" | "warning"
	Msg      string
}

// ---- Functions implemented by the loader workstream ----
//
//   func Load(root string, opts Options) (*Library, []Problem, error)
//       Loads and validates everything. Returns a Library even when there are
//       problems (lessons with errors are skipped). error only for I/O on root.
//
//   func Validate(root string) []Problem   (Load + return problems)
//
//   func ScoreQuiz(q *Quiz, answers []string) QuizResult
//       answers[i] is the raw form value for question i: mcq -> index as
//       string, short -> free text, order -> comma-separated indexes.

// Options controls rendering.
type Options struct {
	D2Path string // path to d2 binary; "" = look up "d2" on PATH; missing = no SVG

	// Added by the loader workstream (all optional).
	CacheDir  string        // on-disk SVG cache dir (sha256 of source); "" = memory only
	D2Timeout time.Duration // per-diagram render timeout; 0 = 10s
	NoD2      bool          // never run d2 (always emit the source fallback)
}

// QuizResult is the outcome of scoring one attempt.
type QuizResult struct {
	Score   float64 // 0..1
	Correct int
	Total   int
	PerQ    []QResult
}

type QResult struct {
	Correct bool
	Explain string
	Want    string // human-readable correct answer
}
