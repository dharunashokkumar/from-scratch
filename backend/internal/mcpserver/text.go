package mcpserver

import (
	"html"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
)

// sectionKeys maps contract headings to canonical keys (same keys as Lesson.Sections).
var sectionKeys = map[string]string{
	"why it matters":  "why",
	"picture":         "picture",
	"learn":           "learn",
	"do it":           "do",
	"check yourself":  "check",
	"interview angle": "interview",
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func sectionKey(heading string) string {
	h := strings.ToLower(strings.TrimSpace(heading))
	if k, ok := sectionKeys[h]; ok {
		return k
	}
	return strings.Trim(nonSlug.ReplaceAllString(h, "-"), "-")
}

// splitSections splits a markdown body at level-2 headings ("## "), ignoring
// headings inside fenced code blocks. Text before the first heading becomes
// an "intro" section when non-empty. Each section's markdown excludes its
// heading line.
func splitSections(body string) []SectionOut {
	out := []SectionOut{}
	var cur *SectionOut
	var buf strings.Builder
	flush := func() {
		md := strings.TrimSpace(buf.String())
		buf.Reset()
		if cur != nil {
			cur.Markdown = md
			out = append(out, *cur)
		} else if md != "" {
			out = append(out, SectionOut{Key: "intro", Heading: "", Markdown: md})
		}
	}
	fence := ""
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if fence == "" && (strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")) {
			fence = t[:3]
		} else if fence != "" && strings.HasPrefix(t, fence) {
			fence = ""
		} else if fence == "" && strings.HasPrefix(line, "## ") {
			flush()
			h := strings.TrimSpace(strings.TrimPrefix(line, "## "))
			cur = &SectionOut{Key: sectionKey(h), Heading: h}
			continue
		}
		buf.WriteString(line)
		buf.WriteByte('\n')
	}
	flush()
	return out
}

var (
	reBlockEnd = regexp.MustCompile(`(?i)<br\s*/?>|</(p|div|pre|h[1-6]|ul|ol|blockquote)>`)
	reLi       = regexp.MustCompile(`(?i)<li[^>]*>`)
	reLiEnd    = regexp.MustCompile(`(?i)</li>`)
	reCode     = regexp.MustCompile(`(?i)</?code[^>]*>`)
	reStrong   = regexp.MustCompile(`(?i)</?(strong|b)>`)
	reTag      = regexp.MustCompile(`<[^>]*>`)
	reBlank    = regexp.MustCompile(`\n{3,}`)
)

// htmlToText turns rendered model-answer HTML back into readable plain text
// with light markdown (backticks, bold, list dashes).
func htmlToText(s string) string {
	s = reBlockEnd.ReplaceAllString(s, "\n")
	s = reLi.ReplaceAllString(s, "- ")
	s = reLiEnd.ReplaceAllString(s, "\n")
	s = reCode.ReplaceAllString(s, "`")
	s = reStrong.ReplaceAllString(s, "**")
	s = reTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	s = strings.Join(lines, "\n")
	return strings.TrimSpace(reBlank.ReplaceAllString(s, "\n\n"))
}

// oneLine collapses whitespace and truncates to max runes with an ellipsis.
func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:max])) + "…"
}

// ---------------------------------------------------------------- search

type scored struct {
	hit   SearchHit
	score float64
}

func searchLib(lib *content.Library, q, track string) []SearchHit {
	terms := strings.Fields(strings.ToLower(q))
	phrase := strings.ToLower(strings.Join(terms, " "))
	var res []scored
	for _, l := range lib.Lessons {
		if track != "" && l.Track != track {
			continue
		}
		id, title, body := strings.ToLower(l.ID), strings.ToLower(l.Title), strings.ToLower(l.Body)
		total, ok := 0.0, true
		for _, t := range terms {
			s := 0.0
			if id == t {
				s += 10
			} else if strings.Contains(id, t) {
				s += 5
			}
			if strings.Contains(title, t) {
				s += 5
			}
			for _, sk := range l.Skills {
				sk = strings.ToLower(sk)
				if sk == t {
					s += 6
				} else if strings.Contains(sk, t) {
					s += 3
				}
			}
			if n := strings.Count(body, t); n > 0 {
				s += 0.5 + 0.1*float64(min(n, 5))
			}
			if s == 0 {
				ok = false
				break
			}
			total += s
		}
		if !ok {
			continue
		}
		if len(terms) > 1 && strings.Contains(title, phrase) {
			total += 5
		}
		res = append(res, scored{score: total, hit: SearchHit{
			ID: l.ID, Title: l.Title, Track: l.Track, Level: l.Level, Minutes: l.Minutes,
			Snippet: snippet(l.Body, terms), Score: total,
		}})
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].score != res[j].score {
			return res[i].score > res[j].score
		}
		return res[i].hit.ID < res[j].hit.ID
	})
	hits := make([]SearchHit, 0, len(res))
	for _, r := range res {
		hits = append(hits, r.hit)
	}
	return hits
}

// snippet returns ~2*snippetRadius characters of body around the first term
// match (or the start of the "Learn" text when nothing in the body matches).
func snippet(body string, terms []string) string {
	plain := strings.Join(strings.Fields(stripMarkdownHeadings(body)), " ")
	lower := strings.ToLower(plain)
	pos := -1
	if len(lower) == len(plain) { // byte offsets line up (no case-folding length change)
		for _, t := range terms {
			if i := strings.Index(lower, t); i >= 0 && (pos < 0 || i < pos) {
				pos = i
			}
		}
	}
	if pos < 0 {
		if i := strings.Index(lower, "learn "); i >= 0 && len(lower) == len(plain) {
			pos = i
		} else {
			pos = 0
		}
	}
	start, end := pos-snippetRadius, pos+snippetRadius
	if start < 0 {
		start = 0
	}
	if end > len(plain) {
		end = len(plain)
	}
	for start > 0 && !utf8.RuneStart(plain[start]) {
		start--
	}
	for end < len(plain) && !utf8.RuneStart(plain[end]) {
		end++
	}
	s := strings.TrimSpace(plain[start:end])
	if start > 0 {
		s = "…" + s
	}
	if end < len(plain) {
		s += "…"
	}
	return s
}

func stripMarkdownHeadings(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimLeft(l, "# ")
		if strings.HasPrefix(lines[i], "![") { // drop image embeds like ![diagram](diagram.d2)
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}

// ---------------------------------------------------------------- did you mean

func closeIDs(lib *content.Library, id string, n int) []string {
	q := strings.ToLower(id)
	qTok := strings.FieldsFunc(q, func(r rune) bool { return r == '-' || r == '_' || r == ' ' || r == '/' })
	type cand struct {
		id   string
		rank int
	}
	var cs []cand
	for lid := range lib.Lessons {
		l := strings.ToLower(lid)
		d := levenshtein(q, l)
		rank := d
		switch {
		case q != "" && (strings.Contains(l, q) || strings.Contains(q, l)):
			rank = -100 + d
		default:
			shared := 0
			for _, t := range qTok {
				if len(t) >= 3 && strings.Contains(l, t) {
					shared++
				}
			}
			if shared > 0 {
				rank = -10*shared + d
			} else if d > len(l)/3+2 {
				continue
			}
		}
		cs = append(cs, cand{lid, rank})
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].rank != cs[j].rank {
			return cs[i].rank < cs[j].rank
		}
		return cs[i].id < cs[j].id
	})
	var out []string
	for i := 0; i < len(cs) && i < n; i++ {
		out = append(out, cs[i].id)
	}
	return out
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}
