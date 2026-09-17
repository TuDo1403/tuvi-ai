package store

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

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

func normalizeAnalysisRunClaimInput(input AnalysisRunClaimInput) (AnalysisRunClaimInput, error) {
	input.WorkerID = strings.TrimSpace(sanitizeAnalysisString(input.WorkerID))
	if input.WorkerID == "" {
		return AnalysisRunClaimInput{}, fmt.Errorf("store: worker_id is required")
	}
	if input.LeaseFor <= 0 {
		input.LeaseFor = 5 * time.Minute
	}
	if input.Now.IsZero() {
		input.Now = time.Now().UTC()
	} else {
		input.Now = input.Now.UTC()
	}
	return input, nil
}

func normalizeAnalysisRunStepInput(input AnalysisRunStepInput) (AnalysisRunStepInput, error) {
	input.RunID = strings.TrimSpace(sanitizeAnalysisString(input.RunID))
	input.StepKey = strings.TrimSpace(sanitizeAnalysisString(input.StepKey))
	input.Status = strings.TrimSpace(sanitizeAnalysisString(input.Status))
	input.Scope = strings.TrimSpace(sanitizeAnalysisString(input.Scope))
	input.CacheKey = strings.TrimSpace(sanitizeAnalysisString(input.CacheKey))
	input.Error = sanitizeAnalysisString(input.Error)
	if input.RunID == "" {
		return AnalysisRunStepInput{}, fmt.Errorf("store: run id is required")
	}
	if input.StepKey == "" {
		return AnalysisRunStepInput{}, fmt.Errorf("store: step_key is required")
	}
	if input.Status == "" {
		input.Status = AnalysisRunStepQueued
	}
	if !validAnalysisRunStepStatus(input.Status) {
		return AnalysisRunStepInput{}, fmt.Errorf("store: unsupported analysis run step status %q", input.Status)
	}
	if input.Attempt < 0 {
		input.Attempt = 0
	}
	if input.StartedAt != nil {
		startedAt := input.StartedAt.UTC()
		input.StartedAt = &startedAt
	}
	if input.CompletedAt != nil {
		completedAt := input.CompletedAt.UTC()
		input.CompletedAt = &completedAt
	}
	if analysisRunStepTerminal(input.Status) && input.CompletedAt == nil {
		completedAt := time.Now().UTC()
		input.CompletedAt = &completedAt
	}
	return input, nil
}

func normalizeAnalysisRunStepsQuery(query AnalysisRunStepsQuery) (AnalysisRunStepsQuery, error) {
	query.RunID = strings.TrimSpace(sanitizeAnalysisString(query.RunID))
	query.Status = strings.TrimSpace(sanitizeAnalysisString(query.Status))
	if query.RunID == "" {
		return AnalysisRunStepsQuery{}, fmt.Errorf("store: run id is required")
	}
	if query.Status != "" && !validAnalysisRunStepStatus(query.Status) {
		return AnalysisRunStepsQuery{}, fmt.Errorf("store: unsupported analysis run step status %q", query.Status)
	}
	return query, nil
}

func normalizeLLMUsageEventInput(input LLMUsageEventInput) (LLMUsageEventInput, error) {
	input.RunID = strings.TrimSpace(sanitizeAnalysisString(input.RunID))
	input.ProviderID = strings.TrimSpace(sanitizeAnalysisString(input.ProviderID))
	input.ModelID = strings.TrimSpace(sanitizeAnalysisString(input.ModelID))
	input.RequestKind = strings.TrimSpace(sanitizeAnalysisString(input.RequestKind))
	input.Status = strings.TrimSpace(sanitizeAnalysisString(input.Status))
	input.ErrorType = strings.TrimSpace(sanitizeAnalysisString(input.ErrorType))
	if input.RunID == "" {
		return LLMUsageEventInput{}, fmt.Errorf("store: run id is required")
	}
	if input.RequestKind == "" {
		input.RequestKind = "analysis"
	}
	if input.Status == "" {
		input.Status = "unknown"
	}
	input.HTTPStatus = nonNegativeInt(input.HTTPStatus)
	input.PromptTokens = nonNegativeInt(input.PromptTokens)
	input.CompletionTokens = nonNegativeInt(input.CompletionTokens)
	input.ReasoningTokens = nonNegativeInt(input.ReasoningTokens)
	input.CachedInputTokens = nonNegativeInt(input.CachedInputTokens)
	input.TotalTokens = nonNegativeInt(input.TotalTokens)
	input.PromptChars = nonNegativeInt(input.PromptChars)
	input.CompletionChars = nonNegativeInt(input.CompletionChars)
	input.RateLimitRemaining = nonNegativeInt(input.RateLimitRemaining)
	input.RateLimitResetSeconds = nonNegativeInt(input.RateLimitResetSeconds)
	if input.LatencyMS < 0 {
		input.LatencyMS = 0
	}
	if input.TotalTokens == 0 {
		input.TotalTokens = input.PromptTokens + input.CompletionTokens + input.ReasoningTokens + input.CachedInputTokens
	}
	if len(input.RawUsage) == 0 {
		input.RawUsage = json.RawMessage(`{}`)
	} else {
		input.RawUsage = sanitizeAnalysisTrace(input.RawUsage)
	}
	if len(input.RawRateLimit) == 0 {
		input.RawRateLimit = json.RawMessage(`{}`)
	} else {
		input.RawRateLimit = sanitizeAnalysisTrace(input.RawRateLimit)
	}
	return input, nil
}

func normalizeLLMUsageEventsQuery(query LLMUsageEventsQuery) (LLMUsageEventsQuery, error) {
	query.RunID = strings.TrimSpace(sanitizeAnalysisString(query.RunID))
	if query.RunID == "" {
		return LLMUsageEventsQuery{}, fmt.Errorf("store: run id is required")
	}
	if query.Limit <= 0 || query.Limit > 500 {
		query.Limit = 200
	}
	return query, nil
}

func normalizeAnalysisConversationInput(input AnalysisConversationInput) (AnalysisConversationInput, error) {
	input.ID = strings.TrimSpace(sanitizeAnalysisString(input.ID))
	input.UserID = strings.TrimSpace(sanitizeAnalysisString(input.UserID))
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
	input.WorkerID = strings.TrimSpace(sanitizeAnalysisString(input.WorkerID))
	if input.Now.IsZero() {
		input.Now = time.Now().UTC()
	} else {
		input.Now = input.Now.UTC()
	}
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

func validAnalysisRunStepStatus(status string) bool {
	switch status {
	case AnalysisRunStepQueued, AnalysisRunStepRunning, AnalysisRunStepDone, AnalysisRunStepError, AnalysisRunStepSkipped:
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

func nonNegativeInt(value int) int {
	if value < 0 {
		return 0
	}
	return value
}
