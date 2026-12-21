// Package protocol holds the wire types shared by the server and the
// `fromscratch` CLI. It is public (not internal) so cli/ can import it.
package protocol

// ---- Endpoints ----
const (
	PathHealth        = "/healthz"
	PathDeviceCode    = "/api/device/code"               // POST DeviceCodeRequest -> DeviceCodeResponse
	PathDeviceToken   = "/api/device/token"              // POST DeviceTokenRequest -> TokenResponse | ErrorResponse(400)
	PathDeviceVerify  = "/device"                        // browser page, ?code=USER-CODE
	PathMe            = "/api/me"                        // GET (bearer) -> Me
	PathAgentWS       = "/api/agent/ws"                  // GET upgrade (bearer)
	PathLessonLab     = "/api/lessons/{id}/lab"          // GET (bearer) -> LabSpec
	PathLessonLabFile = "/api/lessons/{id}/files/{name}" // GET raw file from the lesson dir (starter, setup scripts)
	PathLabResult     = "/api/lessons/{id}/lab/result"   // POST (bearer) LabResultRequest -> 204
	PathMCP           = "/mcp"                           // streamable HTTP MCP (bearer)
)

// Device-code errors (RFC 8628 names).
const (
	ErrAuthorizationPending = "authorization_pending"
	ErrSlowDown             = "slow_down"
	ErrAccessDenied         = "access_denied"
	ErrExpiredToken         = "expired_token"
)

type DeviceCodeRequest struct {
	ClientName string `json:"client_name"`
}

type DeviceCodeResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"` // seconds
	Interval                int    `json:"interval"`   // seconds between polls
}

type DeviceTokenRequest struct {
	DeviceCode string `json:"device_code"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"` // "Bearer"
	User        Me     `json:"user"`
}

type ErrorResponse struct {
	Error       string `json:"error"`
	Description string `json:"error_description,omitempty"`
}

type Me struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

// ---- Agent WebSocket (JSON text frames) ----

const (
	MsgHello  = "hello"  // agent -> server, first frame
	MsgJob    = "job"    // server -> agent
	MsgCancel = "cancel" // server -> agent
	MsgOutput = "output" // agent -> server
	MsgDone   = "done"   // agent -> server
	MsgPing   = "ping"   // either way
	MsgPong   = "pong"
)

type ServerMsg struct {
	Type  string  `json:"type"`
	Job   *JobMsg `json:"job,omitempty"`
	JobID int64   `json:"job_id,omitempty"`
}

type JobMsg struct {
	ID       int64  `json:"id"`
	Kind     string `json:"kind"`
	LessonID string `json:"lesson_id,omitempty"`
	Prompt   string `json:"prompt"`
}

type AgentMsg struct {
	Type      string `json:"type"`
	JobID     int64  `json:"job_id,omitempty"`
	Chunk     string `json:"chunk,omitempty"`
	Status    string `json:"status,omitempty"` // done: "done" | "failed"
	Error     string `json:"error,omitempty"`
	Version   string `json:"version,omitempty"`   // hello
	Workspace string `json:"workspace,omitempty"` // hello: absolute path of learner workspace
}

// ---- Labs ----

// LabSpec mirrors lab.yaml (see docs/CONTRACT.md).
type LabSpec struct {
	LessonID      string    `json:"lesson_id"`
	ID            string    `json:"id"`
	Title         string    `json:"title,omitempty"`
	Kind          string    `json:"kind"`
	Env           string    `json:"env"`
	Steps         []LabStep `json:"steps"`
	Starter       string    `json:"starter,omitempty"`
	StarterSource string    `json:"starter_source,omitempty"`
	Tests         []LabTest `json:"tests,omitempty"`
	Setup         string    `json:"setup,omitempty"`
	Goal          string    `json:"goal,omitempty"`
	Check         string    `json:"check,omitempty"`
	Compile       string    `json:"compile,omitempty"` // cpp: e.g. "g++ -std=c++20 -O2 -Wall -o main main.cpp"; run without a shell, first word must be g++
	IO            string    `json:"io,omitempty"`      // cpp: input/output format, plain text
	Bugs          int       `json:"bugs,omitempty"`    // bug-squash labs: planted bug count
	// Linux/break-fix extras (see docs/requests/content-linux.md).
	Hints            []string `json:"hints,omitempty"`    // revealed one at a time
	Rubric           []string `json:"rubric,omitempty"`   // what a good fix/answer shows
	Solution         string   `json:"solution,omitempty"` // break-fix reference fix; CLI shows it only after failed attempts
	TimeLimitMinutes int      `json:"time_limit_minutes,omitempty"`
	Needs            []string `json:"needs,omitempty"` // extra container capabilities, e.g. NET_ADMIN
	MayPassEarly     bool     `json:"may_pass_early,omitempty"`
	Tools            []string `json:"tools,omitempty"`
	GoalAfterSteps   bool     `json:"goal_after_steps,omitempty"`
}

