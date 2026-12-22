// Package client is the HTTP client for the from-scratch server API
// (paths and types from backend/protocol).
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// Client talks to one server. Token may be empty for unauthenticated calls.
type Client struct {
	BaseURL   string
	Token     string
	HTTP      *http.Client
	UserAgent string
}

// New returns a client with a 30s timeout.
func New(baseURL, token, version string) *Client {
	return &Client{
		BaseURL:   strings.TrimRight(baseURL, "/"),
		Token:     token,
		HTTP:      &http.Client{Timeout: 30 * time.Second},
		UserAgent: "fromscratch-cli/" + version,
	}
}

// APIError is a non-2xx answer.
type APIError struct {
	Status      int
	Code        string // protocol.ErrorResponse.Error when the body is JSON
	Description string
	Body        string
}

func (e *APIError) Error() string {
	msg := e.Code
	if e.Description != "" {
		msg += ": " + e.Description
	}
	if msg == "" {
		msg = strings.TrimSpace(e.Body)
	}
	if len(msg) > 300 {
		msg = msg[:300] + "..."
	}
	if e.Status == http.StatusUnauthorized {
		return fmt.Sprintf("HTTP 401 unauthorized (run `fromscratch login`) %s", msg)
	}
	return fmt.Sprintf("HTTP %d %s", e.Status, msg)
}

// IsStatus reports whether err is an APIError with the given status.
func IsStatus(err error, status int) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Status == status
}

// LessonPath fills {id} and {name} in a protocol path template.
func LessonPath(tmpl, id, name string) string {
	p := strings.ReplaceAll(tmpl, "{id}", url.PathEscape(id))
	return strings.ReplaceAll(p, "{name}", url.PathEscape(name))
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// Raw performs a request and returns the body of a 2xx answer.
func (c *Client) Raw(ctx context.Context, method, path string, body any) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, rd)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		ae := &APIError{Status: resp.StatusCode, Body: string(b)}
		var er protocol.ErrorResponse
		if json.Unmarshal(b, &er) == nil {
			ae.Code, ae.Description = er.Error, er.Description
		}
		return nil, ae
	}
	return b, nil
}

// Do performs a JSON request; out may be nil.
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	b, err := c.Raw(ctx, method, path, body)
	if err != nil {
		return err
	}
	if out == nil || len(bytes.TrimSpace(b)) == 0 {
		return nil
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

// Me returns the logged-in user.
func (c *Client) Me(ctx context.Context) (*protocol.Me, error) {
	var me protocol.Me
	if err := c.Do(ctx, http.MethodGet, protocol.PathMe, nil, &me); err != nil {
		return nil, err
	}
	return &me, nil
}

// LabSpec fetches a lesson's lab.
func (c *Client) LabSpec(ctx context.Context, lessonID string) (*protocol.LabSpec, error) {
	var s protocol.LabSpec
	if err := c.Do(ctx, http.MethodGet, LessonPath(protocol.PathLessonLab, lessonID, ""), nil, &s); err != nil {
		return nil, err
	}
	if s.LessonID == "" {
		s.LessonID = lessonID
	}
	return &s, nil
}

// LabFile fetches a raw file from the lesson dir (starter, setup script).
func (c *Client) LabFile(ctx context.Context, lessonID, name string) ([]byte, error) {
	return c.Raw(ctx, http.MethodGet, LessonPath(protocol.PathLessonLabFile, lessonID, name), nil)
}

// MaxLabOutput is the most lab output sent to the server.
const MaxLabOutput = 16 << 10

// PostLabResult reports a lab run. Output is cut to its last 16 KiB.
func (c *Client) PostLabResult(ctx context.Context, lessonID string, r protocol.LabResultRequest) error {
	if len(r.Output) > MaxLabOutput {
		r.Output = "...(trimmed)\n" + r.Output[len(r.Output)-MaxLabOutput+20:]
	}
	return c.Do(ctx, http.MethodPost, LessonPath(protocol.PathLabResult, lessonID, ""), r, nil)
}

// State returns the learner snapshot (GET /api/state).
func (c *Client) State(ctx context.Context) (*protocol.State, error) {
	var s protocol.State
	if err := c.Do(ctx, http.MethodGet, protocol.PathState, nil, &s); err != nil {
		return nil, err
	}
	if s.Skills == nil {
		s.Skills = map[string]protocol.StateSkill{}
	}
	return &s, nil
}

// StateJSON is the snapshot as the server sent it, indented. The server knows
// more fields (streak, next part, due reviews) than protocol.State.
func (c *Client) StateJSON(ctx context.Context) ([]byte, error) {
	b, err := c.Raw(ctx, http.MethodGet, protocol.PathState, nil)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, bytes.TrimSpace(b), "", "  "); err != nil {
		return nil, fmt.Errorf("decode %s: %w", protocol.PathState, err)
	}
	return out.Bytes(), nil
}

func proposalPath(tmpl string, id int64) string {
	return strings.ReplaceAll(tmpl, "{id}", strconv.FormatInt(id, 10))
}

// AdminProposals lists proposals (owner only). status: open, approved,
// rejected or all ("" = open).
func (c *Client) AdminProposals(ctx context.Context, status string) ([]protocol.Proposal, error) {
	p := protocol.PathAdminProposals
	if status != "" {
		p += "?status=" + url.QueryEscape(status)
	}
	var l protocol.ProposalList
	if err := c.Do(ctx, http.MethodGet, p, nil, &l); err != nil {
		return nil, err
	}
	return l.Proposals, nil
}

// AdminProposal returns one proposal with its content (owner only).
func (c *Client) AdminProposal(ctx context.Context, id int64) (*protocol.Proposal, error) {
	var p protocol.Proposal
	if err := c.Do(ctx, http.MethodGet, proposalPath(protocol.PathAdminProposal, id), nil, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// DecideProposal approves or rejects a proposal (owner only).
func (c *Client) DecideProposal(ctx context.Context, id int64, status, note string) (*protocol.Proposal, error) {
	var p protocol.Proposal
	body := protocol.ProposalDecisionRequest{Status: status, Note: note}
	if err := c.Do(ctx, http.MethodPost, proposalPath(protocol.PathAdminProposalDecision, id), body, &p); err != nil {
		return nil, err
	}
	return &p, nil
}
