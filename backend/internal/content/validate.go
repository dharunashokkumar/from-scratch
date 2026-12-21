package content

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Problem severities.
const (
	SevError   = "error"
	SevWarning = "warning"
)

// Allowed lab kinds.
var LabKinds = []string{"terminal", "cpp", "sql", "go", "design", "break-fix"}

var (
	reKebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	reEmbed = regexp.MustCompile(`!\[[^\]]*\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)`)
)

func hasError(ps []Problem) bool {
	for _, p := range ps {
		if p.Severity == SevError {
			return true
		}
	}
	return false
}

// CountProblems returns the number of errors and warnings.
func CountProblems(ps []Problem) (errs, warns int) {
	for _, p := range ps {
		if p.Severity == SevError {
			errs++
		} else {
			warns++
		}
	}
	return
}

func sortProblems(ps []Problem) {
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].Path < ps[j].Path })
}

func validateTrack(rp, folder string, t *Track) []Problem {
	var ps []Problem
	add := func(sev, msg string) { ps = append(ps, Problem{rp, sev, msg}) }
	switch {
	case t.ID == "":
		add(SevError, "missing id")
	case t.ID != folder:
		add(SevError, fmt.Sprintf("id %q must match folder name %q", t.ID, folder))
	case !reKebab.MatchString(t.ID):
		add(SevError, fmt.Sprintf("id %q is not kebab-case", t.ID))
	}
	if strings.TrimSpace(t.Title) == "" {
		add(SevError, "missing title")
	}
	if strings.TrimSpace(t.Summary) == "" {
		add(SevWarning, "missing summary")
	}
	if len(t.Order) == 0 {
		add(SevWarning, "empty order")
	}
	return ps
}

func validateFrontmatter(rp string, raw map[string]any, l *Lesson, trackID, folderID string) []Problem {
	var ps []Problem
	add := func(sev, msg string) { ps = append(ps, Problem{rp, sev, msg}) }
	for _, k := range []string{"id", "title", "track", "level", "minutes"} {
		if _, ok := raw[k]; !ok {
			add(SevError, "frontmatter missing required field "+k)
		}
	}
	for _, k := range []string{"skills", "interview_modes"} {
		if _, ok := raw[k]; !ok {
			add(SevWarning, "frontmatter missing field "+k)
		}
	}
	if l.ID != "" {
		if !reKebab.MatchString(l.ID) {
			add(SevError, fmt.Sprintf("id %q is not kebab-case", l.ID))
		}
		if l.ID != folderID {
			add(SevWarning, fmt.Sprintf("id %q does not match folder suffix %q", l.ID, folderID))
		}
	}
	if _, ok := raw["title"]; ok && strings.TrimSpace(l.Title) == "" {
		add(SevError, "empty title")
	}
	if _, ok := raw["track"]; ok && l.Track != trackID {
		add(SevError, fmt.Sprintf("track %q does not match folder track %q", l.Track, trackID))
	}
	if l.Level < 0 || l.Level > 3 {
		add(SevError, fmt.Sprintf("level %d out of range 0-3", l.Level))
	}
	if _, ok := raw["minutes"]; ok && l.Minutes <= 0 {
		add(SevWarning, "minutes should be > 0")
	}
	for _, s := range l.Skills {
		if !reKebab.MatchString(s) {
			add(SevError, fmt.Sprintf("skill %q is not kebab-case", s))
		}
	}
	for _, p := range l.Prerequisites {
		if !reKebab.MatchString(p) {
			add(SevError, fmt.Sprintf("prerequisite %q is not kebab-case", p))
		}
	}
	for _, m := range l.InterviewModes {
		if m != ModeNoAI && m != ModeAIPair {
			add(SevError, fmt.Sprintf("interview mode %q must be no-ai or ai-pair", m))
		}
	}
	return ps
}

