package agent

import (
	"encoding/json"
	"strings"
)

// streamParser turns `claude -p --output-format stream-json --verbose` lines
// into text chunks for the website. Lines that are not JSON are passed
// through verbatim, so an unexpected output format still reaches the learner.
type streamParser struct {
	sawDelta   bool // text already streamed via stream_event deltas
	emitted    bool // any assistant text sent
	lastNL     bool
	GotResult  bool
	IsError    bool
	ResultText string
}

type streamEvent struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	Message *struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
			Name string `json:"name"`
		} `json:"content"`
	} `json:"message"`
	Event *struct {
		Type  string `json:"type"`
		Delta *struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"delta"`
	} `json:"event"`
	Result  string `json:"result"`
	IsError bool   `json:"is_error"`
}

func (p *streamParser) out(chunks []string, s string) []string {
	if s == "" {
		return chunks
	}
	p.lastNL = strings.HasSuffix(s, "\n")
	return append(chunks, s)
}

// Line handles one stdout line (without the trailing newline).
func (p *streamParser) Line(line string) []string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return nil
	}
	var ev streamEvent
	if trimmed[0] != '{' || json.Unmarshal([]byte(trimmed), &ev) != nil || ev.Type == "" {
		return p.out(nil, line+"\n")
	}
	var chunks []string
	switch ev.Type {
	case "stream_event":
		if ev.Event != nil && ev.Event.Delta != nil && ev.Event.Delta.Type == "text_delta" && ev.Event.Delta.Text != "" {
			p.sawDelta, p.emitted = true, true
			chunks = p.out(chunks, ev.Event.Delta.Text)
		}
	case "assistant":
		if ev.Message == nil {
			return nil
		}
		for _, c := range ev.Message.Content {
			switch c.Type {
			case "text":
				if p.sawDelta || c.Text == "" {
					continue
				}
				if p.emitted && !p.lastNL {
					chunks = p.out(chunks, "\n\n")
				}
				p.emitted = true
				chunks = p.out(chunks, c.Text)
			case "tool_use":
				pre := ""
				if p.emitted && !p.lastNL {
					pre = "\n"
				}
				chunks = p.out(chunks, pre+"[tool: "+c.Name+"]\n")
			}
		}
		p.sawDelta = false
	case "result":
		p.GotResult, p.IsError, p.ResultText = true, ev.IsError, ev.Result
		if !p.emitted && ev.Result != "" && !ev.IsError {
			p.emitted = true
			chunks = p.out(chunks, ev.Result)
		}
	}
	return chunks
}
