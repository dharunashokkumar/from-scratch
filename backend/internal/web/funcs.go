package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/dharunashokkumar/from-scratch/backend/internal/practice"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

func (s *Server) funcs(ts *tmplSet) template.FuncMap {
	return template.FuncMap{
		// asset returns /static/<name>?v=<hash> for cache busting.
		"asset": func(name string) string {
			if h, ok := ts.assets[name]; ok {
				return "/static/" + name + "?v=" + h
			}
			return "/static/" + name
		},
		"levelName": levelName,
		"pips":      pips,
		"pct":       pct,
		// frac and ratio feed transform: scaleX().
		"frac": func(p int) string { return strconv.FormatFloat(float64(max(0, min(p, 100)))/100, 'f', 2, 64) },
		"ratio": func(a, b int) string {
			if b <= 0 {
				return "0"
			}
			return strconv.FormatFloat(max(0, min(float64(a)/float64(b), 1)), 'f', 3, 64)
		},
		"passMark": func() int { return quizPassPercent },
		"pctf":     func(f float64) int { return int(f*100 + 0.5) },
		"timeago":  func(t time.Time) string { return timeago(s.now(), t) },
		"timeagop": func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return timeago(s.now(), *t)
		},
		"isoTime":   func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
		"add":       func(a, b int) int { return a + b },
		"seq":       seq,
		"join":      strings.Join,
		"jobDone":   jobDone,
		"jobLabel":  jobLabel,
		"kindLabel": kindLabel,
		// csrfHeaders is the JSON for <body hx-headers>.
		"csrfHeaders": func(tok string) string {
			b, _ := json.Marshal(map[string]string{"X-CSRF-Token": tok})
			return string(b)
		},
		"dict": func(kv ...any) (map[string]any, error) {
			if len(kv)%2 != 0 {
				return nil, fmt.Errorf("dict: odd args")
			}
			m := make(map[string]any, len(kv)/2)
			for i := 0; i < len(kv); i += 2 {
				k, ok := kv[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict: key %v is not a string", kv[i])
				}
				m[k] = kv[i+1]
			}
			return m, nil
		},
		"qname":   func(i int) string { return fmt.Sprintf("q%d", i) },
		"posname": func(i, p int) string { return fmt.Sprintf("q%d_p%d", i, p) },
		"plural": func(n int, one, many string) string {
			if n == 1 {
				return one
			}
			return many
		},
		"modeLabel": modeLabel,
		"clockSecs": func(sec int) string { return practice.Clock(time.Duration(sec) * time.Second) },
		"diagrams":  sizeDiagrams,
	}
}

// diagramSVG matches the root <svg> of a D2 render (it carries
// data-d2-version), capturing its viewBox width.
var diagramSVG = regexp.MustCompile(`(<svg )([^>]*?data-d2-version="[^"]*"[^>]*?viewBox="[-\d.]+ [-\d.]+ ([\d.]+) [\d.]+")`)

// sizeDiagrams gives each rendered D2 diagram its natural width as a CSS
// variable (--dw), so the stylesheet can keep text readable: a wide diagram
// scrolls inside its figure instead of shrinking to unreadable text, and a
// small one is not blown up. Input is trusted HTML from the content loader.
func sizeDiagrams(h template.HTML) template.HTML {
	out := diagramSVG.ReplaceAllStringFunc(string(h), func(m string) string {
		sm := diagramSVG.FindStringSubmatch(m)
		w, err := strconv.ParseFloat(sm[3], 64)
		if err != nil || w <= 0 || w > 100000 {
			return m
		}
		return sm[1] + fmt.Sprintf(`style="--dw:%d" `, int(w)) + sm[2]
	})
	return template.HTML(out) // #nosec: only adds a numeric style attribute to trusted content HTML
}

func levelName(l int) string {
	if l < 0 || l >= len(store.SkillLevelNames) {
		return "unknown"
	}
	return store.SkillLevelNames[l]
}

// pips returns 4 booleans, one per reached level after "unseen": seen, can
// explain, can implement, interview-ready. Cell i is "on" when level > i.
func pips(level int) []bool {
	out := make([]bool, len(store.SkillLevelNames)-1)
	for i := range out {
		out[i] = level > i
	}
	return out
}

func pct(a, b int) int {
	if b <= 0 {
		return 0
	}
	p := a * 100 / b
	if p > 100 {
		p = 100
	}
	return p
}

func seq(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func timeago(now, t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := now.Sub(t)
	switch {
	case d < 0:
		return "just now"
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		m := int(d / time.Minute)
		return fmt.Sprintf("%d min ago", m)
	case d < 24*time.Hour:
		h := int(d / time.Hour)
		if h == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", h)
	case d < 30*24*time.Hour:
		days := int(d / (24 * time.Hour))
		if days == 1 {
			return "yesterday"
		}
		return fmt.Sprintf("%d days ago", days)
	default:
		return t.Format("2 Jan 2006")
	}
}

func jobDone(st store.JobStatus) bool {
	return st == store.JobDone || st == store.JobFailed || st == store.JobCancelled
}

func jobLabel(st store.JobStatus) string {
	switch st {
	case store.JobQueued:
		return "waiting for your agent"
	case store.JobRunning:
		return "your agent is answering"
	case store.JobDone:
		return "done"
	case store.JobFailed:
		return "failed"
	case store.JobCancelled:
		return "cancelled"
	}
	return string(st)
}

func kindLabel(k string) string {
	switch k {
	case store.JobExplainDeeper:
		return "Explain deeper"
	case store.JobStuck:
		return "I'm stuck"
	case store.JobMakeLab:
		return "Make me a lab"
	case store.JobInterview:
		return "Mock interview"
	case store.JobAsk:
		return "Question"
	case store.JobPathInterview:
		return "Interview for your plan"
	case store.JobCoach:
		return "Look at your progress"
	case store.JobWriteLesson:
		return "Lesson for you"
	}
	return k
}

func modeLabel(m string) string {
	switch m {
	case "ai-pair":
		return "AI-pair"
	case "no-ai":
		return "No-AI"
	}
	return m
}

var md = goldmark.New(goldmark.WithExtensions(extension.Table, extension.Strikethrough))

// renderMarkdown renders AI output. Raw HTML is omitted and dangerous link
// URLs are dropped (goldmark defaults without WithUnsafe).
func renderMarkdown(src string) template.HTML {
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return template.HTML("<pre>" + template.HTMLEscapeString(src) + "</pre>")
	}
	return template.HTML(buf.String()) // #nosec: goldmark escapes text, omits raw HTML
}
