package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"tuvi/internal/analysis"
	"tuvi/internal/store"
	"tuvi/internal/telemetry"
)

const (
	analysisRunWorkerLeaseDuration = 2 * time.Hour
	analysisRunOrphanedGrace       = 30 * time.Second
	analysisRunStalledGrace        = 4 * time.Minute
)

func (s *Server) createOrReuseAnalysisRun(ctx context.Context, record store.ChartRecord, req analyzeQuery, requestKey string) (store.AnalysisRun, error) {
	key := record.ID + "\x00" + requestKey
	value, err, _ := s.analysisRuns.Do(key, func() (any, error) {
		return s.createOrReuseAnalysisRunOnce(ctx, record, req, requestKey)
	})
	if err != nil {
		return store.AnalysisRun{}, err
	}
	run, ok := value.(store.AnalysisRun)
	if !ok {
		return store.AnalysisRun{}, fmt.Errorf("analysis run singleflight returned %T", value)
	}
	return run, nil
}

func (s *Server) createOrReuseAnalysisRunOnce(ctx context.Context, record store.ChartRecord, req analyzeQuery, requestKey string) (store.AnalysisRun, error) {
	if active, ok, err := s.runRepo.GetActiveAnalysisRun(ctx, record.ID, requestKey); err != nil {
		return store.AnalysisRun{}, err
	} else if ok {
		logAnalysisRunTrace("analysis_run_reused", active.ID, record, req, map[string]any{"status": active.Status})
		if s.analysisRunNeedsWorker(active, time.Now().UTC()) {
			s.startAnalysisRunWorker(record, req, requestKey, active)
		}
		return active, nil
	}

	run, err := s.runRepo.CreateAnalysisRun(ctx, store.AnalysisRunInput{
		ID:                 newAnalysisRunID(),
		ChartID:            record.ID,
		EntityAddr:         req.Entity,
		Scope:              req.Scope,
		Time:               req.Time,
		Question:           req.Question,
		Topic:              req.Topic,
		RequestKey:         requestKey,
		Status:             store.AnalysisRunQueued,
		ConversationID:     req.ConversationID,
		AssistantMessageID: req.AssistantMessageID,
	})
	if err != nil {
		return store.AnalysisRun{}, err
	}
	logAnalysisRunTrace("analysis_run_queued", run.ID, record, req, map[string]any{"status": run.Status})
	s.updateRunAssistantMessage(context.Background(), run.ID, req, "", store.AnalysisMessagePending)

	if !req.HasQuestion {
		if cached, ok, err := s.analysisRepo.GetAnalysisBySignature(ctx, requestKey); err != nil {
			return store.AnalysisRun{}, err
		} else if ok && cached.Status == store.AnalysisStatusFinal {
			logAnalysisRunTrace("analysis_run_cache_hit", run.ID, record, req, map[string]any{"signature": cached.Signature})
			if err := s.appendRunAnalysisEvent(context.Background(), run.ID, analysis.Event{Type: analysis.EventSection, Section: analysisSectionInput(cached)}); err != nil {
				return store.AnalysisRun{}, err
			}
			s.updateRunAssistantMessage(context.Background(), run.ID, req, cached.Markdown, store.AnalysisMessageFinal)
			_ = s.appendRunDone(context.Background(), run.ID, true)
			updated, err := s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: run.ID, Status: store.AnalysisRunDone, FinalSignature: cached.Signature})
			if err != nil {
				return store.AnalysisRun{}, err
			}
			return updated, nil
		}
	}

	s.startAnalysisRunWorker(record, req, requestKey, run)
	return run, nil
}

func (s *Server) startAnalysisRunWorker(record store.ChartRecord, req analyzeQuery, requestKey string, run store.AnalysisRun) {
	s.runMu.Lock()
	if _, exists := s.activeRuns[run.ID]; exists {
		s.runMu.Unlock()
		return
	}
	if !s.tryAcquireAnalysisRunSlotLocked() {
		s.pendingRuns[run.ID] = pendingAnalysisRun{record: record, req: req, requestKey: requestKey, run: run}
		s.runMu.Unlock()
		return
	}
	delete(s.pendingRuns, run.ID)
	ctx, cancel := context.WithCancel(context.Background())
	s.activeRuns[run.ID] = cancel
	s.runMu.Unlock()

	s.launchAnalysisRunWorker(ctx, record, req, requestKey, run)
}

