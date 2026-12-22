// Package words counts and ranks words.
package words

import (
	"sort"
	"strings"
)

// WordCount returns how many times each word appears in text.
func WordCount(text string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(strings.ToLower(text)) {
		counts[w]++
	}
	return counts
}

// TopN returns the n most frequent words, highest count first, ties A-Z.
func TopN(counts map[string]int, n int) []string {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	return keys[:min(n, len(keys))]
}

// Dedupe returns xs without repeats, keeping first occurrences.
func Dedupe(xs []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// CapSteps records cap(s) each time append grows it.
func CapSteps(n int) []int {
	var s []int
	steps := []int{}
	last := 0
	for i := 0; i < n; i++ {
		s = append(s, i)
		if cap(s) != last {
			last = cap(s)
			steps = append(steps, last)
		}
	}
	return steps
}

// WithExtra returns a new slice: base then x, never touching base's array.
func WithExtra(base []int, x int) []int {
	out := make([]int, len(base), len(base)+1)
	copy(out, base)
	return append(out, x)
}
