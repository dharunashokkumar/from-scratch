package content

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Practice sets (aptitude-style labs).
//
// A lab is a practice set when every step's check compares the fingerprint
// printed by the lab's own `lab-hash N` helper with fixed values:
//
//	test "$(lab-hash N)" = <16 hex>
//	case "$(lab-hash N)" in <16 hex>|<16 hex>) exit 0;; *) exit 1;; esac
//
// N must be the step number. The setup must install the lab-hash script
// whose normalisation the web practice view reproduces (package practice);
// a lab whose script differs is not treated as a practice set, so the
// browser never grades with a rule the terminal would not use.

var (
	reCheckTest = regexp.MustCompile(`^test "\$\(lab-hash ([0-9]+)\)" = ([0-9a-f]{16})$`)
	reCheckCase = regexp.MustCompile(`^case "\$\(lab-hash ([0-9]+)\)" in ([0-9a-f]{16}(?:\|[0-9a-f]{16})*)\) exit 0;; \*\) exit 1;; esac$`)
	reSalt      = regexp.MustCompile(`(?m)^[ \t]*printf '%s' "([^"|$\\]+)\|\$n\|\$v" \| sha256sum \| cut -c1-16$`)
	reSheet     = regexp.MustCompile(`^cat > /lab/questions\.txt <<'?([A-Za-z0-9_]+)'?$`)
	reQLine     = regexp.MustCompile(`^Q[0-9]+\.`)
	// "[Section A: Quant (10 Qs, 14 min)]"
	reSectionHeader = regexp.MustCompile(`^\[(Section [^\]:]+:[^\]]*?) \(([0-9]+) Qs?, ([0-9]+) min\)\]$`)
)

// practiceScriptLines must all appear (trimmed) in the setup: they are the
// lab-hash normalisation that package practice ports to Go.
var practiceScriptLines = []string{
	`n=$(printf '%02d' "$((10#$1))") || exit 1`,
	`if [ ! -s "$f" ]; then echo none; exit 0; fi`,
	`v=$(head -n1 "$f" | tr 'A-Z' 'a-z' | tr -d ' \t\r,()')`,
	`v=$(printf '%s' "$v" | sed -E -e 's/\xe2\x82\xb9//g' -e 's/^rs\.?//' -e 's/%$//' -e 's/^option//' -e 's/^(-?)0+([0-9])/\1\2/')`,
	`if printf '%s' "$v" | grep -Eq '^-?[0-9]*\.[0-9]+$'; then`,
	`v=$(printf '%s' "$v" | sed -E -e 's/0+$//' -e 's/\.$//' -e 's/^(-?)\./\10./')`,
}

// ParsePracticeCheck parses one step check. It returns the step number the
// check reads and the accepted fingerprints, or ok=false.
func ParsePracticeCheck(check string) (n int, hashes []string, ok bool) {
	c := strings.TrimSpace(check)
	if m := reCheckTest.FindStringSubmatch(c); m != nil {
		n, _ = strconv.Atoi(m[1])
		return n, []string{m[2]}, true
	}
	if m := reCheckCase.FindStringSubmatch(c); m != nil {
		n, _ = strconv.Atoi(m[1])
		return n, strings.Split(m[2], "|"), true
	}
	return 0, nil, false
}

// Scoring returns the lab's marking with defaults (correct 1, wrong 0,
// blank 0) for missing fields.
func (lab *Lab) Scoring() Scoring {
	sc := Scoring{Correct: 1}
	if m := lab.Marking; m != nil {
		if m.Correct != nil {
			sc.Correct = *m.Correct
		}
		if m.Wrong != nil {
			sc.Wrong = *m.Wrong
		}
		if m.Blank != nil {
			sc.Blank = *m.Blank
		}
	}
	return sc
}

// preparePractice fills the loader-only practice fields and validates the
// optional sections / marking fields. Bad optional values are warnings and
// are dropped (sections) or reset to the default (marking fields).
func preparePractice(rp string, lab *Lab) []Problem {
	var ps []Problem
	warn := func(msg string) { ps = append(ps, Problem{rp, SevWarning, msg}) }

	ps = append(ps, checkMarking(rp, lab)...)

	lab.Practice = false
	steps := len(lab.Steps)
	matched := 0
	for i := range lab.Steps {
		lab.Steps[i].Answers16 = nil
		n, hs, ok := ParsePracticeCheck(lab.Steps[i].Check)
		if !ok {
			continue
		}
		if n != i+1 {
			warn(fmt.Sprintf("steps[%d]: check reads lab-hash %d, expected %d (not a practice set)", i, n, i+1))
			continue
		}
		matched++
		lab.Steps[i].Answers16 = hs
	}
	isPractice := steps > 0 && matched == steps
	if isPractice {
		m := reSalt.FindStringSubmatch(lab.Setup)
		missing := ""
		lines := map[string]bool{}
		for _, ln := range strings.Split(lab.Setup, "\n") {
			lines[strings.TrimSpace(ln)] = true
		}
		for _, want := range practiceScriptLines {
			if !lines[want] {
				missing = want
				break
			}
		}
		switch {
		case m == nil:
			warn("checks compare lab-hash fingerprints but setup has no recognised lab-hash salt line; not shown as a browser practice set")
			isPractice = false
		case missing != "":
			warn(fmt.Sprintf("lab-hash script differs from the supported normalisation (missing %q); not shown as a browser practice set", missing))
			isPractice = false
		default:
			lab.PracticeSalt = m[1]
		}
	}
	if !isPractice {
		for i := range lab.Steps {
			lab.Steps[i].Answers16 = nil
		}
		if len(lab.Sections) > 0 {
			warn("sections are only used by practice sets (every check a lab-hash fingerprint)")
		}
		if lab.Marking != nil {
			warn("marking is only used by practice sets (every check a lab-hash fingerprint)")
		}
		return ps
	}
	lab.Practice = true
	lab.PracticeIntro = practiceIntro(lab.Setup)

	if len(lab.Sections) > 0 {
		if msg := badSections(lab.Sections, steps); msg != "" {
			warn("sections: " + msg + "; ignored")
			lab.Sections = nil
		}
	}
	if len(lab.Sections) == 0 {
		secs, msg := deriveSections(lab.Steps)
		if msg != "" {
			warn(msg)
		}
		lab.Sections = secs
	}
	if len(lab.Sections) > 0 && lab.TimeLimitMinutes > 0 {
		sum := 0
		for _, s := range lab.Sections {
			sum += s.Minutes
		}
		if sum > lab.TimeLimitMinutes {
			warn(fmt.Sprintf("sections add up to %d minutes, more than time_limit_minutes %d; later sections get cut short", sum, lab.TimeLimitMinutes))
		}
	}
	return ps
}