func (s *Server) launchAnalysisRunWorker(ctx context.Context, record store.ChartRecord, req analyzeQuery, requestKey string, run store.AnalysisRun) {
	go func() {
		defer s.finishAnalysisRunWorker(run.ID)
		s.executeAnalysisRun(ctx, record, req, requestKey, run.ID)
	}()
}

func (s *Server) finishAnalysisRunWorker(runID string) {
	s.runMu.Lock()
	delete(s.activeRuns, runID)
	s.releaseAnalysisRunSlotLocked()
	next := s.nextPendingAnalysisRunLocked()
	s.runMu.Unlock()
	if next.run.ID != "" {
		s.startAnalysisRunWorker(next.record, next.req, next.requestKey, next.run)
	}
}

func (s *Server) nextPendingAnalysisRunLocked() pendingAnalysisRun {
	var next pendingAnalysisRun
	for id, pending := range s.pendingRuns {
		if next.run.ID == "" || pending.run.CreatedAt.Before(next.run.CreatedAt) {
			next = pending
			next.run.ID = id
		}
	}
	if next.run.ID != "" {
		delete(s.pendingRuns, next.run.ID)
	}
	return next
}

func (s *Server) tryAcquireAnalysisRunSlotLocked() bool {
	select {
	case s.runSlots <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s *Server) releaseAnalysisRunSlotLocked() {
	select {
	case <-s.runSlots:
	default:
	}
}

func (s *Server) ensureAnalysisRunWorker(ctx context.Context, run store.AnalysisRun) error {
	if !s.analysisRunNeedsWorker(run, time.Now().UTC()) {
		return nil
	}
	record, ok, err := s.repo.GetChart(ctx, run.ChartID, "")
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("chart %s not found for analysis run %s", run.ChartID, run.ID)
	}
	req := analyzeQueryFromRun(run)
	requestKey := strings.TrimSpace(run.RequestKey)
	if requestKey == "" {
		requestKey = analysisSignature(record, req.Scope, req.Entity, req.Time, "", req.Question)
	}
	s.startAnalysisRunWorker(record, req, requestKey, run)
	return nil
}

func (s *Server) analysisRunNeedsWorker(run store.AnalysisRun, now time.Time) bool {
	switch run.Status {
	case store.AnalysisRunQueued:
		return true
	case store.AnalysisRunRunning:
		if s.isRunActive(run.ID) {
			return false
		}
		if now.Sub(run.UpdatedAt) >= analysisRunStalledGrace {
			return true
		}
		if analysisRunLeaseExpired(run, now) {
			return true
		}
		return run.LeaseUntil == nil && now.Sub(run.UpdatedAt) >= analysisRunOrphanedGrace
	default:
		return false
	}
}

func analyzeQueryFromRun(run store.AnalysisRun) analyzeQuery {
	return analyzeQuery{
		Scope:              run.Scope,
		Entity:             run.EntityAddr,
		Question:           run.Question,
		Topic:              run.Topic,
		ConversationID:     run.ConversationID,
		AssistantMessageID: run.AssistantMessageID,
		Time:               run.Time,
		HasQuestion:        strings.TrimSpace(run.Question) != "",
	}
}

func (s *Server) analysisRunQueueDepth(ctx context.Context) *store.AnalysisRunQueueDepth {
	if s == nil || s.runRepo == nil {
		return nil
	}
	depth, err := s.runRepo.AnalysisRunQueueDepth(ctx)
	if err != nil {
		return nil
	}
	return &depth
}

