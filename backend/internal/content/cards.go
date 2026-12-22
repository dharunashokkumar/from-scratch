package content

import (
	"bytes"
	"html/template"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// This file cuts one lesson section into read cards. It works on the parsed
// markdown, so a code block, table or list is never cut, reference links keep
// working and a lead-in line ("The layers:") stays with the block it announces.

// Word limits of a card. A single block may be longer: blocks are never cut.
const (
	cardWords     = 180 // a card is closed before it grows past this
	cardWordsSoft = 260 // allowed when the alternative is a tiny card
	cardWordsTiny = 40
)

// Titles used where the lesson has no heading of its own.
const (
	titleTerms   = "The words behind the picture"
	titleOptions = "Side by side"
	titleWhatIf  = "What if?"
)

// mdDoc is one parsed section.
type mdDoc struct {
	src  []byte
	root ast.Node
}

// lessonIDs is shared by the sections of one lesson: heading ids stay unique
// and a diagram is shown once.
type lessonIDs struct {
	ids  parser.IDs
	seen map[string]bool
}

func newLessonIDs() *lessonIDs {
	return &lessonIDs{ids: parser.NewContext().IDs(), seen: map[string]bool{}}
}

func parseSection(src string, dm map[string]*Diagram, li *lessonIDs) *mdDoc {
	pc := parser.NewContext(parser.WithIDs(li.ids))
	pc.Set(diagramsKey, dm)
	d := &mdDoc{src: []byte(src)}
	d.root = md.Parser().Parse(text.NewReader(d.src), parser.WithContext(pc))
	var again []ast.Node
	_ = ast.Walk(d.root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if dn, ok := n.(*diagramNode); ok && entering {
			if li.seen[dn.d.File] {
				again = append(again, n)
			}
			li.seen[dn.d.File] = true
		}
		return ast.WalkContinue, nil
	})
	for _, n := range again {
		n.Parent().RemoveChild(n.Parent(), n)
	}
	return d
}

func (d *mdDoc) blocks() []ast.Node {
	var out []ast.Node
	for n := d.root.FirstChild(); n != nil; n = n.NextSibling() {
		out = append(out, n)
	}
	return out
}

func (d *mdDoc) render(blocks []ast.Node) template.HTML {
	var buf bytes.Buffer
	for _, b := range blocks {
		if err := md.Renderer().Render(&buf, d.src, b); err != nil {
			// Rendering to memory fails only on a renderer bug; show the text.
			buf.WriteString("<pre>" + template.HTMLEscapeString(d.plain(b)) + "</pre>")
		}
	}
	return template.HTML(buf.String()) // #nosec: goldmark escapes, raw HTML off
}

// plain is the readable text of a node, without markdown and diagrams.
func (d *mdDoc) plain(nodes ...ast.Node) string {
	var b strings.Builder
	for _, root := range nodes {
		_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if !entering {
				if n.Type() == ast.TypeBlock || n.Kind() == extast.KindTableCell {
					b.WriteByte('\n')
				}
				return ast.WalkContinue, nil
			}
			switch x := n.(type) {
			case *diagramNode, *ast.HTMLBlock, *ast.RawHTML:
				return ast.WalkSkipChildren, nil
			case *ast.Text:
				v := x.Segment.Value(d.src)
				if n.Parent() == nil || n.Parent().Kind() != ast.KindCodeSpan {
					v = util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(v)))
				}
				b.Write(v)
				if x.SoftLineBreak() || x.HardLineBreak() {
					b.WriteByte(' ')
				}
			case *ast.String:
				b.Write(x.Value)
			case *ast.AutoLink:
				b.Write(x.Label(d.src))
			case *ast.FencedCodeBlock, *ast.CodeBlock:
				ls := n.Lines()
				for i := 0; i < ls.Len(); i++ {
					s := ls.At(i)
					b.Write(s.Value(d.src))
				}
			}
			return ast.WalkContinue, nil
		})
	}
	return strings.TrimSpace(b.String())
}