type LabStep struct {
	Prompt   string   `json:"prompt"`
	Hint     string   `json:"hint,omitempty"`
	Check    string   `json:"check"`
	Solution string   `json:"solution,omitempty"` // shown by the CLI only after failed checks
	Internet bool     `json:"internet,omitempty"` // step needs network access
	Rubric   []string `json:"rubric,omitempty"`   // self-review list; the CLI shows it only after the step passes
}

type LabTest struct {
	Name     string `json:"name,omitempty"`
	Input    string `json:"input"`
	Expected string `json:"expected"`
}

type LabResultRequest struct {
	LabID       string `json:"lab_id"`
	Passed      bool   `json:"passed"`
	StepsPassed int    `json:"steps_passed"`
	StepsTotal  int    `json:"steps_total"`
	Output      string `json:"output"` // trimmed to 16 KiB by the CLI
}

// ---- Learner state (fromscratch state; same JSON as the MCP my_state summary) ----

const (
	PathState = "/api/state" // GET (bearer) -> State
)

// State is the learner snapshot the workspace hook caches to
// learner/state/my_state.json.
type State struct {
	Now              StateNow              `json:"now"`
	Skills           map[string]StateSkill `json:"skills"`
	PendingProposals int                   `json:"pending_proposals"` // open proposals by this learner
}

type StateNow struct {
	Track    string `json:"track"`
	Lesson   string `json:"lesson"`
	Goal     string `json:"goal"`     // not tracked server-side yet: ""
	Deadline string `json:"deadline"` // not tracked server-side yet: ""
}

type StateSkill struct {
	Level         int    `json:"level"`   // 0-4
	Updated       string `json:"updated"` // YYYY-MM-DD (UTC), "" if never
	EvidenceCount int    `json:"evidence_count"`
}

// ---- Admin: proposal review (owner only) ----

const (
	PathAdminProposals        = "/api/admin/proposals"               // GET ?status=open|approved|rejected|all -> ProposalList
	PathAdminProposal         = "/api/admin/proposals/{id}"          // GET -> Proposal (with content)
	PathAdminProposalDecision = "/api/admin/proposals/{id}/decision" // POST ProposalDecisionRequest -> Proposal
)

// Proposal is a learner's propose_change as the owner reviews it. All text
// fields are untrusted learner/agent input.
type Proposal struct {
	ID          int64   `json:"id"`
	UserID      int64   `json:"user_id"`
	Author      string  `json:"author,omitempty"` // author's email
	Kind        string  `json:"kind"`
	Target      string  `json:"target"`
	Content     string  `json:"content,omitempty"` // only in the single-proposal answers
	ContentSize int     `json:"content_size"`      // bytes
	Reason      string  `json:"reason"`
	Status      string  `json:"status"`
	ReviewerID  *int64  `json:"reviewer_id,omitempty"`
	ReviewNote  string  `json:"review_note,omitempty"`
	CreatedAt   string  `json:"created_at"`           // RFC 3339
	DecidedAt   *string `json:"decided_at,omitempty"` // RFC 3339
}

type ProposalList struct {
	Proposals []Proposal `json:"proposals"`
}

type ProposalDecisionRequest struct {
	Status string `json:"status"` // approved | rejected
	Note   string `json:"note,omitempty"`
}