func (s *Server) executeAnalysisRun(ctx context.Context, record store.ChartRecord, req analyzeQuery, requestKey string, runID string) {
	started := time.Now()
	runStatus := "ok"
	defer func() {
		telemetry.ObserveAlgorithm("api.analysis_run.execute", runStatus, telemetry.Since(started))
	}()
	if _, err := s.runRepo.UpdateAnalysisRunStatus(ctx, store.AnalysisRunStatusInput{
		ID:       runID,
		Status:   store.AnalysisRunRunning,
		WorkerID: "api:" + runID,
		LeaseFor: analysisRunWorkerLeaseDuration,
	}); err != nil {
		runStatus = "error"
		return
	}
	logAnalysisRunTrace("analysis_run_started", runID, record, req, map[string]any{"request_key": requestKey})
	trace := newAnalysisTraceBuilder("apihttp.durable_run", req)
	appendEvent := func(event analysis.Event) {
		trace.record(event)
		logAnalysisEventTrace(runID, record, req, event)
		if err := s.appendRunAnalysisEvent(ctx, runID, event); err != nil {
			_ = s.appendRunAnalysisEvent(context.Background(), runID, analysis.Event{Type: analysis.EventError, Text: err.Error()})
		}
	}

	anchorEvent := analysis.Event{Type: analysis.EventState, State: &analysis.StateEvent{State: "anchor_chart", Label: "Anchored chart and analysis session"}}
	appendEvent(anchorEvent)
	baselineEvents, err := s.ensureBaselineMemory(ctx, record)
	if err != nil {
		runStatus = "error"
		appendEvent(analysis.Event{Type: analysis.EventError, Text: err.Error()})
	} else {
		for _, event := range baselineEvents {
			appendEvent(event)
		}
	}
	draftEvent := analysis.Event{Type: analysis.EventState, State: &analysis.StateEvent{State: "draft_answer", Label: "Starting OpenCode analysis agent"}}
	appendEvent(draftEvent)

	prompt := analysisPrompt(record, req)
	logAnalysisRunTrace("analysis_agent_prompt", runID, record, req, map[string]any{"prompt_chars": len([]rune(prompt))})
	stream, err := s.analyzer.Analyze(ctx, analysis.Request{
		ChartID:       record.ID,
		EntityAddr:    req.Entity,
		Scope:         req.Scope,
		Time:          req.Time,
		Question:      req.Question,
		Topic:         req.Topic,
		MethodProfile: "tam_hop_80_phi_tinh_20",
		Prompt:        prompt,
	})
	if err != nil {
		appendEvent(analysis.Event{Type: analysis.EventError, Text: err.Error()})
		logAnalysisRunTrace("analysis_run_error", runID, record, req, map[string]any{"error": err.Error()})
		s.updateRunAssistantMessage(context.Background(), runID, req, err.Error(), store.AnalysisMessageError)
		_, _ = s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: runID, Status: store.AnalysisRunError, Error: err.Error()})
		_ = s.appendRunDone(context.Background(), runID, false)
		return
	}

	var final strings.Builder
	for event := range stream {
		if event.Type == analysis.EventDone {
			continue
		}
		if fatal, message := fatalAnalysisToolError(event); fatal {
			appendEvent(event)
			runStatus = "error"
			errorEvent := analysis.Event{Type: analysis.EventError, Text: message}
			appendEvent(errorEvent)
			logAnalysisRunTrace("analysis_run_error", runID, record, req, map[string]any{"error": message})
			s.updateRunAssistantMessage(context.Background(), runID, req, message, store.AnalysisMessageError)
			_, _ = s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: runID, Status: store.AnalysisRunError, Error: message})
			_ = s.appendRunDone(context.Background(), runID, false)
			return
		}
		if event.Type == analysis.EventError {
			message := strings.TrimSpace(event.Text)
			if message == "" {
				message = "analysis agent returned an error"
				event.Text = message
			}
			appendEvent(event)
			runStatus = "error"
			logAnalysisRunTrace("analysis_run_error", runID, record, req, map[string]any{"error": message})
			s.updateRunAssistantMessage(context.Background(), runID, req, message, store.AnalysisMessageError)
			_, _ = s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: runID, Status: store.AnalysisRunError, Error: message})
			_ = s.appendRunDone(context.Background(), runID, false)
			return
		}
		if event.Type == analysis.EventDelta && event.Text != "" {
			final.WriteString(event.Text)
		}
		if event.Type == analysis.EventUsage {
			s.recordAnalysisUsageEvent(ctx, runID, event.Usage)
			appendEvent(event)
			continue
		}
		normalized, err := s.normalizeAnalysisEvent(ctx, record, req, requestKey, event, trace)
		if err != nil {
			appendEvent(analysis.Event{Type: analysis.EventError, Text: err.Error()})
			continue
		}
		appendEvent(normalized)
	}

	if ctx.Err() != nil {
		logAnalysisRunTrace("analysis_run_cancelled", runID, record, req, map[string]any{"error": ctx.Err().Error()})
		s.updateRunAssistantMessage(context.Background(), runID, req, ctx.Err().Error(), store.AnalysisMessageError)
		_, _ = s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: runID, Status: store.AnalysisRunCancelled, Error: ctx.Err().Error()})
		_ = s.appendRunDone(context.Background(), runID, false)
		return
	}

	validationEvent := analysis.Event{Type: analysis.EventValidation, Validation: &analysis.ValidationEvent{Status: "pass", Issues: []string{}}}
	trace.record(validationEvent)
	logAnalysisEventTrace(runID, record, req, validationEvent)
	finalMarkdown := userFacingAnalysisMarkdown(final.String())
	s.updateRunAssistantMessage(context.Background(), runID, req, finalMarkdown, store.AnalysisMessageFinal)
	stored, err := s.persistHistoryAnalysis(context.Background(), record, req, finalMarkdown, trace.raw(finalMarkdown))
	if err != nil {
		appendEvent(analysis.Event{Type: analysis.EventError, Text: err.Error()})
		logAnalysisRunTrace("analysis_run_error", runID, record, req, map[string]any{"error": err.Error()})
		_, _ = s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: runID, Status: store.AnalysisRunError, Error: err.Error()})
		_ = s.appendRunDone(context.Background(), runID, false)
		return
	}
	if stored.Signature != "" {
		appendEvent(analysis.Event{Type: analysis.EventMemoryUpdate, MemoryUpdate: &analysis.MemoryUpdateEvent{Scope: stored.Scope, EntityAddr: stored.EntityAddr, Status: "updated"}})
	}
	if err := s.appendRunAnalysisEvent(context.Background(), runID, validationEvent); err != nil {
		_, _ = s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: runID, Status: store.AnalysisRunError, Error: err.Error()})
		return
	}
	finalSignature := stored.Signature
	_, _ = s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: runID, Status: store.AnalysisRunDone, FinalSignature: finalSignature})
	_ = s.appendRunDone(context.Background(), runID, false)
	logAnalysisRunTrace("analysis_run_done", runID, record, req, map[string]any{"final_signature": finalSignature, "output_chars": len([]rune(final.String()))})
}

