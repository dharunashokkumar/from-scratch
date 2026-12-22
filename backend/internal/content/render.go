package content

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Section keys, in contract order.
var SectionKeys = []string{"why", "picture", "simply", "learn", "do", "check", "interview"}

// SectionTitles maps section keys to their contract headings.
var SectionTitles = map[string]string{
	"why":       "Why it matters",
	"picture":   "Picture",
	"simply":    "💡 Understand it simply",
	"learn":     "Learn",
	"do":        "Do it",
	"check":     "Check yourself",
	"interview": "Interview angle",
}

var headingToKey = map[string]string{
	"why it matters":       "why",
	"picture":              "picture",
	"understand it simply": "simply",
	"learn":                "learn",
	"do it":                "do",
	"check yourself":       "check",
	"interview angle":      "interview",
}

// ---------------------------------------------------------------- markdown

var diagramsKey = parser.NewContextKey()

var md = goldmark.New(
	goldmark.WithExtensions(extension.Table, extension.Strikethrough, extension.Linkify),
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(),
		parser.WithASTTransformers(util.Prioritized(diagramTransformer{}, 100)),
	),
	goldmark.WithRendererOptions(
		renderer.WithNodeRenderers(util.Prioritized(diagramNodeRenderer{}, 100)),
	),
)

// RenderMarkdown renders trusted repo markdown to HTML (raw HTML disabled,
// GFM tables, strikethrough, linkify). Diagram embeds are left as images.
func RenderMarkdown(src string) template.HTML {
	return renderMD(src, nil)
}

func renderMD(src string, diagrams map[string]*Diagram) template.HTML {
	var buf bytes.Buffer
	pc := parser.NewContext()
	if diagrams != nil {
		pc.Set(diagramsKey, diagrams)
	}
	if err := md.Convert([]byte(src), &buf, parser.WithContext(pc)); err != nil {
		return template.HTML("<pre>" + html.EscapeString(src) + "</pre>")
	}
	return template.HTML(buf.String()) // #nosec: goldmark escapes, raw HTML off
}

var kindDiagram = ast.NewNodeKind("Diagram")

type diagramNode struct {
	ast.BaseBlock
	d *Diagram
}

func (n *diagramNode) Kind() ast.NodeKind { return kindDiagram }
func (n *diagramNode) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, map[string]string{"File": n.d.File}, nil)
}

type diagramTransformer struct{}

func (diagramTransformer) Transform(doc *ast.Document, _ text.Reader, pc parser.Context) {
	m, _ := pc.Get(diagramsKey).(map[string]*Diagram)
	if m == nil {
		return
	}
	var imgs []*ast.Image
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if img, ok := n.(*ast.Image); ok && entering {
			if _, ok := m[cleanEmbed(string(img.Destination))]; ok {
				imgs = append(imgs, img)
			}
		}
		return ast.WalkContinue, nil
	})
	for _, img := range imgs {
		dn := &diagramNode{d: m[cleanEmbed(string(img.Destination))]}
		p := img.Parent()
		if p != nil && p.Kind() == ast.KindParagraph && p.ChildCount() == 1 && p.Parent() != nil {
			p.Parent().ReplaceChild(p.Parent(), p, dn)
		} else if p != nil {
			p.ReplaceChild(p, img, dn)
		}
	}
}

type diagramNodeRenderer struct{}

func (diagramNodeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindDiagram, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(string(diagramFigure(n.(*diagramNode).d)))
		}
		return ast.WalkSkipChildren, nil
	})
}

// diagramFigure is the HTML for one embedded diagram.
func diagramFigure(d *Diagram) template.HTML {
	src := html.EscapeString(d.Source)
	switch {
	case strings.HasSuffix(d.File, ".mmd"):
		return template.HTML(`<figure class="diagram diagram-mermaid"><pre class="mermaid">` + src + `</pre></figure>` + "\n")
	case d.SVG != "":
		return template.HTML(`<figure class="diagram">` + string(d.SVG) + `</figure>` + "\n")
	default:
		return template.HTML(`<figure class="diagram diagram-source"><pre><code class="language-d2">` + src +
			`</code></pre><figcaption>Diagram source (install d2 to render)</figcaption></figure>` + "\n")
	}
}

