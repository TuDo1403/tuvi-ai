package store

import (
	"context"
	"encoding/json"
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
	ClaimQueuedAnalysisRun(context.Context, AnalysisRunClaimInput) (AnalysisRun, bool, error)
	AnalysisRunQueueDepth(context.Context) (AnalysisRunQueueDepth, error)
	UpsertAnalysisRunStep(context.Context, AnalysisRunStepInput) (AnalysisRunStep, error)
	ListAnalysisRunSteps(context.Context, AnalysisRunStepsQuery) ([]AnalysisRunStep, error)
	AppendLLMUsageEvent(context.Context, LLMUsageEventInput) (LLMUsageEvent, error)
	ListLLMUsageEvents(context.Context, LLMUsageEventsQuery) ([]LLMUsageEvent, error)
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

// PatternKnowledgeRepository stores reusable, chart-agnostic doctrine cards
// derived from semantic knowledge search and adversarial review.
type PatternKnowledgeRepository interface {
	UpsertPatternKnowledgeCard(context.Context, PatternKnowledgeCardInput) (PatternKnowledgeCard, error)
	ListPatternKnowledgeCards(context.Context, PatternKnowledgeCardQuery) ([]PatternKnowledgeCard, error)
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

// AnalysisQuery filters sections for a chart and optional entity/scope/time coordinates.
type AnalysisQuery struct {
	ChartID    string
	EntityAddr string
	Scope      string
	Time       project.TimeCoord
	Status     string
}