// words counts what a person reads: tokens with a letter or digit in them, so
// table rules and arrows are free.
func words(s string) int {
	n := 0
	for _, f := range strings.Fields(s) {
		if strings.IndexFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------- packing

// unit is a run of blocks that must stay on one card.
type unit struct {
	blocks []ast.Node
	words  int
	fresh  bool // starts with a deep heading: prefer a new card
}

// units glues headings and lead-in lines to the block after them.
func (d *mdDoc) units(blocks []ast.Node) []unit {
	var out []unit
	open := false
	for _, b := range blocks {
		if !open {
			out = append(out, unit{fresh: b.Kind() == ast.KindHeading})
		}
		u := &out[len(out)-1]
		u.blocks = append(u.blocks, b)
		u.words += words(d.plain(b))
		open = d.leadsIn(b)
	}
	return out
}

func (d *mdDoc) leadsIn(b ast.Node) bool {
	switch b.Kind() {
	case ast.KindHeading:
		return true
	case ast.KindParagraph:
		if strings.HasSuffix(d.plain(b), ":") {
			return true
		}
		_, rest, ok := d.boldLead(b)
		return ok && !rest
	}
	return false
}

// cards packs blocks into read cards that all carry title; every card after
// the first has More set.
func (d *mdDoc) cards(title, head string, blocks []ast.Node) []Card {
	var (
		out []Card
		cur []ast.Node
		cw  int
		cu  int
	)
	flush := func() {
		if len(cur) == 0 {
			return
		}
		c := Card{Kind: CardRead, Title: title, HTML: d.render(cur), More: len(out) > 0, words: cw, units: cu}
		if len(out) == 0 {
			c.head = head
		}
		out = append(out, c)
		cur, cw, cu = nil, 0, 0
	}
	for _, u := range d.units(blocks) {
		sum := cw + u.words
		fits := sum <= cardWords || (sum <= cardWordsSoft && (cw < cardWordsTiny || u.words < cardWordsTiny))
		if cw > 0 && (!fits || (u.fresh && cw >= cardWords/3)) {
			flush()
		}
		cur = append(cur, u.blocks...)
		cw += u.words
		cu++
	}
	flush()
	if len(out) == 0 && head != "" { // a heading with nothing under it
		out = append(out, Card{Kind: CardRead, Title: title, head: head})
	}
	return out
}

// ---------------------------------------------------------------- headings

var (
	reNumber  = regexp.MustCompile(`^(?:\d+[.)]\s*|\d+(?:\.\d+)+\s+)`)
	reStep    = regexp.MustCompile(`(?i)^step\s+\d+\s*[.:)]\s*`)
	reLowWord = regexp.MustCompile(`^[a-z]+[ ,]`)
	reWhatIf  = regexp.MustCompile(`(?i)^(what if|what happens if|without|if|forget)\b`)
)

// cleanTitle turns the plain text of a heading into a title: no numbering, no
// leading emoji, no closing full stop or colon.
func cleanTitle(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.TrimLeftFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || (r > 0x2000 && !unicode.IsLetter(r) && !unicode.IsDigit(r))
	})
	s = reNumber.ReplaceAllString(s, "")
	if t := reStep.ReplaceAllString(s, ""); t != s && t != "" {
		s = t
		if reLowWord.MatchString(s) {
			s = strings.ToUpper(s[:1]) + s[1:]
		}
	}
	return strings.TrimSpace(strings.TrimRight(s, ".: "))
}

// headKey is what practice.yaml "after" is compared by: no number, no
// backticks or stars, any case.
func headKey(s string) string {
	s = strings.NewReplacer("`", "", "*", "").Replace(s)
	return strings.ToLower(cleanTitle(strings.TrimLeft(strings.TrimSpace(s), "# ")))
}

// boldLead reports the bold text a paragraph opens with ("**Step 1. Bytes.**
// Memory is ..."), after an optional emoji. rest is true when more text
// follows it; ok is false when the paragraph does not open like a heading.
func (d *mdDoc) boldLead(p ast.Node) (nodes []ast.Node, rest, ok bool) {
	if p.Kind() != ast.KindParagraph {
		return nil, false, false
	}
	c := p.FirstChild()
	for c != nil && c.Kind() == ast.KindText && words(d.plain(c)) == 0 {
		nodes = append(nodes, c)
		c = c.NextSibling()
	}
	e, isEm := c.(*ast.Emphasis)
	if !isEm || e.Level != 2 {
		return nil, false, false
	}
	nodes = append(nodes, c)
	bold := d.plain(e)
	next := c.NextSibling()
	lineEnds := next == nil
	if t, isText := next.(*ast.Text); isText && t.SoftLineBreak() && strings.TrimSpace(d.plain(t)) == "" {
		lineEnds = true
		nodes = append(nodes, next)
		next = next.NextSibling()
	}
	if !lineEnds && !strings.ContainsAny(bold[max(len(bold)-1, 0):], ".:?!") {
		return nil, false, false
	}
	return nodes, next != nil, true
}

// takeLead removes the bold lead from p and returns its text. keep is false
// when nothing is left of p.
func (d *mdDoc) takeLead(p ast.Node) (head string, keep, ok bool) {
	nodes, rest, ok := d.boldLead(p)
	if !ok {
		return "", true, false
	}
	head = d.plain(nodes...)
	for _, n := range nodes {
		p.RemoveChild(p, n)
	}
	if t, isText := p.FirstChild().(*ast.Text); isText {
		t.Segment = t.Segment.TrimLeftSpace(d.src)
	}
	return head, rest, true
}

// ---------------------------------------------------------------- learn

type chunk struct {
	head   string // raw heading text, "" for text before the first heading
	blocks []ast.Node
}