func cleanEmbed(dest string) string {
	dest = strings.TrimSpace(dest)
	dest = strings.TrimPrefix(dest, "./")
	return dest
}

// ---------------------------------------------------------------- sections

type mdSection struct {
	Key     string // canonical key, "" for an unknown heading, "intro" for text before the first ##
	Heading string
	Line    int // 1-based line in body
	Body    string
}

// splitSections splits markdown at level-2 headings (outside code fences).
func splitSections(body string) []mdSection {
	lines := strings.Split(body, "\n")
	cur := mdSection{Key: "intro", Line: 1}
	var out []mdSection
	var buf []string
	fence := ""
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			buf = append(buf, ln)
			continue
		}
		if strings.HasPrefix(t, "```") {
			fence = "```"
		} else if strings.HasPrefix(t, "~~~") {
			fence = "~~~"
		}
		if fence == "" && strings.HasPrefix(ln, "## ") {
			cur.Body = strings.Join(buf, "\n")
			out = append(out, cur)
			h := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(ln[3:]), "#"))
			cur = mdSection{Key: headingKey(h), Heading: h, Line: i + 1}
			buf = nil
			continue
		}
		buf = append(buf, ln)
	}
	cur.Body = strings.Join(buf, "\n")
	out = append(out, cur)
	if strings.TrimSpace(out[0].Body) == "" {
		out = out[1:]
	}
	return out
}

// renderLesson fills l.HTML and l.Sections. Unknown ## sections are folded
// into the preceding canonical section (heading kept).
func renderLesson(l *Lesson) {
	dm := make(map[string]*Diagram, len(l.Diagrams))
	for i := range l.Diagrams {
		dm[l.Diagrams[i].File] = &l.Diagrams[i]
	}
	l.HTML = renderMD(l.Body, dm)
	l.Sections = map[string]template.HTML{}
	parts := map[string]*strings.Builder{}
	var order []string
	last := ""
	for _, s := range splitSections(l.Body) {
		key := s.Key
		text := s.Body
		if key == "" { // unknown heading: keep it with the previous section
			key = last
			if key == "" {
				key = "intro"
			}
			text = "## " + s.Heading + "\n" + s.Body
		}
		b := parts[key]
		if b == nil {
			b = &strings.Builder{}
			parts[key] = b
			order = append(order, key)
		}
		b.WriteString(text)
		b.WriteString("\n")
		last = key
	}
	for _, k := range order {
		l.Sections[k] = renderMD(parts[k].String(), dm)
	}
}

// ---------------------------------------------------------------- d2

// d2Renderer renders D2 source to SVG through the d2 CLI, with an in-memory
// cache (shared by all loads in the process) and an optional disk cache.
type d2Renderer struct {
	bin      string
	cacheDir string
	timeout  time.Duration
}

var (
	svgCacheMu sync.Mutex
	svgCache   = map[string]string{}
)

func newD2Renderer(opts Options) *d2Renderer {
	r := &d2Renderer{cacheDir: opts.CacheDir, timeout: opts.D2Timeout}
	if r.timeout <= 0 {
		r.timeout = 10 * time.Second
	}
	if opts.NoD2 {
		return r
	}
	if opts.D2Path != "" {
		if st, err := os.Stat(opts.D2Path); err == nil && !st.IsDir() {
			r.bin = opts.D2Path
		}
	} else if p, err := exec.LookPath("d2"); err == nil {
		r.bin = p
	}
	return r
}

func (r *d2Renderer) available() bool { return r != nil && r.bin != "" }