func (s *Server) recordAnalysisUsageEvent(ctx context.Context, runID string, usage *analysis.UsageEvent) {
	if usage == nil {
		return
	}
	_, _ = s.runRepo.AppendLLMUsageEvent(ctx, store.LLMUsageEventInput{
		RunID:                 runID,
		ProviderID:            usage.ProviderID,
		ModelID:               usage.ModelID,
		RequestKind:           "analysis",
		Status:                usage.Status,
		HTTPStatus:            usage.HTTPStatus,
		ErrorType:             usage.ErrorType,
		PromptTokens:          usage.PromptTokens,
		CompletionTokens:      usage.CompletionTokens,
		ReasoningTokens:       usage.ReasoningTokens,
		CachedInputTokens:     usage.CachedInputTokens,
		TotalTokens:           usage.TotalTokens,
		Estimated:             usage.Estimated,
		PromptChars:           usage.PromptChars,
		CompletionChars:       usage.CompletionChars,
		LatencyMS:             usage.LatencyMS,
		RateLimitRemaining:    usage.RateLimitRemaining,
		RateLimitResetSeconds: usage.RateLimitResetSeconds,
		RawUsage:              usage.RawUsage,
		RawRateLimit:          usage.RawRateLimit,
	})
	telemetry.ObserveLLMUsage(telemetry.LLMUsageObservation{
		ProviderID:            usage.ProviderID,
		ModelID:               usage.ModelID,
		Status:                usage.Status,
		PromptTokens:          usage.PromptTokens,
		CompletionTokens:      usage.CompletionTokens,
		ReasoningTokens:       usage.ReasoningTokens,
		CachedInputTokens:     usage.CachedInputTokens,
		TotalTokens:           usage.TotalTokens,
		Estimated:             usage.Estimated,
		RateLimitRemaining:    usage.RateLimitRemaining,
		RateLimitResetSeconds: usage.RateLimitResetSeconds,
	})
}

