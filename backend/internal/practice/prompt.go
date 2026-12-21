package practice

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
)

// Question is one step prompt split for the browser: the terminal-only
// "Answer with ...: answer N <...>" line and the section header are removed.
type Question struct {
	N        int      // step number, 1-based
	Label    string   // "Q01" as printed in the prompt, else "Q<N>"
	Parts    []Part   // question text
	Options  []Option // (a)..(e) choices; nil for a typed answer
	Kind     string   // "letter" | "number" | "text"
	Format   string   // how to answer, e.g. "Type the number only, no units."
	Section  int      // index into the attempt's sections
	MaxInput int
}

// Part is a block of question text. Table parts keep their columns (shown
// in monospace); text parts are lines shown with their breaks.
type Part struct {
	Table bool
	Lines []string
}

// Option is one choice: Letter is what gets saved (and hashed).
type Option struct {
	Letter string
	Text   string
}

var (
	reAnswerLine = regexp.MustCompile(`^Answer with (.+): answer [0-9]+ <[^>]+>$`)
	reQLabel     = regexp.MustCompile(`^(Q[0-9]+)\.\s+`)
	reOption     = regexp.MustCompile(`^\s{2,}\(([a-e])\)\s+(.+)$`)
	reTableRow   = regexp.MustCompile(`\S {3,}\S`)
)

// ParsePrompt splits one step prompt (n is the step number).
func ParsePrompt(n int, prompt string) Question {
	q := Question{N: n, Label: "Q" + pad2(n), Kind: "text", MaxInput: 200}
	lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(prompt), "\r\n", "\n"), "\n")
	if len(lines) > 0 {
		if _, _, _, ok := content.SectionHeader(lines[0]); ok {
			lines = lines[1:]
		}
	}
	// the last non-empty line tells the format (terminal instructions)
	for i := len(lines) - 1; i >= 0; i-- {
		t := strings.TrimSpace(lines[i])
		if t == "" {
			continue
		}
		if m := reAnswerLine.FindStringSubmatch(t); m != nil {
			lines = lines[:i]
			switch f := m[1]; {
			case f == "the option letter":
				q.Kind, q.Format = "letter", "Pick one option."
			case strings.HasPrefix(f, "the number only"):
				q.Kind, q.Format = "number", "Type "+f+"."
			default:
				q.Format = "Type " + f + "."
			}
		}
		break
	}
	if len(lines) > 0 {
		if m := reQLabel.FindStringSubmatch(lines[0]); m != nil {
			q.Label = m[1]
			lines[0] = lines[0][len(m[0]):]
		}
	}
	var body []string
	for _, ln := range lines {
		if m := reOption.FindStringSubmatch(ln); m != nil {
			q.Options = append(q.Options, Option{Letter: m[1], Text: strings.TrimSpace(m[2])})
			continue
		}
		body = append(body, strings.TrimRight(ln, " \t"))
	}
	if len(q.Options) < 2 {
		// not a real option list: keep the lines as text
		for _, o := range q.Options {
			body = append(body, "("+o.Letter+") "+o.Text)
		}
		q.Options = nil
		if q.Kind == "letter" {
			q.Format = "Type the option letter."
		}
	}
	q.Parts = splitParts(body)
	return q
}

// splitParts groups lines into paragraphs (blank-line separated). An
// indented paragraph with aligned columns is a table. Other paragraphs keep
// their line breaks (statement lists, P/Q/R/S sentences), except that a
// hard-wrapped line (long, followed by a line that does not start a new
// labelled item) is joined with the next one.
func splitParts(lines []string) []Part {
	var out []Part
	var cur []string
	flush := func() {
		if len(cur) == 0 {
			return
		}
		indented, table := true, false
		for _, l := range cur {
			if !strings.HasPrefix(l, "  ") {
				indented = false
			}
			if reTableRow.MatchString(strings.TrimSpace(l)) {
				table = true
			}
		}
		if indented && table {
			out = append(out, Part{Table: true, Lines: dedent(cur)})
		} else {
			out = append(out, Part{Lines: unwrap(cur)})
		}
		cur = nil
	}
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			flush()
			continue
		}
		cur = append(cur, l)
	}
	flush()
	return out
}

// wrapWidth: a line at least this long is taken as hard-wrapped prose.
const wrapWidth = 70

var reItem = regexp.MustCompile(`^([A-Z]{1,3}[:.)]|[IVX]+\.|[0-9]+[.)]|\([a-z0-9]+\)|Statement|Conclusion|Assumption)`)

func unwrap(ls []string) []string {
	var out []string
	var buf []string
	prevLong := false
	for _, l := range ls {
		t := strings.TrimSpace(l)
		if len(buf) > 0 && (!prevLong || reItem.MatchString(t)) {
			out = append(out, strings.Join(buf, " "))
			buf = nil
		}
		buf = append(buf, t)
		prevLong = len(t) >= wrapWidth && !strings.HasPrefix(l, " ")
	}
	if len(buf) > 0 {
		out = append(out, strings.Join(buf, " "))
	}
	return out
}

func trimAll(ls []string) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = strings.TrimSpace(l)
	}
	return out
}

func dedent(ls []string) []string {
	min := -1
	for _, l := range ls {
		n := len(l) - len(strings.TrimLeft(l, " "))
		if min < 0 || n < min {
			min = n
		}
	}
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l[min:]
	}
	return out
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