// d2Pad is the white margin around a diagram. D2's default of 100px on each
// side costs width that the labels need; the figure has its own padding.
const d2Pad = "--pad=8"

func d2Key(src string) string {
	h := sha256.Sum256([]byte("fit1450\x00" + d2Pad + "\x00" + src))
	return hex.EncodeToString(h[:])
}

// render returns sanitised SVG, or "" and an error.
func (r *d2Renderer) render(src string) (string, error) {
	if !r.available() {
		return "", errNoD2
	}
	key := d2Key(src)
	svgCacheMu.Lock()
	if s, ok := svgCache[key]; ok {
		svgCacheMu.Unlock()
		return s, nil
	}
	svgCacheMu.Unlock()
	if r.cacheDir != "" {
		if b, err := os.ReadFile(filepath.Join(r.cacheDir, key+".svg")); err == nil && len(b) > 0 {
			s := string(b)
			svgCachePut(key, s)
			return s, nil
		}
	}
	out, err := r.fit(src)
	if err != nil {
		return "", err
	}
	s := sanitizeSVG(out)
	if s == "" {
		return "", errors.New("d2 produced no SVG")
	}
	svgCachePut(key, s)
	if r.cacheDir != "" {
		if err := os.MkdirAll(r.cacheDir, 0o755); err == nil {
			tmp := filepath.Join(r.cacheDir, key+".svg.tmp")
			if os.WriteFile(tmp, []byte(s), 0o644) == nil {
				_ = os.Rename(tmp, filepath.Join(r.cacheDir, key+".svg"))
			}
		}
	}
	return s, nil
}

var errNoD2 = errors.New("d2 not available")

func svgCachePut(k, v string) {
	svgCacheMu.Lock()
	svgCache[k] = v
	svgCacheMu.Unlock()
}

// fitWidth is the widest diagram that is still readable when the page scales
// it down to the lesson column (about 1090px, so text stays near 12px).
const fitWidth = 1450

var (
	reDirection = regexp.MustCompile(`(?m)^direction:[ \t]*(right|left|down|up)\b`)
	reViewWidth = regexp.MustCompile(`viewBox="[-\d.]+ [-\d.]+ ([\d.]+) `)
)

// fit renders src as written. When that is too wide for the page it tries the
// other direction, then the ELK layout, and keeps the first that fits, or
// else the narrowest: a page scrolls down, not sideways.
func (r *d2Renderer) fit(src string) (string, error) {
	best, err := r.run(src, "dagre")
	if err != nil {
		return "", err
	}
	width := svgWidth(best)
	flipped := flipDirection(src)
	for _, c := range []struct{ src, layout string }{{flipped, "dagre"}, {flipped, "elk"}, {src, "elk"}} {
		if width <= fitWidth {
			break
		}
		if out, err := r.run(c.src, c.layout); err == nil {
			if w := svgWidth(out); w > 0 && w < width {
				best, width = out, w
			}
		}
	}
	return best, nil
}

// flipDirection turns a left-to-right diagram into a top-down one and back.
// D2 draws top-down when the source names no direction.
func flipDirection(src string) string {
	m := reDirection.FindStringSubmatchIndex(src)
	if m == nil {
		return "direction: right\n" + src
	}
	to := "right"
	if d := src[m[2]:m[3]]; d == "right" || d == "left" {
		to = "down"
	}
	return src[:m[2]] + to + src[m[3]:]
}

// svgWidth is the viewBox width of a rendered diagram, 0 if there is none.
func svgWidth(svg string) float64 {
	m := reViewWidth.FindStringSubmatch(svg)
	if m == nil {
		return 0
	}
	w, _ := strconv.ParseFloat(m[1], 64)
	return w
}

