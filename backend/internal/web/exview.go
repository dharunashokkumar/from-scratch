package web

import (
	"hash/fnv"
	"math/rand"
	"net/http"
	"strconv"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
)

// exView is everything the browser may know about an exercise before it is
// answered. It has no answer and no explanation on purpose: the templates
// cannot leak what they never get.
type exView struct {
	N       int // position among the exercises of the page; form field suffix
	ID      string
	Type    string
	Q       string
	Code    string
	Before  string // fill: the sentence around the blank
	After   string
	Options []string
	Left    []string // match: left side in file order
	Right   []string // match: right side, shuffled (see matchPerm)
}

func newExView(e *content.Exercise, n int) *exView {
	v := &exView{N: n, ID: e.ID, Type: e.Type, Q: e.Q, Code: strings.TrimRight(e.Code, "\n"), Options: e.Options}
	switch e.Type {
	case "fill":
		if b, a, ok := strings.Cut(e.Q, "___"); ok {
			v.Before, v.After = b, a
		} else {
			v.Before = e.Q + " "
		}
	case "match":
		perm := matchPerm(e.ID, len(e.Pairs))
		for _, p := range e.Pairs {
			v.Left = append(v.Left, p[0])
		}
		for _, i := range perm {
			v.Right = append(v.Right, e.Pairs[i][1])
		}
	}
	return v
}

// matchPerm is the order in which the right side of a match exercise is shown:
// shown position -> index in Pairs. It is stable per exercise and never the
// file order, so a position in the page says nothing about the right pair.
func matchPerm(id string, n int) []int {
	h := fnv.New64a()
	_, _ = h.Write([]byte("match:" + id))
	r := rand.New(rand.NewSource(int64(h.Sum64()))) // #nosec G404: a display order, not a secret
	perm := r.Perm(n)
	same := true
	for i, p := range perm {
		same = same && i == p
	}
	if same && n > 1 {
		perm = append(perm[1:], perm[0])
	}
	return perm
}

// serverRaw turns the raw answer the page sent into the form
// content.CheckExercise expects: for match, shown positions become indexes in
// Pairs. Everything else passes through, cut to a sane length.
func serverRaw(e *content.Exercise, raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) > 500 {
		raw = raw[:500]
	}
	if e.Type != "match" || raw == "" {
		return raw
	}
	perm := matchPerm(e.ID, len(e.Pairs))
	parts := strings.Split(raw, ",")
	for i, p := range parts {
		pos, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || pos < 0 || pos >= len(perm) {
			return ""
		}
		parts[i] = strconv.Itoa(perm[pos])
	}
	return strings.Join(parts, ",")
}

// formRaw reads the raw answer of exercise n from a plain form post: a<n>, or
// the select fields a<n>_1.. used for order and match when JavaScript is off.
func formRaw(r *http.Request, e *content.Exercise, n int) string {
	name := "a" + strconv.Itoa(n)
	if v := strings.TrimSpace(r.PostFormValue(name)); v != "" {
		return v
	}
	count := 0
	switch e.Type {
	case "order":
		count = len(e.Options)
	case "match":
		count = len(e.Pairs)
	default:
		return ""
	}
	parts := make([]string, 0, count)
	for p := 1; p <= count; p++ {
		x := strings.TrimSpace(r.PostFormValue(name + "_" + strconv.Itoa(p)))
		if x == "" {
			return ""
		}
		parts = append(parts, x)
	}
	return strings.Join(parts, ",")
}

// cardView is one screen of the player.
type cardView struct {
	N     int // 1-based
	Card  *content.Card
	Ex    *exView
	Kind  string
	Title string
}

func cardViews(p *content.Part) (cards []cardView, exs []*content.Exercise) {
	for i := range p.Cards {
		c := &p.Cards[i]
		v := cardView{N: i + 1, Card: c, Kind: c.Kind, Title: c.Title}
		if c.Exercise != nil {
			v.Ex = newExView(c.Exercise, len(exs))
			exs = append(exs, c.Exercise)
		}
		cards = append(cards, v)
	}
	return cards, exs
}
