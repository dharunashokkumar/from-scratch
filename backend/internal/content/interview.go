package content

import (
	"fmt"
	"regexp"
	"strings"
)

// Interview modes.
const (
	ModeNoAI   = "no-ai"
	ModeAIPair = "ai-pair"
)

var (
	reQHead     = regexp.MustCompile(`^###\s+Q:\s*(.*?)\s*$`)
	reModeLine  = regexp.MustCompile(`(?i)^\*\*Mode:?\*\*:?\s*(.*?)\s*$`)
	reFollowUps = regexp.MustCompile(`(?i)^\*\*Follow-?ups:?\*\*:?\s*$`)
	reListItem  = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+(.*\S)\s*$`)
)

// interviewBlock is one parsed "### Q:" block plus its raw answer and the
// 1-based line of its heading (for validation messages).
type interviewBlock struct {
	Q         InterviewQ
	RawAnswer string
	Line      int
	HasMode   bool
}

// ParseInterview parses interview.md into its question blocks. Text before
// the first "### Q:" heading (e.g. a title) is ignored.
func ParseInterview(src string) []InterviewQ {
	blocks := parseInterviewBlocks(src)
	out := make([]InterviewQ, len(blocks))
	for i, b := range blocks {
		out[i] = b.Q
	}
	return out
}

func parseInterviewBlocks(src string) []interviewBlock {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(src, "\n")
	var (
		out    []interviewBlock
		cur    *interviewBlock
		answer []string
		state  int // 0 answer, 1 follow-ups
		fence  string
	)
	flush := func() {
		if cur == nil {
			return
		}
		cur.RawAnswer = strings.TrimSpace(strings.Join(answer, "\n"))
		if cur.RawAnswer != "" {
			cur.Q.Answer = RenderMarkdown(cur.RawAnswer)
		}
		out = append(out, *cur)
		cur, answer, state = nil, nil, 0
	}
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			if cur != nil && state == 0 {
				answer = append(answer, ln)
			}
			continue
		}
		if m := reQHead.FindStringSubmatch(ln); m != nil {
			flush()
			cur = &interviewBlock{Q: InterviewQ{Question: m[1]}, Line: i + 1}
			continue
		}
		if cur == nil {
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
		}
		if fence == "" {
			if m := reModeLine.FindStringSubmatch(t); m != nil && !cur.HasMode {
				cur.HasMode = true
				cur.Q.Mode = strings.ToLower(strings.Trim(m[1], " `*_"))
				continue
			}
			if reFollowUps.MatchString(t) {
				state = 1
				continue
			}
		}
		if state == 1 {
			if m := reListItem.FindStringSubmatch(ln); m != nil {
				cur.Q.FollowUps = append(cur.Q.FollowUps, m[1])
			}
			continue
		}
		answer = append(answer, ln)
	}
	flush()
	return out
}

// validateInterview checks parsed blocks; path is relative to the content root.
func validateInterview(path string, blocks []interviewBlock) []Problem {
	var ps []Problem
	if len(blocks) == 0 {
		return []Problem{{path, SevError, "no \"### Q:\" blocks found"}}
	}
	for _, b := range blocks {
		at := fmt.Sprintf("line %d: ", b.Line)
		if strings.TrimSpace(b.Q.Question) == "" {
			ps = append(ps, Problem{path, SevError, at + "empty question"})
		}
		switch {
		case !b.HasMode:
			ps = append(ps, Problem{path, SevError, at + "missing **Mode:** no-ai|ai-pair"})
		case b.Q.Mode != ModeNoAI && b.Q.Mode != ModeAIPair:
			ps = append(ps, Problem{path, SevError, at + fmt.Sprintf("mode %q must be no-ai or ai-pair", b.Q.Mode)})
		}
		if b.RawAnswer == "" {
			ps = append(ps, Problem{path, SevError, at + "missing model answer"})
		}
		if len(b.Q.FollowUps) == 0 {
			ps = append(ps, Problem{path, SevWarning, at + "no **Follow-ups:** list"})
		}
	}
	return ps
}