func validateBody(rp, body string, diagrams []Diagram) []Problem {
	var ps []Problem
	add := func(sev, msg string) { ps = append(ps, Problem{rp, sev, msg}) }
	have := map[string]bool{}
	for _, d := range diagrams {
		have[d.File] = true
	}
	secs := splitSections(body)
	var seen []string
	count := map[string]int{}
	var picture *mdSection
	for i := range secs {
		s := &secs[i]
		switch s.Key {
		case "intro":
		case "":
			add(SevWarning, fmt.Sprintf("body line %d: unknown section %q", s.Line, s.Heading))
		default:
			count[s.Key]++
			if count[s.Key] == 1 {
				seen = append(seen, s.Key)
			} else {
				add(SevWarning, fmt.Sprintf("body line %d: duplicate section %q", s.Line, s.Heading))
			}
			if s.Key == "picture" && picture == nil {
				picture = s
			}
		}
	}
	for _, k := range SectionKeys {
		if count[k] == 0 {
			if k == "simply" { // required by docs/STYLE-EXPLAIN.md; warning while the library catches up
				add(SevWarning, "missing section \"## 💡 Understand it simply\" (see docs/STYLE-EXPLAIN.md)")
				continue
			}
			add(SevError, fmt.Sprintf("missing section \"## %s\"", SectionTitles[k]))
		}
	}
	// Order: the canonical sections that are present must appear in contract order.
	pos := map[string]int{}
	for i, k := range SectionKeys {
		pos[k] = i
	}
	for i := 1; i < len(seen); i++ {
		if pos[seen[i]] < pos[seen[i-1]] {
			titles := make([]string, len(seen))
			for j, k := range seen {
				titles[j] = SectionTitles[k]
			}
			add(SevWarning, "sections out of contract order: "+strings.Join(titles, ", "))
			break
		}
	}
	// Embeds.
	for _, m := range reEmbed.FindAllStringSubmatch(body, -1) {
		f := cleanEmbed(m[1])
		ext := filepath.Ext(f)
		if (ext == ".d2" || ext == ".mmd") && !have[f] {
			add(SevError, fmt.Sprintf("embeds missing diagram file %q", f))
		}
	}
	if picture != nil {
		ok := false
		for _, m := range reEmbed.FindAllStringSubmatch(picture.Body, -1) {
			if have[cleanEmbed(m[1])] {
				ok = true
			}
		}
		if !ok {
			add(SevError, "## Picture must embed a diagram file, e.g. ![diagram](diagram.d2)")
		}
	}
	return ps
}

func validateLab(rp, dir string, lab *Lab) []Problem {
	var ps []Problem
	add := func(sev, msg string) { ps = append(ps, Problem{rp, sev, msg}) }
	if lab.ID == "" {
		add(SevError, "missing id")
	} else if !reKebab.MatchString(lab.ID) {
		add(SevError, fmt.Sprintf("id %q is not kebab-case", lab.ID))
	}
	if lab.Env == "" {
		add(SevWarning, "missing env")
	}
	kindOK := false
	for _, k := range LabKinds {
		if lab.Kind == k {
			kindOK = true
		}
	}
	if !kindOK {
		add(SevError, fmt.Sprintf("kind %q must be one of %s", lab.Kind, strings.Join(LabKinds, "|")))
		return ps
	}
	if lab.Starter != "" {
		if !filepath.IsLocal(lab.Starter) {
			add(SevError, fmt.Sprintf("starter %q must be a file inside the lesson folder", lab.Starter))
		} else if !fileExists(filepath.Join(dir, lab.Starter)) {
			add(SevError, fmt.Sprintf("starter file %q not found", lab.Starter))
		}
	}
	switch lab.Kind {
	case "cpp":
		if lab.Starter == "" {
			add(SevError, "cpp lab needs starter")
		}
		if len(lab.Tests) == 0 {
			add(SevError, "cpp lab needs tests")
		}
		for i, t := range lab.Tests {
			if strings.TrimSpace(t.Expected) == "" {
				add(SevError, fmt.Sprintf("tests[%d]: missing expected", i))
			}
		}
	case "break-fix":
		if strings.TrimSpace(lab.Setup) == "" {
			add(SevError, "break-fix lab needs setup")
		}
		if strings.TrimSpace(lab.Goal) == "" {
			add(SevError, "break-fix lab needs goal")
		}
		if strings.TrimSpace(lab.Check) == "" {
			add(SevError, "break-fix lab needs check")
		}
	default:
		if len(lab.Steps) == 0 {
			add(SevError, lab.Kind+" lab needs steps")
		}
	}
	for i, s := range lab.Steps {
		if strings.TrimSpace(s.Prompt) == "" {
			add(SevError, fmt.Sprintf("steps[%d]: missing prompt", i))
		}
		if lab.Kind != "cpp" && lab.Kind != "break-fix" && strings.TrimSpace(s.Check) == "" && len(s.Rubric) == 0 {
			add(SevError, fmt.Sprintf("steps[%d]: missing check", i))
		}
	}
	return ps
}

