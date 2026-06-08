package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"tuvi/internal/core/project"
)

const (
	AnalysisStatusDraft = "draft"
	AnalysisStatusFinal = "final"
)

// AnalysisRepository stores reusable analysis sections and per-chart links.
type AnalysisRepository interface {
	UpsertAnalysis(context.Context, AnalysisInput) (AnalysisSection, error)
	GetAnalysis(context.Context, AnalysisQuery) ([]AnalysisSection, error)
	GetAnalysisBySignature(context.Context, string) (AnalysisSection, bool, error)
}

// AnalysisRunRepository stores durable agent runs and replayable stream events.
type AnalysisRunRepository interface {
	CreateAnalysisRun(context.Context, AnalysisRunInput) (AnalysisRun, error)
	GetAnalysisRun(context.Context, string) (AnalysisRun, bool, error)
	GetActiveAnalysisRun(context.Context, string, string) (AnalysisRun, bool, error)
	UpdateAnalysisRunStatus(context.Context, AnalysisRunStatusInput) (AnalysisRun, error)
	AppendAnalysisRunEvent(context.Context, AnalysisRunEventInput) (AnalysisRunEvent, error)
	ListAnalysisRunEvents(context.Context, AnalysisRunEventsQuery) ([]AnalysisRunEvent, error)
	ListAnalysisRuns(context.Context, AnalysisRunsQuery) ([]AnalysisRun, error)
}

// AnalysisConversationRepository stores persisted chat-style analysis threads.
type AnalysisConversationRepository interface {
	CreateConversation(context.Context, AnalysisConversationInput) (AnalysisConversation, error)
	GetConversation(context.Context, string) (AnalysisConversation, bool, error)
	ListConversations(context.Context, AnalysisConversationsQuery) ([]AnalysisConversation, error)
	CreateMessage(context.Context, AnalysisMessageInput) (AnalysisMessage, error)
	UpdateMessage(context.Context, AnalysisMessageUpdateInput) (AnalysisMessage, error)
	ListMessages(context.Context, AnalysisMessagesQuery) ([]AnalysisMessage, error)
}

// AnalysisRef points a generated section back to chart, graph, rule, or knowledge evidence.
type AnalysisRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// AnalysisInput is the write shape for one durable entity-scoped analysis section.
type AnalysisInput struct {
	Signature  string            `json:"signature"`
	ChartID    string            `json:"chart_id"`
	EntityAddr string            `json:"entity_addr"`
	Scope      string            `json:"scope"`
	Time       project.TimeCoord `json:"time"`
	Locale     string            `json:"locale"`
	Model      string            `json:"model"`
	Title      string            `json:"title"`
	Markdown   string            `json:"markdown"`
	Refs       []AnalysisRef     `json:"refs"`
	Trace      json.RawMessage   `json:"trace"`
	Status     string            `json:"status"`
}