func (s *Server) streamAnalysisRunEvents(w http.ResponseWriter, r *http.Request, runID string, afterSeq int64) {
	setSSEHeaders(w)
	if run, ok, err := s.runRepo.GetAnalysisRun(r.Context(), runID); err != nil {
		writeSSE(w, string(analysis.EventError), map[string]string{"error": err.Error()})
		return
	} else if !ok {
		writeSSE(w, string(analysis.EventError), map[string]string{"error": "analysis run not found"})
		return
	} else if err := s.ensureAnalysisRunWorker(r.Context(), run); err != nil {
		writeSSE(w, string(analysis.EventError), map[string]string{"error": err.Error()})
		return
	}
	ticker := time.NewTicker(runStreamPollInterval)
	defer ticker.Stop()
	for {
		events, err := s.runRepo.ListAnalysisRunEvents(r.Context(), store.AnalysisRunEventsQuery{RunID: runID, AfterSeq: afterSeq, Limit: runStreamBatchSize})
		if err != nil {
			writeSSE(w, string(analysis.EventError), map[string]string{"error": err.Error()})
			return
		}
		for _, event := range events {
			afterSeq = event.Seq
			writeRunSSE(w, event)
			if event.EventType == string(analysis.EventDone) {
				return
			}
		}
		if len(events) == runStreamBatchSize {
			continue
		}
		run, ok, err := s.runRepo.GetAnalysisRun(r.Context(), runID)
		if err != nil {
			writeSSE(w, string(analysis.EventError), map[string]string{"error": err.Error()})
			return
		}
		if !ok {
			writeSSE(w, string(analysis.EventError), map[string]string{"error": "analysis run not found"})
			return
		}
		if err := s.ensureAnalysisRunWorker(r.Context(), run); err != nil {
			writeSSE(w, string(analysis.EventError), map[string]string{"error": err.Error()})
			return
		}
		if analysisRunStatusTerminal(run.Status) {
			if run.Status != store.AnalysisRunDone {
				writeRunSSE(w, store.AnalysisRunEvent{Seq: afterSeq + 1, EventType: string(analysis.EventError), Payload: json.RawMessage(fmt.Sprintf(`{"text":%q}`, run.Error))})
			}
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Server) appendRunAnalysisEvent(ctx context.Context, runID string, event analysis.Event) error {
	eventType, payload, text, err := runEventPayload(event)
	if err != nil {
		return err
	}
	_, err = s.runRepo.AppendAnalysisRunEvent(ctx, store.AnalysisRunEventInput{RunID: runID, EventType: eventType, Payload: payload, Text: text})
	return err
}

func (s *Server) appendRunDone(ctx context.Context, runID string, cached bool) error {
	payload, _ := json.Marshal(map[string]bool{"ok": true, "cached": cached})
	_, err := s.runRepo.AppendAnalysisRunEvent(ctx, store.AnalysisRunEventInput{RunID: runID, EventType: string(analysis.EventDone), Payload: payload})
	return err
}

func (s *Server) updateRunAssistantMessage(ctx context.Context, runID string, req analyzeQuery, markdown string, status string) {
	if s.conversationRepo == nil || strings.TrimSpace(req.AssistantMessageID) == "" {
		return
	}
	_, _ = s.conversationRepo.UpdateMessage(ctx, store.AnalysisMessageUpdateInput{
		ID:       req.AssistantMessageID,
		RunID:    runID,
		Title:    analysisMessageTitle(req),
		Markdown: markdown,
		Status:   status,
	})
}

func analysisMessageTitle(req analyzeQuery) string {
	title := strings.TrimSpace(analysisRoutingQuestion(req.Question))
	if title == "" {
		title = fmt.Sprintf("Luận giải %s", req.Entity)
	}
	if len([]rune(title)) > 96 {
		runes := []rune(title)
		title = string(runes[:96]) + "…"
	}
	return title
}

func fatalAnalysisToolError(event analysis.Event) (bool, string) {
	if event.Type != analysis.EventToolResult || event.Tool == nil || strings.ToLower(strings.TrimSpace(event.Tool.State)) != "error" {
		return false, ""
	}
	output := toolOutputText(event.Tool.Output)
	if !strings.Contains(strings.ToLower(output), "not connected") {
		return false, ""
	}
	name := strings.TrimSpace(event.Tool.Name)
	if name == "" {
		name = "MCP tool"
	}
	return true, fmt.Sprintf("OpenCode MCP tool %s is not connected; restart the OpenCode server or reconnect MCP before running analysis again.", name)
}

func toolOutputText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text
	}
	var value any
	if err := json.Unmarshal(raw, &value); err == nil {
		encoded, err := json.Marshal(value)
		if err == nil {
			return string(encoded)
		}
	}
	return string(raw)
}

func (s *Server) isRunActive(runID string) bool {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	_, ok := s.activeRuns[runID]
	return ok
}

func analysisRunLeaseExpired(run store.AnalysisRun, now time.Time) bool {
	return run.Status == store.AnalysisRunRunning && run.LeaseUntil != nil && !run.LeaseUntil.After(now)
}