// learnChunks cuts "## Learn" at its ### headings, or, in lessons that have
// none, at paragraphs that open with a bold line.
func (d *mdDoc) learnChunks() []chunk {
	blocks := d.blocks()
	isHead := func(b ast.Node) bool {
		h, ok := b.(*ast.Heading)
		return ok && h.Level <= 3
	}
	bold := true
	for _, b := range blocks {
		if isHead(b) {
			bold = false
		}
	}
	out := []chunk{{}}
	for _, b := range blocks {
		if isHead(b) {
			out = append(out, chunk{head: d.plain(b)})
			continue
		}
		if bold {
			if head, keep, ok := d.takeLead(b); ok {
				out = append(out, chunk{head: head})
				if !keep {
					continue
				}
			}
		}
		c := &out[len(out)-1]
		c.blocks = append(c.blocks, b)
	}
	if len(out[0].blocks) == 0 {
		out = out[1:]
	}
	return out
}

func (d *mdDoc) learnCards(lessonTitle string) []Card {
	var out []Card
	for i, c := range d.learnChunks() {
		title := cleanTitle(c.head)
		if title == "" {
			title = lessonTitle
		}
		cs := d.cards(title, c.head, c.blocks)
		for j := range cs {
			cs[j].chunk = i + 1
		}
		out = append(out, cs...)
	}
	return out
}

// ---------------------------------------------------------------- simply

// simplyCards cuts "Understand it simply" into the picture with its terms, the
// options tables, the trace and the what-if line. explain holds the first two,
// trace the rest.
func (d *mdDoc) simplyCards() (explain, trace []Card) {
	var pic, opts, tr, whatIf []ast.Node
	cur := &pic
	for _, b := range d.blocks() {
		if strings.HasPrefix(d.plain(b), "🎬") {
			cur = &tr
		}
		*cur = append(*cur, b)
	}

	// The picture ends with its list of terms; what follows is the options.
	for i, b := range pic {
		if b.Kind() == ast.KindList {
			pic, opts = pic[:i+1], pic[i+1:]
			break
		}
	}
	// Closing paragraphs, from the first "What if ..." on.
	last := &tr
	if len(tr) == 0 {
		last = &opts
	}
	from := len(*last)
	for from > 0 && (*last)[from-1].Kind() == ast.KindParagraph && !strings.HasPrefix(d.plain((*last)[from-1]), "🎬") {
		from--
	}
	if from < len(*last) {
		at := len(*last) - 1
		for i := from; i < len(*last); i++ {
			if reWhatIf.MatchString(d.plain((*last)[i])) {
				at = i
				break
			}
		}
		*last, whatIf = (*last)[:at], (*last)[at:]
	}

	explain = d.pictureCards(pic)
	explain = append(explain, d.optionCards(opts)...)
	if len(tr) > 0 {
		title, head, body := d.lead(tr, "Step by step")
		trace = d.cards(title, head, body)
	}
	trace = append(trace, d.cards(titleWhatIf, "", whatIf)...)
	return explain, trace
}

// lead takes the bold line off the first block and makes it the title.
func (d *mdDoc) lead(blocks []ast.Node, fallback string) (title, head string, body []ast.Node) {
	if len(blocks) == 0 {
		return fallback, "", blocks
	}
	head, keep, ok := d.takeLead(blocks[0])
	if !ok {
		return fallback, "", blocks
	}
	if !keep {
		blocks = blocks[1:]
	}
	if title = cleanTitle(head); title == "" {
		title = fallback
	}
	return title, head, blocks
}

func (d *mdDoc) pictureCards(pic []ast.Node) []Card {
	title, head, body := d.lead(pic, "Real-life picture")
	n := len(body)
	if n > 1 && body[n-1].Kind() == ast.KindList && words(d.plain(body...)) > cardWordsSoft {
		from := n - 1
		if d.leadsIn(body[n-2]) && n > 2 {
			from--
		}
		return append(d.cards(title, head, body[:from]), d.cards(titleTerms, "", body[from:])...)
	}
	if words(d.plain(body...)) <= cardWordsSoft && n > 0 { // story and terms on one card
		return []Card{{Kind: CardRead, Title: title, head: head, HTML: d.render(body), words: words(d.plain(body...)), units: 1}}
	}
	return d.cards(title, head, body)
}

// optionCards gives every table its own title when a short line announces it.
func (d *mdDoc) optionCards(blocks []ast.Node) []Card {
	var out []Card
	var plain []ast.Node
	flush := func() {
		out = append(out, d.cards(titleOptions, "", plain)...)
		plain = nil
	}
	for _, u := range d.units(blocks) {
		if len(u.blocks) == 2 && u.blocks[0].Kind() == ast.KindParagraph {
			raw := d.plain(u.blocks[0])
			t := cleanTitle(raw)
			if len([]rune(t)) <= 70 && len(t) > 0 && !strings.Contains(t, ". ") {
				flush()
				out = append(out, d.cards(t, raw, u.blocks[1:])...)
				continue
			}
		}
		plain = append(plain, u.blocks...)
	}
	flush()
	return out
}