// AnalysisSection is a stored entity-scoped analysis section.
type AnalysisSection struct {
	Signature  string            `json:"signature"`
	ChartID    string            `json:"chart_id"`
	EntityAddr string            `json:"entity_addr"`
	Scope      string            `json:"scope"`
	Time       project.TimeCoord `json:"time"`
	Locale     string            `json:"locale"`
	Model      string            `json:"model"`
	Title      string            `json:"title"`
	Markdown   string            `json:"markdown"`
	Refs       []AnalysisRef     `json:"refs"`
	Trace      json.RawMessage   `json:"trace"`
	Status     string            `json:"status"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

const (
	AnalysisRunQueued      = "queued"
	AnalysisRunRunning     = "running"
	AnalysisRunDone        = "done"
	AnalysisRunError       = "error"
	AnalysisRunCancelled   = "cancelled"
	AnalysisRunInterrupted = "interrupted"
)

const (
	AnalysisConversationActive   = "active"
	AnalysisConversationArchived = "archived"

	AnalysisMessageRoleUser      = "user"
	AnalysisMessageRoleAssistant = "assistant"

	AnalysisMessagePending = "pending"
	AnalysisMessageFinal   = "final"
	AnalysisMessageError   = "error"
)

// AnalysisConversation is one persisted workspace thread for a chart.
type AnalysisConversation struct {
	ID         string    `json:"id"`
	ChartID    string    `json:"chart_id"`
	EntityAddr string    `json:"entity_addr"`
	Target     string    `json:"target"`
	Title      string    `json:"title"`
	Subtitle   string    `json:"subtitle"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// AnalysisConversationInput is the write shape for a persisted conversation.
type AnalysisConversationInput struct {
	ID         string
	ChartID    string
	EntityAddr string
	Target     string
	Title      string
	Subtitle   string
	Status     string
}

// AnalysisConversationsQuery returns recent conversations for a chart.
type AnalysisConversationsQuery struct {
	ChartID string
	Status  string
	Limit   int
}

// AnalysisMessage is one ordered turn in a persisted conversation.
type AnalysisMessage struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	RunID          string    `json:"run_id"`
	Role           string    `json:"role"`
	Title          string    `json:"title"`
	Markdown       string    `json:"markdown"`
	Status         string    `json:"status"`
	Seq            int64     `json:"seq"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// AnalysisMessageInput is the write shape for a new conversation message.
type AnalysisMessageInput struct {
	ID             string
	ConversationID string
	RunID          string
	Role           string
	Title          string
	Markdown       string
	Status         string
}

// AnalysisMessageUpdateInput updates mutable fields for one message.
type AnalysisMessageUpdateInput struct {
	ID       string
	RunID    string
	Title    string
	Markdown string
	Status   string
}

// AnalysisMessagesQuery returns ordered messages for a conversation.
type AnalysisMessagesQuery struct {
	ConversationID string
	Limit          int
}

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

// AnalysisQuery filters sections for a chart and optional entity/scope/time coordinates.
type AnalysisQuery struct {
	ChartID    string
	EntityAddr string
	Scope      string
	Time       project.TimeCoord
	Status     string
}

// AnalysisSignatureInput is the deterministic signature material for content-addressed analysis.
type AnalysisSignatureInput struct {
	ChartID       string            `json:"chart_id"`
	EntityAddr    string            `json:"entity_addr"`
	Scope         string            `json:"scope"`
	Time          project.TimeCoord `json:"time"`
	Locale        string            `json:"locale"`
	ConventionRev string            `json:"convention_rev"`
	EngineVersion string            `json:"engine_ver"`
	PromptVersion string            `json:"prompt_ver"`
	Model         string            `json:"model"`
	GraphHash     string            `json:"graph_hash"`
	Extra         map[string]string `json:"extra,omitempty"`
}

// AnalysisSignature returns a stable hex SHA-256 over the signature input.
func AnalysisSignature(input AnalysisSignatureInput) string {
	data, _ := json.Marshal(input)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func normalizeAnalysisInput(input AnalysisInput) (AnalysisInput, error) {
	input.Signature = strings.TrimSpace(sanitizeAnalysisString(input.Signature))
	input.ChartID = strings.TrimSpace(sanitizeAnalysisString(input.ChartID))
	input.EntityAddr = strings.TrimSpace(sanitizeAnalysisString(input.EntityAddr))
	input.Scope = strings.TrimSpace(sanitizeAnalysisString(input.Scope))
	input.Locale = strings.TrimSpace(sanitizeAnalysisString(input.Locale))
	input.Model = strings.TrimSpace(sanitizeAnalysisString(input.Model))
	input.Title = strings.TrimSpace(sanitizeAnalysisString(input.Title))
	input.Markdown = sanitizeAnalysisString(input.Markdown)
	input.Status = strings.TrimSpace(sanitizeAnalysisString(input.Status))
	for i := range input.Refs {
		input.Refs[i].Kind = sanitizeAnalysisString(input.Refs[i].Kind)
		input.Refs[i].ID = sanitizeAnalysisString(input.Refs[i].ID)
	}
	if input.Signature == "" {
		return AnalysisInput{}, fmt.Errorf("store: analysis signature is required")
	}
	if input.ChartID == "" {
		return AnalysisInput{}, fmt.Errorf("store: chart_id is required")
	}
	if input.EntityAddr == "" {
		return AnalysisInput{}, fmt.Errorf("store: entity_addr is required")
	}
	if input.Scope == "" {
		return AnalysisInput{}, fmt.Errorf("store: scope is required")
	}
	if input.Locale == "" {
		input.Locale = "vi"
	}
	if input.Status == "" {
		input.Status = AnalysisStatusDraft
	}
	if input.Status != AnalysisStatusDraft && input.Status != AnalysisStatusFinal {
		return AnalysisInput{}, fmt.Errorf("store: unsupported analysis status %q", input.Status)
	}
	if len(input.Trace) == 0 {
		input.Trace = json.RawMessage(`{}`)
	} else {
		input.Trace = sanitizeAnalysisTrace(input.Trace)
	}
	if input.Refs == nil {
		input.Refs = []AnalysisRef{}
	}
	return input, nil
}

func normalizeAnalysisRunInput(input AnalysisRunInput) (AnalysisRunInput, error) {
	input.ID = strings.TrimSpace(sanitizeAnalysisString(input.ID))
	input.ChartID = strings.TrimSpace(sanitizeAnalysisString(input.ChartID))
	input.EntityAddr = strings.TrimSpace(sanitizeAnalysisString(input.EntityAddr))
	input.Scope = strings.TrimSpace(sanitizeAnalysisString(input.Scope))
	input.Question = sanitizeAnalysisString(input.Question)
	input.Topic = strings.TrimSpace(sanitizeAnalysisString(input.Topic))
	input.RequestKey = strings.TrimSpace(sanitizeAnalysisString(input.RequestKey))
	input.Status = strings.TrimSpace(sanitizeAnalysisString(input.Status))
	input.ConversationID = strings.TrimSpace(sanitizeAnalysisString(input.ConversationID))
	input.AssistantMessageID = strings.TrimSpace(sanitizeAnalysisString(input.AssistantMessageID))
	if input.ID == "" {
		return AnalysisRunInput{}, fmt.Errorf("store: run id is required")
	}
	if input.ChartID == "" {
		return AnalysisRunInput{}, fmt.Errorf("store: chart_id is required")
	}
	if input.EntityAddr == "" {
		return AnalysisRunInput{}, fmt.Errorf("store: entity_addr is required")
	}
	if input.Scope == "" {
		return AnalysisRunInput{}, fmt.Errorf("store: scope is required")
	}
	if input.Topic == "" {
		input.Topic = "general"
	}
	if input.RequestKey == "" {
		return AnalysisRunInput{}, fmt.Errorf("store: request_key is required")
	}
	if input.Status == "" {
		input.Status = AnalysisRunQueued
	}
	if !validAnalysisRunStatus(input.Status) {
		return AnalysisRunInput{}, fmt.Errorf("store: unsupported analysis run status %q", input.Status)
	}
	return input, nil
}

func normalizeAnalysisConversationInput(input AnalysisConversationInput) (AnalysisConversationInput, error) {
	input.ID = strings.TrimSpace(sanitizeAnalysisString(input.ID))
	input.ChartID = strings.TrimSpace(sanitizeAnalysisString(input.ChartID))
	input.EntityAddr = strings.TrimSpace(sanitizeAnalysisString(input.EntityAddr))
	input.Target = strings.TrimSpace(sanitizeAnalysisString(input.Target))
	input.Title = strings.TrimSpace(sanitizeAnalysisString(input.Title))
	input.Subtitle = strings.TrimSpace(sanitizeAnalysisString(input.Subtitle))
	input.Status = strings.TrimSpace(sanitizeAnalysisString(input.Status))
	if input.ID == "" {
		return AnalysisConversationInput{}, fmt.Errorf("store: conversation id is required")
	}
	if input.ChartID == "" {
		return AnalysisConversationInput{}, fmt.Errorf("store: chart_id is required")
	}
	if input.EntityAddr == "" {
		input.EntityAddr = "chart"
	}
	if input.Target == "" {
		input.Target = "chart"
	}
	if input.Status == "" {
		input.Status = AnalysisConversationActive
	}
	if input.Status != AnalysisConversationActive && input.Status != AnalysisConversationArchived {
		return AnalysisConversationInput{}, fmt.Errorf("store: unsupported conversation status %q", input.Status)
	}
	return input, nil
}

func normalizeAnalysisMessageInput(input AnalysisMessageInput) (AnalysisMessageInput, error) {
	input.ID = strings.TrimSpace(sanitizeAnalysisString(input.ID))
	input.ConversationID = strings.TrimSpace(sanitizeAnalysisString(input.ConversationID))
	input.RunID = strings.TrimSpace(sanitizeAnalysisString(input.RunID))
	input.Role = strings.TrimSpace(sanitizeAnalysisString(input.Role))
	input.Title = strings.TrimSpace(sanitizeAnalysisString(input.Title))
	input.Markdown = sanitizeAnalysisString(input.Markdown)
	input.Status = strings.TrimSpace(sanitizeAnalysisString(input.Status))
	if input.ID == "" {
		return AnalysisMessageInput{}, fmt.Errorf("store: message id is required")
	}
	if input.ConversationID == "" {
		return AnalysisMessageInput{}, fmt.Errorf("store: conversation id is required")
	}
	if input.Role != AnalysisMessageRoleUser && input.Role != AnalysisMessageRoleAssistant {
		return AnalysisMessageInput{}, fmt.Errorf("store: unsupported message role %q", input.Role)
	}
	if input.Status == "" {
		input.Status = AnalysisMessageFinal
	}
	if !validAnalysisMessageStatus(input.Status) {
		return AnalysisMessageInput{}, fmt.Errorf("store: unsupported message status %q", input.Status)
	}
	return input, nil
}

func normalizeAnalysisMessageUpdateInput(input AnalysisMessageUpdateInput) (AnalysisMessageUpdateInput, error) {
	input.ID = strings.TrimSpace(sanitizeAnalysisString(input.ID))
	input.RunID = strings.TrimSpace(sanitizeAnalysisString(input.RunID))
	input.Title = strings.TrimSpace(sanitizeAnalysisString(input.Title))
	input.Markdown = sanitizeAnalysisString(input.Markdown)
	input.Status = strings.TrimSpace(sanitizeAnalysisString(input.Status))
	if input.ID == "" {
		return AnalysisMessageUpdateInput{}, fmt.Errorf("store: message id is required")
	}
	if input.Status == "" {
		input.Status = AnalysisMessageFinal
	}
	if !validAnalysisMessageStatus(input.Status) {
		return AnalysisMessageUpdateInput{}, fmt.Errorf("store: unsupported message status %q", input.Status)
	}
	return input, nil
}

func normalizeAnalysisRunStatusInput(input AnalysisRunStatusInput) (AnalysisRunStatusInput, error) {
	input.ID = strings.TrimSpace(sanitizeAnalysisString(input.ID))
	input.Status = strings.TrimSpace(sanitizeAnalysisString(input.Status))
	input.Error = sanitizeAnalysisString(input.Error)
	input.FinalSignature = strings.TrimSpace(sanitizeAnalysisString(input.FinalSignature))
	if input.ID == "" {
		return AnalysisRunStatusInput{}, fmt.Errorf("store: run id is required")
	}
	if !validAnalysisRunStatus(input.Status) {
		return AnalysisRunStatusInput{}, fmt.Errorf("store: unsupported analysis run status %q", input.Status)
	}
	return input, nil
}

func normalizeAnalysisRunEventInput(input AnalysisRunEventInput) (AnalysisRunEventInput, error) {
	input.RunID = strings.TrimSpace(sanitizeAnalysisString(input.RunID))
	input.EventType = strings.TrimSpace(sanitizeAnalysisString(input.EventType))
	input.Text = sanitizeAnalysisString(input.Text)
	if input.RunID == "" {
		return AnalysisRunEventInput{}, fmt.Errorf("store: run id is required")
	}
	if input.EventType == "" {
		return AnalysisRunEventInput{}, fmt.Errorf("store: event_type is required")
	}
	if len(input.Payload) == 0 {
		input.Payload = json.RawMessage(`{}`)
	} else {
		input.Payload = sanitizeAnalysisTrace(input.Payload)
	}
	return input, nil
}

func validAnalysisRunStatus(status string) bool {
	switch status {
	case AnalysisRunQueued, AnalysisRunRunning, AnalysisRunDone, AnalysisRunError, AnalysisRunCancelled, AnalysisRunInterrupted:
		return true
	default:
		return false
	}
}

func validAnalysisMessageStatus(status string) bool {
	switch status {
	case AnalysisMessagePending, AnalysisMessageFinal, AnalysisMessageError:
		return true
	default:
		return false
	}
}

func sanitizeAnalysisString(value string) string {
	return strings.ReplaceAll(value, "\x00", "")
}

func sanitizeAnalysisTrace(raw json.RawMessage) json.RawMessage {
	cleaned := bytes.ReplaceAll(raw, []byte{0}, nil)
	if len(bytes.TrimSpace(cleaned)) == 0 {
		return json.RawMessage(`{}`)
	}
	var value any
	if err := json.Unmarshal(cleaned, &value); err != nil {
		return json.RawMessage(cleaned)
	}
	encoded, err := json.Marshal(sanitizeAnalysisJSON(value))
	if err != nil {
		return json.RawMessage(cleaned)
	}
	return encoded
}

func sanitizeAnalysisJSON(value any) any {
	switch typed := value.(type) {
	case string:
		return sanitizeAnalysisString(typed)
	case []any:
		for i := range typed {
			typed[i] = sanitizeAnalysisJSON(typed[i])
		}
		return typed
	case map[string]any:
		cleaned := make(map[string]any, len(typed))
		for key, item := range typed {
			cleaned[sanitizeAnalysisString(key)] = sanitizeAnalysisJSON(item)
		}
		return cleaned
	default:
		return typed
	}
}

func analysisSectionFromInput(input AnalysisInput, createdAt, updatedAt time.Time) AnalysisSection {
	return AnalysisSection{
		Signature:  input.Signature,
		ChartID:    input.ChartID,
		EntityAddr: input.EntityAddr,
		Scope:      input.Scope,
		Time:       input.Time,
		Locale:     input.Locale,
		Model:      input.Model,
		Title:      input.Title,
		Markdown:   input.Markdown,
		Refs:       append([]AnalysisRef(nil), input.Refs...),
		Trace:      append(json.RawMessage(nil), input.Trace...),
		Status:     input.Status,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}
}
