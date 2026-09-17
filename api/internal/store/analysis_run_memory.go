package store

import (
	"context"
	"sort"
	"sync"
	"time"
)

// MemoryAnalysisRunRepository is a thread-safe durable-run repository for tests
// and local non-Postgres mode.
type MemoryAnalysisRunRepository struct {
	mu     sync.RWMutex
	runs   map[string]AnalysisRun
	events map[string][]AnalysisRunEvent
	steps  map[string]map[string]AnalysisRunStep
	usage  map[string][]LLMUsageEvent
	next   map[string]int64
	nextID int64
}

// NewMemoryAnalysisRunRepository creates an empty in-memory run repository.
func NewMemoryAnalysisRunRepository() *MemoryAnalysisRunRepository {
	return &MemoryAnalysisRunRepository{
		runs:   map[string]AnalysisRun{},
		events: map[string][]AnalysisRunEvent{},
		steps:  map[string]map[string]AnalysisRunStep{},
		usage:  map[string][]LLMUsageEvent{},
		next:   map[string]int64{},
		nextID: 1,
	}
}

func (r *MemoryAnalysisRunRepository) CreateAnalysisRun(_ context.Context, input AnalysisRunInput) (AnalysisRun, error) {
	normalized, err := normalizeAnalysisRunInput(input)
	if err != nil {
		return AnalysisRun{}, err
	}
	now := time.Now().UTC()
	run := AnalysisRun{
		ID:                 normalized.ID,
		ChartID:            normalized.ChartID,
		EntityAddr:         normalized.EntityAddr,
		Scope:              normalized.Scope,
		Time:               normalized.Time,
		Question:           normalized.Question,
		Topic:              normalized.Topic,
		RequestKey:         normalized.RequestKey,
		Status:             normalized.Status,
		ConversationID:     normalized.ConversationID,
		AssistantMessageID: normalized.AssistantMessageID,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.runs[run.ID] = run
	r.next[run.ID] = 1
	return cloneAnalysisRun(run), nil
}

func (r *MemoryAnalysisRunRepository) GetAnalysisRun(_ context.Context, id string) (AnalysisRun, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	run, ok := r.runs[id]
	if !ok {
		return AnalysisRun{}, false, nil
	}
	return cloneAnalysisRun(run), true, nil
}

func (r *MemoryAnalysisRunRepository) GetActiveAnalysisRun(_ context.Context, chartID, requestKey string) (AnalysisRun, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var best AnalysisRun
	for _, run := range r.runs {
		if run.ChartID != chartID || run.RequestKey != requestKey {
			continue
		}
		if run.Status != AnalysisRunQueued && run.Status != AnalysisRunRunning {
			continue
		}
		if best.ID == "" || run.CreatedAt.After(best.CreatedAt) {
			best = run
		}
	}
	if best.ID == "" {
		return AnalysisRun{}, false, nil
	}
	return cloneAnalysisRun(best), true, nil
}

func (r *MemoryAnalysisRunRepository) UpdateAnalysisRunStatus(_ context.Context, input AnalysisRunStatusInput) (AnalysisRun, error) {
	normalized, err := normalizeAnalysisRunStatusInput(input)
	if err != nil {
		return AnalysisRun{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	run := r.runs[normalized.ID]
	run.Status = normalized.Status
	run.Error = normalized.Error
	run.FinalSignature = normalized.FinalSignature
	now := normalized.Now
	if normalized.Status == AnalysisRunRunning {
		if normalized.WorkerID != "" {
			run.WorkerID = normalized.WorkerID
		}
		if normalized.LeaseFor > 0 {
			leaseUntil := now.Add(normalized.LeaseFor)
			run.LeaseUntil = &leaseUntil
			if run.StartedAt == nil {
				startedAt := now
				run.StartedAt = &startedAt
			}
			run.Attempts++
		}
	}
	run.UpdatedAt = now
	if analysisRunTerminal(normalized.Status) {
		run.LeaseUntil = nil
		run.CompletedAt = &now
	}
	r.runs[normalized.ID] = run
	return cloneAnalysisRun(run), nil
}

func (r *MemoryAnalysisRunRepository) AppendAnalysisRunEvent(_ context.Context, input AnalysisRunEventInput) (AnalysisRunEvent, error) {
	normalized, err := normalizeAnalysisRunEventInput(input)
	if err != nil {
		return AnalysisRunEvent{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	seq := r.next[normalized.RunID]
	if seq == 0 {
		seq = 1
	}
	r.next[normalized.RunID] = seq + 1
	now := time.Now().UTC()
	event := AnalysisRunEvent{
		RunID:     normalized.RunID,
		Seq:       seq,
		EventType: normalized.EventType,
		Payload:   append([]byte(nil), normalized.Payload...),
		Text:      normalized.Text,
		CreatedAt: now,
	}
	r.events[normalized.RunID] = append(r.events[normalized.RunID], event)
	run := r.runs[normalized.RunID]
	run.UpdatedAt = now
	r.runs[normalized.RunID] = run
	return cloneAnalysisRunEvent(event), nil
}

func (r *MemoryAnalysisRunRepository) ListAnalysisRunEvents(_ context.Context, query AnalysisRunEventsQuery) ([]AnalysisRunEvent, error) {
	limit := query.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []AnalysisRunEvent{}
	for _, event := range r.events[query.RunID] {
		if event.Seq <= query.AfterSeq {
			continue
		}
		out = append(out, cloneAnalysisRunEvent(event))
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (r *MemoryAnalysisRunRepository) ListAnalysisRuns(_ context.Context, query AnalysisRunsQuery) ([]AnalysisRun, error) {
	limit := query.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []AnalysisRun{}
	for _, run := range r.runs {
		if query.ChartID != "" && run.ChartID != query.ChartID {
			continue
		}
		if query.Status != "" && run.Status != query.Status {
			continue
		}
		out = append(out, cloneAnalysisRun(run))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryAnalysisRunRepository) ClaimQueuedAnalysisRun(_ context.Context, input AnalysisRunClaimInput) (AnalysisRun, bool, error) {
	normalized, err := normalizeAnalysisRunClaimInput(input)
	if err != nil {
		return AnalysisRun{}, false, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	var best AnalysisRun
	for _, run := range r.runs {
		if run.Status != AnalysisRunQueued && !analysisRunLeaseExpired(run, normalized.Now) {
			continue
		}
		if best.ID == "" || run.CreatedAt.Before(best.CreatedAt) {
			best = run
		}
	}
	if best.ID == "" {
		return AnalysisRun{}, false, nil
	}

	now := normalized.Now
	leaseUntil := now.Add(normalized.LeaseFor)
	best.Status = AnalysisRunRunning
	best.WorkerID = normalized.WorkerID
	best.LeaseUntil = &leaseUntil
	if best.StartedAt == nil {
		startedAt := now
		best.StartedAt = &startedAt
	}
	best.Attempts++
	best.UpdatedAt = now
	r.runs[best.ID] = best
	return cloneAnalysisRun(best), true, nil
}

func analysisRunLeaseExpired(run AnalysisRun, now time.Time) bool {
	return run.Status == AnalysisRunRunning && run.LeaseUntil != nil && !run.LeaseUntil.After(now)
}

func (r *MemoryAnalysisRunRepository) AnalysisRunQueueDepth(_ context.Context) (AnalysisRunQueueDepth, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var depth AnalysisRunQueueDepth
	for _, run := range r.runs {
		switch run.Status {
		case AnalysisRunQueued:
			depth.Queued++
		case AnalysisRunRunning:
			depth.Running++
		}
	}
	return depth, nil
}

func (r *MemoryAnalysisRunRepository) UpsertAnalysisRunStep(_ context.Context, input AnalysisRunStepInput) (AnalysisRunStep, error) {
	normalized, err := normalizeAnalysisRunStepInput(input)
	if err != nil {
		return AnalysisRunStep{}, err
	}
	now := time.Now().UTC()
	step := AnalysisRunStep{
		RunID:       normalized.RunID,
		StepKey:     normalized.StepKey,
		Status:      normalized.Status,
		Scope:       normalized.Scope,
		CacheKey:    normalized.CacheKey,
		Error:       normalized.Error,
		Attempt:     normalized.Attempt,
		StartedAt:   cloneTimePtr(normalized.StartedAt),
		CompletedAt: cloneTimePtr(normalized.CompletedAt),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if analysisRunStepTerminal(step.Status) && step.CompletedAt == nil {
		completedAt := now
		step.CompletedAt = &completedAt
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.steps[step.RunID] == nil {
		r.steps[step.RunID] = map[string]AnalysisRunStep{}
	}
	if existing, ok := r.steps[step.RunID][step.StepKey]; ok {
		step.CreatedAt = existing.CreatedAt
		if step.Attempt == 0 {
			step.Attempt = existing.Attempt
		}
	}
	r.steps[step.RunID][step.StepKey] = step
	if run, ok := r.runs[step.RunID]; ok {
		run.UpdatedAt = now
		r.runs[step.RunID] = run
	}
	return cloneAnalysisRunStep(step), nil
}

func (r *MemoryAnalysisRunRepository) ListAnalysisRunSteps(_ context.Context, query AnalysisRunStepsQuery) ([]AnalysisRunStep, error) {
	normalized, err := normalizeAnalysisRunStepsQuery(query)
	if err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []AnalysisRunStep{}
	for _, step := range r.steps[normalized.RunID] {
		if normalized.Status != "" && step.Status != normalized.Status {
			continue
		}
		out = append(out, cloneAnalysisRunStep(step))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].StepKey < out[j].StepKey
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (r *MemoryAnalysisRunRepository) AppendLLMUsageEvent(_ context.Context, input LLMUsageEventInput) (LLMUsageEvent, error) {
	normalized, err := normalizeLLMUsageEventInput(input)
	if err != nil {
		return LLMUsageEvent{}, err
	}
	now := time.Now().UTC()
	event := LLMUsageEvent{
		RunID:                 normalized.RunID,
		ProviderID:            normalized.ProviderID,
		ModelID:               normalized.ModelID,
		RequestKind:           normalized.RequestKind,
		Status:                normalized.Status,
		HTTPStatus:            normalized.HTTPStatus,
		ErrorType:             normalized.ErrorType,
		PromptTokens:          normalized.PromptTokens,
		CompletionTokens:      normalized.CompletionTokens,
		ReasoningTokens:       normalized.ReasoningTokens,
		CachedInputTokens:     normalized.CachedInputTokens,
		TotalTokens:           normalized.TotalTokens,
		Estimated:             normalized.Estimated,
		PromptChars:           normalized.PromptChars,
		CompletionChars:       normalized.CompletionChars,
		LatencyMS:             normalized.LatencyMS,
		RateLimitRemaining:    normalized.RateLimitRemaining,
		RateLimitResetSeconds: normalized.RateLimitResetSeconds,
		RawUsage:              append([]byte(nil), normalized.RawUsage...),
		RawRateLimit:          append([]byte(nil), normalized.RawRateLimit...),
		CreatedAt:             now,
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	event.ID = r.nextID
	r.nextID++
	r.usage[event.RunID] = append(r.usage[event.RunID], event)
	if run, ok := r.runs[event.RunID]; ok {
		run.UpdatedAt = now
		r.runs[event.RunID] = run
	}
	return cloneLLMUsageEvent(event), nil
}

func (r *MemoryAnalysisRunRepository) ListLLMUsageEvents(_ context.Context, query LLMUsageEventsQuery) ([]LLMUsageEvent, error) {
	normalized, err := normalizeLLMUsageEventsQuery(query)
	if err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	events := r.usage[normalized.RunID]
	out := make([]LLMUsageEvent, 0, len(events))
	for i := len(events) - 1; i >= 0; i-- {
		out = append(out, cloneLLMUsageEvent(events[i]))
		if len(out) >= normalized.Limit {
			break
		}
	}
	return out, nil
}

func analysisRunTerminal(status string) bool {
	switch status {
	case AnalysisRunDone, AnalysisRunError, AnalysisRunCancelled, AnalysisRunInterrupted:
		return true
	default:
		return false
	}
}

func analysisRunStepTerminal(status string) bool {
	switch status {
	case AnalysisRunStepDone, AnalysisRunStepError, AnalysisRunStepSkipped:
		return true
	default:
		return false
	}
}

func cloneAnalysisRun(run AnalysisRun) AnalysisRun {
	run.CompletedAt = cloneTimePtr(run.CompletedAt)
	run.LeaseUntil = cloneTimePtr(run.LeaseUntil)
	run.StartedAt = cloneTimePtr(run.StartedAt)
	return run
}

func cloneAnalysisRunEvent(event AnalysisRunEvent) AnalysisRunEvent {
	event.Payload = append([]byte(nil), event.Payload...)
	return event
}

func cloneAnalysisRunStep(step AnalysisRunStep) AnalysisRunStep {
	step.StartedAt = cloneTimePtr(step.StartedAt)
	step.CompletedAt = cloneTimePtr(step.CompletedAt)
	return step
}

func cloneLLMUsageEvent(event LLMUsageEvent) LLMUsageEvent {
	event.RawUsage = append([]byte(nil), event.RawUsage...)
	event.RawRateLimit = append([]byte(nil), event.RawRateLimit...)
	return event
}
