package content

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Question types.
const (
	QuizMCQ   = "mcq"
	QuizShort = "short"
	QuizOrder = "order"
)

// ScoreQuiz scores one attempt. answers[i] is the raw form value for
// question i: mcq -> option index as a string, short -> free text,
// order -> comma-separated option indexes. Missing answers count as wrong.
// Question.Answer may be normalised (int / []string / []int, as the loader
// leaves it) or raw YAML values; both are accepted.
func ScoreQuiz(q *Quiz, answers []string) QuizResult {
	var res QuizResult
	if q == nil {
		return res
	}
	res.Total = len(q.Questions)
	res.PerQ = make([]QResult, len(q.Questions))
	for i := range q.Questions {
		qq := &q.Questions[i]
		given := ""
		if i < len(answers) {
			given = answers[i]
		}
		ok, want := scoreOne(qq, given)
		res.PerQ[i] = QResult{Correct: ok, Explain: qq.Explain, Want: want}
		if ok {
			res.Correct++
		}
	}
	if res.Total > 0 {
		res.Score = float64(res.Correct) / float64(res.Total)
	}
	return res
}

func scoreOne(q *Question, given string) (bool, string) {
	switch strings.ToLower(strings.TrimSpace(q.Type)) {
	case QuizMCQ:
		idx, ok := asInt(q.Answer)
		want := ""
		if ok && idx >= 0 && idx < len(q.Options) {
			want = q.Options[idx]
		} else if ok {
			want = strconv.Itoa(idx)
		}
		g, err := strconv.Atoi(strings.TrimSpace(given))
		return ok && err == nil && g == idx, want
	case QuizShort:
		accepted := append(asStrings(q.Answer), q.Accept...)
		want := ""
		if len(accepted) > 0 {
			want = accepted[0]
		}
		g := normText(given)
		if g == "" {
			return false, want
		}
		for _, a := range accepted {
			if normText(a) == g {
				return true, want
			}
		}
		return false, want
	case QuizOrder:
		order, ok := asInts(q.Answer)
		parts := make([]string, 0, len(order))
		for _, i := range order {
			if i >= 0 && i < len(q.Options) {
				parts = append(parts, q.Options[i])
			} else {
				parts = append(parts, strconv.Itoa(i))
			}
		}
		want := strings.Join(parts, " -> ")
		g, gok := parseIntList(given)
		if !ok || !gok || len(g) != len(order) {
			return false, want
		}
		for i := range g {
			if g[i] != order[i] {
				return false, want
			}
		}
		return true, want
	}
	return false, ""
}

// normText lower-cases, trims and collapses internal whitespace.
func normText(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

// normaliseQuestion converts Answer to int (mcq), []string (short) or
// []int (order). It returns an error description when that is impossible.
func normaliseQuestion(q *Question) error {
	q.Type = strings.ToLower(strings.TrimSpace(q.Type))
	switch q.Type {
	case QuizMCQ:
		i, ok := asInt(q.Answer)
		if !ok {
			return fmt.Errorf("mcq answer must be an option index, got %v", q.Answer)
		}
		q.Answer = i
	case QuizShort:
		s := asStrings(q.Answer)
		for _, a := range q.Accept {
			if strings.TrimSpace(a) != "" && !containsString(s, a) {
				s = append(s, a)
			}
		}
		if len(s) == 0 {
			return fmt.Errorf("short answer must be a non-empty string or list of strings")
		}
		q.Answer = s
	case QuizOrder:
		l, ok := asInts(q.Answer)
		if !ok || len(l) == 0 {
			return fmt.Errorf("order answer must be a list of option indexes, got %v", q.Answer)
		}
		q.Answer = l
	default:
		return fmt.Errorf("unknown question type %q (want mcq|short|order)", q.Type)
	}
	return nil
}

func asInt(v any) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case int64:
		return int(x), true
	case uint64:
		return int(x), true
	case float64:
		if x == math.Trunc(x) {
			return int(x), true
		}
	case string:
		i, err := strconv.Atoi(strings.TrimSpace(x))
		return i, err == nil
	}
	return 0, false
}

func asStrings(v any) []string {
	var out []string
	add := func(s string) {
		if strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	switch x := v.(type) {
	case string:
		add(x)
	case []string:
		for _, s := range x {
			add(s)
		}
	case []any:
		for _, e := range x {
			if e != nil {
				add(fmt.Sprint(e))
			}
		}
	case int, int64, float64, bool:
		add(fmt.Sprint(x))
	}
	return out
}

func asInts(v any) ([]int, bool) {
	switch x := v.(type) {
	case []int:
		return x, true
	case []any:
		out := make([]int, 0, len(x))
		for _, e := range x {
			i, ok := asInt(e)
			if !ok {
				return nil, false
			}
			out = append(out, i)
		}
		return out, true
	case string:
		return parseIntList(x)
	}
	return nil, false
}

func parseIntList(s string) ([]int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false
	}
	var out []int
	for _, p := range strings.Split(s, ",") {
		i, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, false
		}
		out = append(out, i)
	}
	return out, true
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
