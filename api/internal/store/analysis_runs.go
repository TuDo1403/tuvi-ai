package store

import (
	"encoding/json"
	"time"

	"tuvi/internal/core/project"
)

const (
	AnalysisRunQueued      = "queued"
	AnalysisRunRunning     = "running"
	AnalysisRunDone        = "done"
	AnalysisRunError       = "error"
	AnalysisRunCancelled   = "cancelled"
	AnalysisRunInterrupted = "interrupted"
)

const (
	AnalysisRunStepQueued  = "queued"
	AnalysisRunStepRunning = "running"
	AnalysisRunStepDone    = "done"
	AnalysisRunStepError   = "error"
	AnalysisRunStepSkipped = "skipped"
)

// AnalysisRun is one durable agent job decoupled from any browser connection.
type AnalysisRun struct {
	ID                 string            `json:"id"`
	ChartID            string            `json:"chart_id"`
	EntityAddr         string            `json:"entity_addr"`
	Scope              string            `json:"scope"`
	Time               project.TimeCoord `json:"time"`
	Question           string            `json:"question"`
	Topic              string            `json:"topic"`
	RequestKey         string            `json:"request_key"`
	Status             string            `json:"status"`
	Error              string            `json:"error"`
	FinalSignature     string            `json:"final_signature"`
	ConversationID     string            `json:"conversation_id"`
	AssistantMessageID string            `json:"assistant_message_id"`
	WorkerID           string            `json:"worker_id"`
	LeaseUntil         *time.Time        `json:"lease_until,omitempty"`
	StartedAt          *time.Time        `json:"started_at,omitempty"`
	Attempts           int               `json:"attempts"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
	CompletedAt        *time.Time        `json:"completed_at,omitempty"`
}

// AnalysisRunInput is the write shape for a new durable run.
type AnalysisRunInput struct {
	ID                 string
	ChartID            string
	EntityAddr         string
	Scope              string
	Time               project.TimeCoord
	Question           string
	Topic              string
	RequestKey         string
	Status             string
	ConversationID     string
	AssistantMessageID string
}

// AnalysisRunStatusInput updates terminal or active run status.
type AnalysisRunStatusInput struct {
	ID             string
	Status         string
	Error          string
	FinalSignature string
	WorkerID       string
	LeaseFor       time.Duration
	Now            time.Time
}

// AnalysisRunClaimInput claims queued work for one worker lease.
type AnalysisRunClaimInput struct {
	WorkerID string
	LeaseFor time.Duration
	Now      time.Time
}

// AnalysisRunQueueDepth summarizes active run backlog.
type AnalysisRunQueueDepth struct {
	Queued  int `json:"queued"`
	Running int `json:"running"`
}

// AnalysisRunStep is one durable section checkpoint inside a full-chart run.
type AnalysisRunStep struct {
	RunID       string     `json:"run_id"`
	StepKey     string     `json:"step_key"`
	Status      string     `json:"status"`
	Scope       string     `json:"scope"`
	CacheKey    string     `json:"cache_key"`
	Error       string     `json:"error"`
	Attempt     int        `json:"attempt"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// AnalysisRunStepInput creates or updates a durable section checkpoint.
type AnalysisRunStepInput struct {
	RunID       string
	StepKey     string
	Status      string
	Scope       string
	CacheKey    string
	Error       string
	Attempt     int
	StartedAt   *time.Time
	CompletedAt *time.Time
}

// AnalysisRunStepsQuery filters section checkpoints for a run.
type AnalysisRunStepsQuery struct {
	RunID  string
	Status string
}

// LLMUsageEvent records one provider/model usage observation for routing and cost analysis.
type LLMUsageEvent struct {
	ID                    int64           `json:"id"`
	RunID                 string          `json:"run_id"`
	ProviderID            string          `json:"provider_id"`
	ModelID               string          `json:"model_id"`
	RequestKind           string          `json:"request_kind"`
	Status                string          `json:"status"`
	HTTPStatus            int             `json:"http_status"`
	ErrorType             string          `json:"error_type"`
	PromptTokens          int             `json:"prompt_tokens"`
	CompletionTokens      int             `json:"completion_tokens"`
	ReasoningTokens       int             `json:"reasoning_tokens"`
	CachedInputTokens     int             `json:"cached_input_tokens"`
	TotalTokens           int             `json:"total_tokens"`
	Estimated             bool            `json:"estimated"`
	PromptChars           int             `json:"prompt_chars"`
	CompletionChars       int             `json:"completion_chars"`
	LatencyMS             int64           `json:"latency_ms"`
	RateLimitRemaining    int             `json:"rate_limit_remaining"`
	RateLimitResetSeconds int             `json:"rate_limit_reset_seconds"`
	RawUsage              json.RawMessage `json:"raw_usage"`
	RawRateLimit          json.RawMessage `json:"raw_rate_limit"`
	CreatedAt             time.Time       `json:"created_at"`
}

// LLMUsageEventInput appends one provider usage observation.
type LLMUsageEventInput struct {
	RunID                 string
	ProviderID            string
	ModelID               string
	RequestKind           string
	Status                string
	HTTPStatus            int
	ErrorType             string
	PromptTokens          int
	CompletionTokens      int
	ReasoningTokens       int
	CachedInputTokens     int
	TotalTokens           int
	Estimated             bool
	PromptChars           int
	CompletionChars       int
	LatencyMS             int64
	RateLimitRemaining    int
	RateLimitResetSeconds int
	RawUsage              json.RawMessage
	RawRateLimit          json.RawMessage
}

// LLMUsageEventsQuery filters usage observations.
type LLMUsageEventsQuery struct {
	RunID string
	Limit int
}

// AnalysisRunEvent is one persisted SSE event for replay/resume.
type AnalysisRunEvent struct {
	RunID     string          `json:"run_id"`
	Seq       int64           `json:"seq"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
	Text      string          `json:"text"`
	CreatedAt time.Time       `json:"created_at"`
}

// AnalysisRunEventInput appends one normalized event to a run.
type AnalysisRunEventInput struct {
	RunID     string
	EventType string
	Payload   json.RawMessage
	Text      string
}

// AnalysisRunEventsQuery returns replay events with seq greater than AfterSeq.
type AnalysisRunEventsQuery struct {
	RunID    string
	AfterSeq int64
	Limit    int
}

// AnalysisRunsQuery returns recent runs for one chart.
type AnalysisRunsQuery struct {
	ChartID string
	Status  string
	Limit   int
}
