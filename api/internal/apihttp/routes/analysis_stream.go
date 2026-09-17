package routes

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"tuvi/internal/analysis"
	"tuvi/internal/board"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func (s *Server) persistHistoryAnalysis(ctx context.Context, record store.ChartRecord, req analyzeQuery, markdown string, trace json.RawMessage) (store.AnalysisSection, error) {
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return store.AnalysisSection{}, nil
	}
	title := analysisMessageTitle(req)
	scope := "history." + req.Scope
	input := store.AnalysisInput{
		Signature:  analysisSignature(record, scope, req.Entity, req.Time, "opencode/gpt-5.5", req.Question),
		ChartID:    record.ID,
		EntityAddr: req.Entity,
		Scope:      scope,
		Time:       req.Time,
		Locale:     "vi",
		Model:      "opencode/gpt-5.5",
		Title:      title,
		Markdown:   markdown,
		Refs: []store.AnalysisRef{{
			Kind: "chart",
			ID:   record.ID,
		}},
		Trace:  trace,
		Status: store.AnalysisStatusFinal,
	}
	if len(input.Trace) == 0 {
		input.Trace = json.RawMessage(fmt.Sprintf(`{"source":"apihttp.stream_history","prompt_version":%q}`, analysis.SystemPromptVersion))
	}
	return s.analysisRepo.UpsertAnalysis(ctx, input)
}

func userFacingAnalysisMarkdown(markdown string) string {
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return ""
	}
	if strings.HasPrefix(markdown, "## 1.") {
		return markdown
	}
	if idx := strings.Index(markdown, "\n## 1."); idx >= 0 {
		return strings.TrimSpace(markdown[idx+1:])
	}
	if idx := strings.Index(markdown, "## 1."); idx >= 0 {
		return strings.TrimSpace(markdown[idx:])
	}
	return markdown
}

func (s *Server) normalizeAnalysisEvent(ctx context.Context, record store.ChartRecord, req analyzeQuery, signature string, event analysis.Event, trace *analysisTraceBuilder) (analysis.Event, error) {
	if event.Section == nil {
		return event, nil
	}
	input := *event.Section
	input.ChartID = record.ID
	input.EntityAddr = req.Entity
	input.Scope = req.Scope
	input.Time = req.Time
	if input.Signature == "" {
		input.Signature = signature
	}
	if input.Locale == "" {
		input.Locale = "vi"
	}
	if len(input.Trace) == 0 {
		input.Trace = trace.raw("")
	}
	stored, err := s.analysisRepo.UpsertAnalysis(ctx, input)
	if err != nil {
		return event, err
	}
	sectionInput := store.AnalysisInput{
		Signature:  stored.Signature,
		ChartID:    stored.ChartID,
		EntityAddr: stored.EntityAddr,
		Scope:      stored.Scope,
		Time:       stored.Time,
		Locale:     stored.Locale,
		Model:      stored.Model,
		Title:      stored.Title,
		Markdown:   stored.Markdown,
		Refs:       stored.Refs,
		Trace:      stored.Trace,
		Status:     stored.Status,
	}
	event.Section = &sectionInput
	return event, nil
}

func (s *Server) ensureBaselineMemory(ctx context.Context, record store.ChartRecord) ([]analysis.Event, error) {
	events := []analysis.Event{
		{Type: analysis.EventState, State: &analysis.StateEvent{State: "load_memory", Label: "Checking baseline analysis memory"}},
	}
	nc, err := s.natalForRecord(record)
	if err != nil {
		return events, err
	}
	dto, err := board.Build(nc, s.conv)
	if err != nil {
		return events, err
	}
	view, err := project.NatalView(nc, s.conv)
	if err != nil {
		return events, err
	}
	matches := pattern.Detect(view)
	events = append(events, analysis.Event{Type: analysis.EventState, State: &analysis.StateEvent{State: "build_baseline", Label: "Ensuring whole-chart baseline exists before specific analysis"}})

	sections := baselineSections(record, nc, dto, matches, s.conv)
	for _, input := range sections {
		updated, status, err := s.upsertAnalysisIfMissing(ctx, record, input)
		if err != nil {
			return events, err
		}
		events = append(events, analysis.Event{Type: analysis.EventMemoryUpdate, MemoryUpdate: &analysis.MemoryUpdateEvent{
			Scope:      updated.Scope,
			EntityAddr: updated.EntityAddr,
			Status:     status,
		}})
	}
	return events, nil
}