func (r *d2Renderer) run(src, layout string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.bin, "--layout="+layout, d2Pad, "-", "-")
	cmd.Stdin = strings.NewReader(src)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err == nil && bytes.Contains(stdout.Bytes(), []byte("<svg")) {
		return stdout.String(), nil
	}
	if ctx.Err() != nil {
		return "", fmt.Errorf("d2 timed out after %s", r.timeout)
	}
	if err != nil && isCompileError(stderr.String()) {
		return "", fmt.Errorf("d2: %s", firstLines(stderr.String(), 3))
	}
	// Older d2 builds without stdin/stdout support: use temp files.
	return r.runFiles(src, layout)
}

func isCompileError(s string) bool {
	return strings.Contains(s, "err:") || strings.Contains(s, "failed to compile")
}

func (r *d2Renderer) runFiles(src, layout string) (string, error) {
	dir, err := os.MkdirTemp("", "fs-d2-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "in.d2"), filepath.Join(dir, "out.svg")
	if err := os.WriteFile(in, []byte(src), 0o600); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.bin, "--layout="+layout, d2Pad, in, out)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("d2 timed out after %s", r.timeout)
		}
		return "", fmt.Errorf("d2: %s", firstLines(stderr.String(), 3))
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

func firstLines(s string, n int) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	if len(ls) > n {
		ls = ls[:n]
	}
	return strings.Join(ls, "; ")
}

var (
	reScript    = regexp.MustCompile(`(?is)<script\b.*?(</script\s*>|/>)`)
	reOnAttr    = regexp.MustCompile(`(?i)\s+on[a-z]+\s*=\s*("[^"]*"|'[^']*')`)
	reJSHref    = regexp.MustCompile(`(?i)(href\s*=\s*["'])\s*javascript:[^"']*`)
	reXMLProlog = regexp.MustCompile(`^\s*<\?xml[^>]*\?>\s*`)
)

// sanitizeSVG strips the XML prolog, <script> elements, on* handlers and
// javascript: links from d2 output so it can be inlined in HTML.
func sanitizeSVG(s string) string {
	s = reXMLProlog.ReplaceAllString(s, "")
	s = reScript.ReplaceAllString(s, "")
	s = reOnAttr.ReplaceAllString(s, "")
	s = reJSHref.ReplaceAllString(s, "${1}#")
	if i := strings.Index(s, "<svg"); i > 0 {
		s = s[i:]
	} else if i < 0 {
		return ""
	}
	return strings.TrimSpace(s)
}

// renderDiagrams renders every d2 diagram of the given lessons in parallel
// and returns a warning per failed diagram (only when d2 is available).
func renderDiagrams(r *d2Renderer, root string, lessons []*Lesson) []Problem {
	if !r.available() {
		return nil
	}
	type job struct {
		l *Lesson
		i int
	}
	var jobs []job
	for _, l := range lessons {
		for i := range l.Diagrams {
			if strings.HasSuffix(l.Diagrams[i].File, ".d2") {
				jobs = append(jobs, job{l, i})
			}
		}
	}
	var (
		mu    sync.Mutex
		probs []Problem
		wg    sync.WaitGroup
		sem   = make(chan struct{}, 4)
	)
	for _, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func(j job) {
			defer wg.Done()
			defer func() { <-sem }()
			d := &j.l.Diagrams[j.i]
			svg, err := r.render(d.Source)
			if err != nil {
				mu.Lock()
				probs = append(probs, Problem{Path: relPath(root, filepath.Join(j.l.Dir, d.File)), Severity: SevWarning, Msg: "diagram did not render: " + err.Error()})
				mu.Unlock()
				return
			}
			d.SVG = template.HTML(svg) // #nosec: sanitised d2 output
		}(j)
	}
	wg.Wait()
	return probs
}

// headingKey maps a "## ..." heading to its section key, ignoring case and any
// leading emoji or punctuation ("## 💡 Understand it simply" -> "simply").
func headingKey(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	h = strings.TrimLeftFunc(h, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return headingToKey[strings.TrimSpace(h)]
}