func checkMarking(rp string, lab *Lab) []Problem {
	m := lab.Marking
	if m == nil {
		return nil
	}
	var ps []Problem
	bad := func(field string, v float64, rule string) {
		ps = append(ps, Problem{rp, SevWarning, fmt.Sprintf("marking.%s %g: %s; using the default", field, v, rule)})
	}
	if m.Correct != nil && (*m.Correct <= 0 || *m.Correct > 100) {
		bad("correct", *m.Correct, "must be above 0 and at most 100")
		m.Correct = nil
	}
	if m.Wrong != nil && (*m.Wrong > 0 || *m.Wrong < -100) {
		bad("wrong", *m.Wrong, "must be 0 or negative (at least -100)")
		m.Wrong = nil
	}
	if m.Blank != nil && (*m.Blank > 0 || *m.Blank < -100) {
		bad("blank", *m.Blank, "must be 0 or negative (at least -100)")
		m.Blank = nil
	}
	return ps
}

// badSections returns "" when the sections cover steps 1..n in order,
// back to back, each with a name and positive minutes.
func badSections(secs []LabSection, n int) string {
	next := 1
	for i, s := range secs {
		if strings.TrimSpace(s.Name) == "" {
			return fmt.Sprintf("[%d] has no name", i)
		}
		if len(s.Steps) != 2 {
			return fmt.Sprintf("[%d] steps must be [from, to]", i)
		}
		if s.Minutes <= 0 {
			return fmt.Sprintf("[%d] minutes must be above 0", i)
		}
		from, to := s.Steps[0], s.Steps[1]
		if from != next || to < from || to > n {
			return fmt.Sprintf("[%d] steps [%d, %d] must start at step %d and end by step %d", i, from, to, next, n)
		}
		next = to + 1
	}
	if next != n+1 {
		return fmt.Sprintf("steps %d to %d are in no section", next, n)
	}
	return ""
}

// SectionHeader parses a "[Section A: Quant (10 Qs, 14 min)]" line.
func SectionHeader(line string) (name string, qs, minutes int, ok bool) {
	m := reSectionHeader.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return "", 0, 0, false
	}
	qs, _ = strconv.Atoi(m[2])
	minutes, _ = strconv.Atoi(m[3])
	return strings.TrimSpace(m[1]), qs, minutes, true
}

// deriveSections groups consecutive steps whose prompts open with the same
// section header. It returns nil (and no message) when no prompt has a
// header, and nil plus a warning when only some do.
func deriveSections(steps []LabStep) ([]LabSection, string) {
	var out []LabSection
	with := 0
	for i, st := range steps {
		first, _, _ := strings.Cut(strings.TrimLeft(st.Prompt, "\n"), "\n")
		name, _, mins, ok := SectionHeader(first)
		if !ok {
			continue
		}
		with++
		if k := len(out) - 1; k >= 0 && out[k].Name == name && out[k].Steps[1] == i {
			out[k].Steps[1] = i + 1
			continue
		}
		out = append(out, LabSection{Name: name, Steps: []int{i + 1, i + 1}, Minutes: mins})
	}
	if with == 0 {
		return nil, ""
	}
	if with != len(steps) {
		return nil, fmt.Sprintf("only %d of %d step prompts open with a [Section ...] header; no sections derived", with, len(steps))
	}
	for i, s := range out {
		if s.Minutes <= 0 {
			return nil, fmt.Sprintf("derived section %q has no minutes; no sections derived", out[i].Name)
		}
	}
	return out, ""
}

// practiceIntro returns the opening text of /lab/questions.txt, before the
// terminal instructions and the first question.
func practiceIntro(setup string) string {
	lines := strings.Split(setup, "\n")
	end := ""
	var b []string
	in := false
	for _, ln := range lines {
		if !in {
			if m := reSheet.FindStringSubmatch(strings.TrimSpace(ln)); m != nil {
				in, end = true, m[1]
			}
			continue
		}
		t := strings.TrimSpace(ln)
		if t == end || strings.HasPrefix(t, "Save each answer") || reQLine.MatchString(t) || strings.HasPrefix(t, "[Section ") {
			break
		}
		b = append(b, t)
	}
	return strings.TrimSpace(strings.Join(b, "\n"))
}