func (s *Server) upsertAnalysisIfMissing(ctx context.Context, record store.ChartRecord, input store.AnalysisInput) (store.AnalysisSection, string, error) {
	existing, err := s.analysisRepo.GetAnalysis(ctx, store.AnalysisQuery{
		ChartID:    record.ID,
		EntityAddr: input.EntityAddr,
		Scope:      input.Scope,
		Time:       input.Time,
		Status:     store.AnalysisStatusFinal,
	})
	if err != nil {
		return store.AnalysisSection{}, "error", err
	}
	if len(existing) > 0 {
		return existing[0], "reused", nil
	}
	input.ChartID = record.ID
	input.Locale = "vi"
	input.Model = "tuvi-deterministic/m4"
	input.Status = store.AnalysisStatusFinal
	if len(input.Trace) == 0 {
		input.Trace = json.RawMessage(fmt.Sprintf(`{"source":"apihttp.baseline_preflight","prompt_version":%q}`, analysis.SystemPromptVersion))
	}
	input.Signature = analysisSignature(record, input.Scope, input.EntityAddr, input.Time, input.Model, "baseline-preflight")
	section, err := s.analysisRepo.UpsertAnalysis(ctx, input)
	if err != nil {
		return store.AnalysisSection{}, "error", err
	}
	return section, "updated", nil
}

func runEventPayload(event analysis.Event) (string, json.RawMessage, string, error) {
	eventType := string(event.Type)
	var data any
	text := ""
	switch event.Type {
	case analysis.EventState:
		if event.State == nil {
			data = map[string]bool{"ok": true}
		} else {
			data = event.State
		}
	case analysis.EventMemoryUpdate:
		if event.MemoryUpdate == nil {
			data = map[string]bool{"ok": true}
		} else {
			data = event.MemoryUpdate
		}
	case analysis.EventValidation:
		if event.Validation == nil {
			data = map[string]bool{"ok": true}
		} else {
			data = event.Validation
		}
	case analysis.EventUsage:
		if event.Usage == nil {
			data = map[string]bool{"ok": true}
		} else {
			data = event.Usage
		}
	case analysis.EventSection:
		if event.Section == nil {
			data = map[string]bool{"ok": true}
		} else {
			data = event.Section
		}
	case analysis.EventToolCall, analysis.EventToolResult:
		if event.Tool == nil {
			data = map[string]bool{"ok": true}
		} else {
			data = event.Tool
		}
	case analysis.EventDelta, analysis.EventError, analysis.EventThinking:
		text = event.Text
		data = map[string]string{"text": event.Text}
	case analysis.EventDone:
		data = map[string]bool{"ok": true}
	default:
		if event.Text != "" {
			text = event.Text
			data = map[string]string{"text": event.Text}
		} else {
			data = map[string]bool{"ok": true}
		}
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return eventType, nil, text, err
	}
	return eventType, payload, text, nil
}

func AfterSeqFromRequest(r *http.Request) int64 {
	raw := strings.TrimSpace(r.Header.Get("Last-Event-ID"))
	if raw == "" {
		raw = strings.TrimSpace(r.URL.Query().Get("after"))
	}
	if raw == "" {
		return 0
	}
	seq, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || seq < 0 {
		return 0
	}
	return seq
}

func afterSeqFromRequest(r *http.Request) int64 {
	return AfterSeqFromRequest(r)
}

func analysisRunStatusTerminal(status string) bool {
	switch status {
	case store.AnalysisRunDone, store.AnalysisRunError, store.AnalysisRunCancelled, store.AnalysisRunInterrupted:
		return true
	default:
		return false
	}
}

func analysisSectionInput(section store.AnalysisSection) *store.AnalysisInput {
	return &store.AnalysisInput{
		Signature:  section.Signature,
		ChartID:    section.ChartID,
		EntityAddr: section.EntityAddr,
		Scope:      section.Scope,
		Time:       section.Time,
		Locale:     section.Locale,
		Model:      section.Model,
		Title:      section.Title,
		Markdown:   section.Markdown,
		Refs:       section.Refs,
		Trace:      section.Trace,
		Status:     section.Status,
	}
}