// validateQuiz validates and normalises every question's Answer.
func validateQuiz(rp string, q *Quiz) []Problem {
	var ps []Problem
	add := func(i int, sev, msg string) {
		ps = append(ps, Problem{rp, sev, fmt.Sprintf("questions[%d]: %s", i, msg)})
	}
	if len(q.Questions) == 0 {
		return []Problem{{rp, SevError, "no questions"}}
	}
	for i := range q.Questions {
		qq := &q.Questions[i]
		if strings.TrimSpace(qq.Q) == "" {
			add(i, SevError, "missing q")
		}
		if strings.TrimSpace(qq.Explain) == "" {
			add(i, SevWarning, "missing explain")
		}
		if err := normaliseQuestion(qq); err != nil {
			add(i, SevError, err.Error())
			continue
		}
		switch qq.Type {
		case QuizMCQ:
			if len(qq.Options) < 2 {
				add(i, SevError, "mcq needs at least 2 options")
			}
			if a := qq.Answer.(int); a < 0 || a >= len(qq.Options) {
				add(i, SevError, fmt.Sprintf("mcq answer %d out of range (0-%d)", a, len(qq.Options)-1))
			}
		case QuizOrder:
			if len(qq.Options) < 2 {
				add(i, SevError, "order needs at least 2 options")
			}
			if !isPermutation(qq.Answer.([]int), len(qq.Options)) {
				add(i, SevError, fmt.Sprintf("order answer %v is not a permutation of 0-%d", qq.Answer, len(qq.Options)-1))
			}
		case QuizShort:
			if len(qq.Options) > 0 {
				add(i, SevWarning, "short question has options (ignored)")
			}
		}
	}
	return ps
}

func isPermutation(a []int, n int) bool {
	if len(a) != n {
		return false
	}
	seen := make([]bool, n)
	for _, v := range a {
		if v < 0 || v >= n || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// crossChecks runs checks that need the whole library.
func crossChecks(lib *Library) []Problem {
	var ps []Problem
	for _, t := range lib.Tracks {
		for _, p := range t.Prerequisites {
			if lib.Track(p) == nil {
				ps = append(ps, Problem{relPath(lib.Root, filepath.Join(t.Dir, "track.yaml")), SevWarning, fmt.Sprintf("unknown prerequisite track %q", p)})
			}
		}
		for _, l := range t.Lessons {
			for _, p := range l.Prerequisites {
				rp := relPath(lib.Root, filepath.Join(l.Dir, "lesson.md"))
				switch {
				case p == l.ID:
					ps = append(ps, Problem{rp, SevWarning, "lesson lists itself as a prerequisite"})
				case lib.Lessons[p] == nil:
					ps = append(ps, Problem{rp, SevWarning, fmt.Sprintf("unknown prerequisite %q", p)})
				}
			}
		}
	}
	return ps
}
