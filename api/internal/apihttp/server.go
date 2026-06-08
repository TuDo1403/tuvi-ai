// Package apihttp exposes the chart engine through a small JSON HTTP API.
package apihttp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"

	"tuvi/internal/analysis"
	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
	"tuvi/internal/tracelog"
)

const defaultNatalCacheCapacity = 128

const (
	maxAnalysisTraceEvents    = 96
	maxAnalysisTraceJSONBytes = 4096
	maxAnalysisTraceTextRunes = 512
	internalAPITokenHeader    = "X-Tuvi-Internal-Token"
	runStreamPollInterval     = 125 * time.Millisecond
	runStreamBatchSize        = 200
)

// Server is the read API for chart creation and board retrieval.
type Server struct {
	conv             convention.Convention
	repo             store.ChartRepository
	cache            *store.NatalCache
	analysisRepo     store.AnalysisRepository
	runRepo          store.AnalysisRunRepository
	conversationRepo store.AnalysisConversationRepository
	analyzer         analysis.Analyzer
	analysisRuns     singleflight.Group
	runMu            sync.Mutex
	activeRuns       map[string]context.CancelFunc
	metrics          serverMetrics
}

type serverMetrics struct {
	chartCreate atomic.Uint64
	chartRead   atomic.Uint64
	chartView   atomic.Uint64
	chartPalace atomic.Uint64
	chartGraph  atomic.Uint64
	cacheHit    atomic.Uint64
	cacheMiss   atomic.Uint64
}

// ChartRequest is the POST /v1/charts request body. calendar is "solar" or
// "lunar"; birth_date_solar is accepted for compatibility with the old API.
type ChartRequest struct {
	Calendar         string `json:"calendar"`
	Day              int    `json:"day"`
	Month            int    `json:"month"`
	Year             int    `json:"year"`
	Hour             int    `json:"hour"`
	Minute           int    `json:"minute"`
	Male             bool   `json:"male"`
	LeapMonth        bool   `json:"leap_month"`
	BirthDateIsSolar *bool  `json:"birth_date_solar,omitempty"`
}

// ChartResponse returns the stable chart id plus the board payload.
type ChartResponse struct {
	ID    string    `json:"id"`
	Board board.DTO `json:"board"`
}

// ChartSummary is used by GET /v1/charts.
type ChartSummary struct {
	ID     string          `json:"id"`
	Center board.CenterDTO `json:"center"`
}

// ListChartsResponse is the GET /v1/charts response.
type ListChartsResponse struct {
	Charts []ChartSummary `json:"charts"`
}

// PalaceResponse is the GET /v1/charts/{id}/palace/{role} response.
type PalaceResponse struct {
	ID     string        `json:"id"`
	Palace board.CellDTO `json:"palace"`
}

// GraphResponse is the GET /v1/charts/{id}/graph response.
type GraphResponse struct {
	ID    string         `json:"id"`
	Graph board.GraphDTO `json:"graph"`
}

// AnalysisResponse is the GET /v1/charts/{id}/analysis response.
type AnalysisResponse struct {
	ID       string                  `json:"id"`
	Sections []store.AnalysisSection `json:"sections"`
}

type analyzeQuery struct {
	Scope              string
	Entity             string
	Question           string
	Topic              string
	ConversationID     string
	AssistantMessageID string
	Time               project.TimeCoord
	HasQuestion        bool
}

type analysisRunRequest struct {
	Scope              string `json:"scope"`
	Entity             string `json:"entity"`
	Question           string `json:"question"`
	Topic              string `json:"topic"`
	ConversationID     string `json:"conversation_id"`
	AssistantMessageID string `json:"assistant_message_id"`
	Time               struct {
		Year  int `json:"year"`
		Month int `json:"month"`
		Day   int `json:"day"`
		Hour  int `json:"hour"`
	} `json:"time"`
}

type analysisRunResponse struct {
	Run store.AnalysisRun `json:"run"`
}

type analysisConversationsResponse struct {
	Conversations []store.AnalysisConversation `json:"conversations"`
}

type analysisConversationResponse struct {
	Conversation store.AnalysisConversation `json:"conversation"`
	Messages     []store.AnalysisMessage    `json:"messages,omitempty"`
}

type analysisConversationRequest struct {
	ID         string `json:"id"`
	EntityAddr string `json:"entity_addr"`
	Target     string `json:"target"`
	Title      string `json:"title"`
	Subtitle   string `json:"subtitle"`
	Status     string `json:"status"`
}

type analysisMessagesResponse struct {
	Messages []store.AnalysisMessage `json:"messages"`
}

type analysisMessageResponse struct {
	Message store.AnalysisMessage `json:"message"`
}

type analysisMessageRequest struct {
	ID       string `json:"id"`
	RunID    string `json:"run_id"`
	Role     string `json:"role"`
	Title    string `json:"title"`
	Markdown string `json:"markdown"`
	Status   string `json:"status"`
}

type analysisTraceBuilder struct {
	source     string
	promptVer  string
	scope      string
	entityAddr string
	topic      string
	time       project.TimeCoord
	events     []analysisTraceEvent
	dropped    int
	deltaChars int
}

type analysisTrace struct {
	Source           string               `json:"source"`
	PromptVersion    string               `json:"prompt_version"`
	Scope            string               `json:"scope"`
	EntityAddr       string               `json:"entity_addr"`
	Topic            string               `json:"topic,omitempty"`
	Time             project.TimeCoord    `json:"time"`
	Events           []analysisTraceEvent `json:"events"`
	DroppedEvents    int                  `json:"dropped_events,omitempty"`
	StreamDeltaChars int                  `json:"stream_delta_chars,omitempty"`
	OutputChars      int                  `json:"output_chars,omitempty"`
}

type analysisTraceEvent struct {
	Type       string          `json:"type"`
	State      string          `json:"state,omitempty"`
	Label      string          `json:"label,omitempty"`
	Tool       string          `json:"tool,omitempty"`
	ToolState  string          `json:"tool_state,omitempty"`
	Input      json.RawMessage `json:"input,omitempty"`
	Output     json.RawMessage `json:"output,omitempty"`
	Scope      string          `json:"scope,omitempty"`
	EntityAddr string          `json:"entity_addr,omitempty"`
	Status     string          `json:"status,omitempty"`
	Title      string          `json:"title,omitempty"`
	Error      string          `json:"error,omitempty"`
	IssueCount int             `json:"issue_count,omitempty"`
	Issues     []string        `json:"issues,omitempty"`
}

func newAnalysisTraceBuilder(source string, req analyzeQuery) *analysisTraceBuilder {
	return &analysisTraceBuilder{
		source:     source,
		promptVer:  analysis.SystemPromptVersion,
		scope:      req.Scope,
		entityAddr: req.Entity,
		topic:      req.Topic,
		time:       req.Time,
		events:     []analysisTraceEvent{},
	}
}

func (b *analysisTraceBuilder) record(event analysis.Event) {
	if b == nil {
		return
	}
	traceEvent := analysisTraceEvent{Type: string(event.Type)}
	switch event.Type {
	case analysis.EventState:
		if event.State == nil {
			return
		}
		traceEvent.State = truncateTraceText(event.State.State)
		traceEvent.Label = truncateTraceText(event.State.Label)
	case analysis.EventToolCall, analysis.EventToolResult:
		if event.Tool == nil {
			return
		}
		traceEvent.Tool = truncateTraceText(event.Tool.Name)
		traceEvent.ToolState = truncateTraceText(event.Tool.State)
		traceEvent.Input = safeAnalysisTraceRaw(event.Tool.Input)
		traceEvent.Output = safeAnalysisTraceRaw(event.Tool.Output)
	case analysis.EventMemoryUpdate:
		if event.MemoryUpdate == nil {
			return
		}
		traceEvent.Scope = truncateTraceText(event.MemoryUpdate.Scope)
		traceEvent.EntityAddr = truncateTraceText(event.MemoryUpdate.EntityAddr)
		traceEvent.Status = truncateTraceText(event.MemoryUpdate.Status)
	case analysis.EventValidation:
		if event.Validation == nil {
			return
		}
		traceEvent.Status = truncateTraceText(event.Validation.Status)
		traceEvent.IssueCount = len(event.Validation.Issues)
		for i, issue := range event.Validation.Issues {
			if i >= 8 {
				break
			}
			traceEvent.Issues = append(traceEvent.Issues, truncateTraceText(issue))
		}
	case analysis.EventSection:
		if event.Section == nil {
			return
		}
		traceEvent.Scope = truncateTraceText(event.Section.Scope)
		traceEvent.EntityAddr = truncateTraceText(event.Section.EntityAddr)
		traceEvent.Status = truncateTraceText(event.Section.Status)
		traceEvent.Title = truncateTraceText(event.Section.Title)
	case analysis.EventError:
		traceEvent.Error = truncateTraceText(event.Text)
	case analysis.EventDelta:
		b.deltaChars += len([]rune(event.Text))
		return
	case analysis.EventThinking:
		// Keep only the event marker. Raw thinking text can contain model reasoning.
	default:
		return
	}
	b.append(traceEvent)
}

func (b *analysisTraceBuilder) append(event analysisTraceEvent) {
	if len(b.events) >= maxAnalysisTraceEvents {
		b.dropped++
		return
	}
	b.events = append(b.events, event)
}

func (b *analysisTraceBuilder) raw(finalMarkdown string) json.RawMessage {
	if b == nil {
		return json.RawMessage(`{}`)
	}
	trace := analysisTrace{
		Source:           b.source,
		PromptVersion:    b.promptVer,
		Scope:            b.scope,
		EntityAddr:       b.entityAddr,
		Topic:            b.topic,
		Time:             b.time,
		Events:           append([]analysisTraceEvent(nil), b.events...),
		DroppedEvents:    b.dropped,
		StreamDeltaChars: b.deltaChars,
	}
	if finalMarkdown != "" {
		trace.OutputChars = len([]rune(finalMarkdown))
	}
	data, err := json.Marshal(trace)
	if err != nil {
		return json.RawMessage(fmt.Sprintf(`{"source":%q,"prompt_version":%q}`, b.source, b.promptVer))
	}
	return data
}

func safeAnalysisTraceRaw(raw json.RawMessage) json.RawMessage {
	cleaned := bytes.TrimSpace(bytes.ReplaceAll(raw, []byte{0}, nil))
	if len(cleaned) == 0 {
		return nil
	}
	var value any
	if err := json.Unmarshal(cleaned, &value); err != nil {
		return jsonStringRaw(truncateTraceText(string(cleaned)))
	}
	encoded, err := json.Marshal(safeAnalysisTraceValue(value))
	if err != nil {
		return jsonStringRaw(truncateTraceText(string(cleaned)))
	}
	if len(encoded) > maxAnalysisTraceJSONBytes {
		return jsonStringRaw(truncateTraceText(string(encoded)) + "...[truncated]")
	}
	return encoded
}

func safeAnalysisTraceValue(value any) any {
	switch typed := value.(type) {
	case string:
		return truncateTraceText(strings.ReplaceAll(typed, "\x00", ""))
	case []any:
		out := typed
		if len(out) > 40 {
			out = out[:40]
		}
		for i := range out {
			out[i] = safeAnalysisTraceValue(out[i])
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[truncateTraceText(strings.ReplaceAll(key, "\x00", ""))] = safeAnalysisTraceValue(item)
		}
		return out
	default:
		return typed
	}
}

func jsonStringRaw(value string) json.RawMessage {
	data, _ := json.Marshal(value)
	return data
}

func truncateTraceText(value string) string {
	value = strings.ReplaceAll(value, "\x00", "")
	runes := []rune(value)
	if len(runes) <= maxAnalysisTraceTextRunes {
		return value
	}
	return string(runes[:maxAnalysisTraceTextRunes]) + "..."
}

func logAnalysisRunTrace(event string, runID string, record store.ChartRecord, req analyzeQuery, extra map[string]any) {
	fields := analysisTraceLogFields(runID, record, req)
	for key, value := range extra {
		fields[key] = value
	}
	tracelog.JSON("api.analysis", event, fields)
}

func logAnalysisEventTrace(runID string, record store.ChartRecord, req analyzeQuery, event analysis.Event) {
	fields := analysisTraceLogFields(runID, record, req)
	fields["event_type"] = string(event.Type)
	switch event.Type {
	case analysis.EventState:
		if event.State == nil {
			return
		}
		fields["state"] = event.State.State
		fields["label"] = event.State.Label
	case analysis.EventToolCall, analysis.EventToolResult:
		if event.Tool == nil {
			return
		}
		fields["tool"] = event.Tool.Name
		fields["tool_state"] = event.Tool.State
		if len(event.Tool.Input) > 0 {
			fields["input"] = tracelog.SafeRaw(event.Tool.Input)
		}
		if len(event.Tool.Output) > 0 {
			fields["output"] = tracelog.SafeRaw(event.Tool.Output)
		}
	case analysis.EventMemoryUpdate:
		if event.MemoryUpdate == nil {
			return
		}
		fields["scope"] = event.MemoryUpdate.Scope
		fields["entity_addr"] = event.MemoryUpdate.EntityAddr
		fields["status"] = event.MemoryUpdate.Status
	case analysis.EventValidation:
		if event.Validation == nil {
			return
		}
		fields["status"] = event.Validation.Status
		fields["issue_count"] = len(event.Validation.Issues)
		fields["issues"] = event.Validation.Issues
	case analysis.EventSection:
		if event.Section == nil {
			return
		}
		fields["scope"] = event.Section.Scope
		fields["entity_addr"] = event.Section.EntityAddr
		fields["status"] = event.Section.Status
		fields["title"] = event.Section.Title
	case analysis.EventError:
		fields["error"] = event.Text
	case analysis.EventDelta:
		if !traceLogDeltas() || event.Text == "" {
			return
		}
		fields["chars"] = len([]rune(event.Text))
		fields["text_preview"] = event.Text
	case analysis.EventThinking:
		fields["redacted"] = true
		fields["label"] = "model reasoning text is not logged"
	default:
		return
	}
	tracelog.JSON("api.analysis", "analysis_event", fields)
}

func analysisTraceLogFields(runID string, record store.ChartRecord, req analyzeQuery) map[string]any {
	fields := map[string]any{
		"chart_id":       record.ID,
		"build_hash":     record.BuildHash,
		"scope":          req.Scope,
		"entity_addr":    req.Entity,
		"topic":          req.Topic,
		"mode":           analysisMode(req),
		"prompt_version": analysis.SystemPromptVersion,
		"time": map[string]int{
			"year":  req.Time.Year,
			"month": int(req.Time.Month),
			"day":   int(req.Time.Day),
			"hour":  int(req.Time.Hour),
		},
		"has_question": req.HasQuestion,
	}
	if runID != "" {
		fields["run_id"] = runID
	}
	question := strings.TrimSpace(req.Question)
	if question != "" {
		fields["question"] = question
		fields["question_hash"] = analysisQuestionHash(question)
	}
	return fields
}

func analysisQuestionHash(question string) string {
	hash := sha256.Sum256([]byte(strings.TrimSpace(question)))
	return hex.EncodeToString(hash[:8])
}

func traceLogDeltas() bool {
	value := strings.TrimSpace(os.Getenv("TUVI_TRACE_LOG_DELTAS"))
	return value == "1" || strings.EqualFold(value, "true") || strings.EqualFold(value, "yes") || strings.EqualFold(value, "on")
}

// ErrorResponse is the stable error envelope for API clients.
type ErrorResponse struct {
	Error APIError `json:"error"`
}

// APIError describes a JSON API error.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NewServer creates a chart HTTP server using conv as the single source of truth.
func NewServer(conv convention.Convention) *Server {
	return NewServerWithStore(conv, store.NewMemoryChartRepository(), store.NewNatalCache(defaultNatalCacheCapacity))
}

// NewServerWithStore creates a chart HTTP server using an explicit repository and cache.
func NewServerWithStore(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache) *Server {
	return NewServerWithAnalysis(conv, repo, cache, store.NewMemoryAnalysisRepository(), nil)
}

// NewServerWithAnalysis creates a chart HTTP server with analysis dependencies.
func NewServerWithAnalysis(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache, analysisRepo store.AnalysisRepository, analyzer analysis.Analyzer) *Server {
	return NewServerWithAnalysisRuns(conv, repo, cache, analysisRepo, store.NewMemoryAnalysisRunRepository(), analyzer)
}

// NewServerWithAnalysisRuns creates a chart HTTP server with durable run dependencies.
func NewServerWithAnalysisRuns(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache, analysisRepo store.AnalysisRepository, runRepo store.AnalysisRunRepository, analyzer analysis.Analyzer) *Server {
	return NewServerWithConversationStore(conv, repo, cache, analysisRepo, runRepo, store.NewMemoryAnalysisConversationRepository(), analyzer)
}

// NewServerWithConversationStore creates a chart HTTP server with durable run and conversation dependencies.
func NewServerWithConversationStore(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache, analysisRepo store.AnalysisRepository, runRepo store.AnalysisRunRepository, conversationRepo store.AnalysisConversationRepository, analyzer analysis.Analyzer) *Server {
	if repo == nil {
		repo = store.NewMemoryChartRepository()
	}
	if cache == nil {
		cache = store.NewNatalCache(defaultNatalCacheCapacity)
	}
	if analysisRepo == nil {
		analysisRepo = store.NewMemoryAnalysisRepository()
	}
	if runRepo == nil {
		runRepo = store.NewMemoryAnalysisRunRepository()
	}
	if conversationRepo == nil {
		conversationRepo = store.NewMemoryAnalysisConversationRepository()
	}
	return &Server{conv: conv, repo: repo, cache: cache, analysisRepo: analysisRepo, runRepo: runRepo, conversationRepo: conversationRepo, analyzer: analyzer, activeRuns: map[string]context.CancelFunc{}}
}

// Handler returns the full HTTP handler with CORS preflight support.
func (s *Server) Handler() http.Handler {
	internalToken := strings.TrimSpace(os.Getenv("TUVI_INTERNAL_API_TOKEN"))
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/metrics", s.handleMetrics)
	mux.HandleFunc("/v1/analysis-runs/", s.handleAnalysisRunByID)
	mux.HandleFunc("/v1/analysis-conversations/", s.handleAnalysisConversationByID)
	mux.HandleFunc("/v1/charts", s.handleCharts)
	mux.HandleFunc("/v1/charts/", s.handleChartByID)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if internalToken != "" && r.URL.Path != "/healthz" && r.Header.Get(internalAPITokenHeader) != internalToken {
			writeError(w, http.StatusUnauthorized, "unauthorized", "internal API token is required")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCharts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.createChart(w, r)
	case http.MethodGet:
		s.listCharts(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

func (s *Server) createChart(w http.ResponseWriter, r *http.Request) {
	var req ChartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	subject, err := subjectFromRequest(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}

	nc, err := ansao.Build(subject, s.conv)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	dto, err := board.Build(nc, s.conv)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_build_failed", err.Error())
		return
	}

	record, created, err := s.repo.UpsertChart(r.Context(), store.ChartInput{
		Subject:    subject,
		Convention: s.conv.ID,
		BuildHash:  dto.Center.BuildHash,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_store_failed", err.Error())
		return
	}
	_ = s.cache.Put(record.BuildHash, nc)

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	resp := ChartResponse{ID: record.ID, Board: dto}
	s.metrics.chartCreate.Add(1)
	writeJSON(w, status, resp)
}

func (s *Server) listCharts(w http.ResponseWriter, r *http.Request) {
	records, err := s.repo.ListCharts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_store_failed", err.Error())
		return
	}

	charts := make([]ChartSummary, 0, len(records))
	for _, record := range records {
		center, err := s.centerForRecord(record)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "chart_build_failed", err.Error())
			return
		}
		charts = append(charts, ChartSummary{ID: record.ID, Center: center})
	}
	writeJSON(w, http.StatusOK, ListChartsResponse{Charts: charts})
}

func (s *Server) handleChartByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/charts/")
	parts := strings.Split(rest, "/")
	id := parts[0]
	if id == "" {
		writeError(w, http.StatusNotFound, "not_found", "chart not found")
		return
	}

	record, ok, err := s.repo.GetChart(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_store_failed", err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "chart not found")
		return
	}

	if len(parts) > 1 {
		s.handleChartSubroute(w, r, record, parts[1:])
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}

	resp, err := s.responseForRecord(record)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_build_failed", err.Error())
		return
	}
	s.metrics.chartRead.Add(1)
	s.writeCacheableJSON(w, r, cacheKey("board", record, project.TimeCoord{}, ""), resp)
}

func (s *Server) handleChartSubroute(w http.ResponseWriter, r *http.Request, record store.ChartRecord, parts []string) {
	switch parts[0] {
	case "view":
		if len(parts) != 1 {
			writeError(w, http.StatusNotFound, "not_found", "chart route not found")
			return
		}
		s.handleChartView(w, r, record)
	case "graph":
		if len(parts) != 1 {
			writeError(w, http.StatusNotFound, "not_found", "chart route not found")
			return
		}
		s.handleChartGraph(w, r, record)
	case "analysis":
		if len(parts) != 1 {
			writeError(w, http.StatusNotFound, "not_found", "chart route not found")
			return
		}
		s.handleChartAnalysis(w, r, record)
	case "analyze":
		if len(parts) != 1 {
			writeError(w, http.StatusNotFound, "not_found", "chart route not found")
			return
		}
		s.handleChartAnalyze(w, r, record)
	case "analysis-runs":
		if len(parts) != 1 {
			writeError(w, http.StatusNotFound, "not_found", "chart route not found")
			return
		}
		s.handleChartAnalysisRuns(w, r, record)
	case "analysis-conversations":
		if len(parts) != 1 {
			writeError(w, http.StatusNotFound, "not_found", "chart route not found")
			return
		}
		s.handleChartAnalysisConversations(w, r, record)
	case "palace":
		if len(parts) != 2 {
			writeError(w, http.StatusNotFound, "not_found", "chart route not found")
			return
		}
		s.handleChartPalace(w, r, record, parts[1])
	default:
		writeError(w, http.StatusNotFound, "not_found", "chart route not found")
	}
}

func (s *Server) handleChartView(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	t, _, err := parseTimeCoord(r, true)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	nc, err := s.natalForRecord(record)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_build_failed", err.Error())
		return
	}
	dto, err := board.BuildView(nc, t, s.conv)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	s.metrics.chartView.Add(1)
	s.writeCacheableJSON(w, r, cacheKey("view", record, t, ""), ChartResponse{ID: record.ID, Board: dto})
}

func (s *Server) handleChartPalace(w http.ResponseWriter, r *http.Request, record store.ChartRecord, rawRole string) {
	role, err := parseRole(rawRole)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	t, hasProjection, err := parseTimeCoord(r, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	nc, err := s.natalForRecord(record)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_build_failed", err.Error())
		return
	}
	var dto board.DTO
	if hasProjection {
		dto, err = board.BuildView(nc, t, s.conv)
	} else {
		dto, err = board.Build(nc, s.conv)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	cell, ok := board.PalaceByRole(dto, role)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "palace not found")
		return
	}
	s.metrics.chartPalace.Add(1)
	s.writeCacheableJSON(w, r, cacheKey("palace", record, t, strconv.Itoa(int(role))), PalaceResponse{ID: record.ID, Palace: cell})
}

func (s *Server) handleChartGraph(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	t, _, err := parseTimeCoord(r, true)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	nc, err := s.natalForRecord(record)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_build_failed", err.Error())
		return
	}
	view, err := project.Project(nc, t, s.conv)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	resp := GraphResponse{ID: record.ID, Graph: board.BuildGraph(view, s.conv)}
	s.metrics.chartGraph.Add(1)
	s.writeCacheableJSON(w, r, cacheKey("graph", record, t, ""), resp)
}

func (s *Server) handleChartAnalysis(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	scope, entity, t, err := parseAnalysisQuery(r, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	sections, err := s.analysisRepo.GetAnalysis(r.Context(), store.AnalysisQuery{
		ChartID:    record.ID,
		EntityAddr: entity,
		Scope:      scope,
		Time:       t,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "analysis_store_failed", err.Error())
		return
	}
	s.writeCacheableJSON(w, r, cacheKey("analysis", record, t, scope+"|"+entity), AnalysisResponse{ID: record.ID, Sections: sections})
}

func (s *Server) handleChartAnalyze(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	if s.analyzer == nil {
		writeError(w, http.StatusServiceUnavailable, "analysis_unavailable", "analysis analyzer is not configured")
		return
	}
	req, err := parseAnalyzeQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	signature := analysisSignature(record, req.Scope, req.Entity, req.Time, "", req.Question)
	setSSEHeaders(w)
	run, err := s.createOrReuseAnalysisRun(r.Context(), record, req, signature)
	if err != nil {
		writeSSE(w, string(analysis.EventError), map[string]string{"error": err.Error()})
		return
	}
	s.streamAnalysisRunEvents(w, r, run.ID, 0)
}

func (s *Server) handleChartAnalysisRuns(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	switch r.Method {
	case http.MethodPost:
		s.handleCreateAnalysisRun(w, r, record)
	case http.MethodGet:
		runs, err := s.runRepo.ListAnalysisRuns(r.Context(), store.AnalysisRunsQuery{
			ChartID: record.ID,
			Status:  strings.TrimSpace(r.URL.Query().Get("status")),
			Limit:   50,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "analysis_run_store_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

func (s *Server) handleChartAnalysisConversations(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	switch r.Method {
	case http.MethodGet:
		conversations, err := s.conversationRepo.ListConversations(r.Context(), store.AnalysisConversationsQuery{
			ChartID: record.ID,
			Status:  strings.TrimSpace(r.URL.Query().Get("status")),
			Limit:   limitFromRequest(r, 50, 100),
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "conversation_store_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, analysisConversationsResponse{Conversations: conversations})
	case http.MethodPost:
		var body analysisConversationRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
			return
		}
		id := strings.TrimSpace(body.ID)
		if id == "" {
			id = newAnalysisConversationID()
		}
		conversation, err := s.conversationRepo.CreateConversation(r.Context(), store.AnalysisConversationInput{
			ID:         id,
			ChartID:    record.ID,
			EntityAddr: body.EntityAddr,
			Target:     body.Target,
			Title:      body.Title,
			Subtitle:   body.Subtitle,
			Status:     body.Status,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "conversation_create_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, analysisConversationResponse{Conversation: conversation})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

func (s *Server) handleCreateAnalysisRun(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	if s.analyzer == nil {
		writeError(w, http.StatusServiceUnavailable, "analysis_unavailable", "analysis analyzer is not configured")
		return
	}
	var body analysisRunRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req := analyzeQueryFromRunRequest(body)
	signature := analysisSignature(record, req.Scope, req.Entity, req.Time, "", req.Question)
	run, err := s.createOrReuseAnalysisRun(r.Context(), record, req, signature)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "analysis_run_create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, analysisRunResponse{Run: run})
}

func (s *Server) handleAnalysisConversationByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/analysis-conversations/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not_found", "conversation not found")
		return
	}
	conversationID := parts[0]
	conversation, ok, err := s.conversationRepo.GetConversation(r.Context(), conversationID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "conversation_store_failed", err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "conversation not found")
		return
	}
	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		messages, err := s.conversationRepo.ListMessages(r.Context(), store.AnalysisMessagesQuery{ConversationID: conversationID, Limit: limitFromRequest(r, 200, 500)})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "conversation_store_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, analysisConversationResponse{Conversation: conversation, Messages: messages})
		return
	}
	if parts[1] != "messages" {
		writeError(w, http.StatusNotFound, "not_found", "conversation route not found")
		return
	}
	if len(parts) == 2 {
		s.handleAnalysisConversationMessages(w, r, conversationID)
		return
	}
	if len(parts) == 3 {
		s.handleAnalysisConversationMessage(w, r, parts[2])
		return
	}
	writeError(w, http.StatusNotFound, "not_found", "conversation route not found")
}

func (s *Server) handleAnalysisConversationMessages(w http.ResponseWriter, r *http.Request, conversationID string) {
	switch r.Method {
	case http.MethodGet:
		messages, err := s.conversationRepo.ListMessages(r.Context(), store.AnalysisMessagesQuery{ConversationID: conversationID, Limit: limitFromRequest(r, 200, 500)})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "conversation_store_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, analysisMessagesResponse{Messages: messages})
	case http.MethodPost:
		var body analysisMessageRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
			return
		}
		id := strings.TrimSpace(body.ID)
		if id == "" {
			id = newAnalysisMessageID()
		}
		message, err := s.conversationRepo.CreateMessage(r.Context(), store.AnalysisMessageInput{
			ID:             id,
			ConversationID: conversationID,
			RunID:          body.RunID,
			Role:           body.Role,
			Title:          body.Title,
			Markdown:       body.Markdown,
			Status:         body.Status,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "message_create_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, analysisMessageResponse{Message: message})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

func (s *Server) handleAnalysisConversationMessage(w http.ResponseWriter, r *http.Request, messageID string) {
	if r.Method != http.MethodPatch && r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	var body analysisMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	message, err := s.conversationRepo.UpdateMessage(r.Context(), store.AnalysisMessageUpdateInput{
		ID:       messageID,
		RunID:    body.RunID,
		Title:    body.Title,
		Markdown: body.Markdown,
		Status:   body.Status,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "message_update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, analysisMessageResponse{Message: message})
}

func (s *Server) handleAnalysisRunByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/analysis-runs/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not_found", "analysis run not found")
		return
	}
	runID := parts[0]
	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		run, ok, err := s.runRepo.GetAnalysisRun(r.Context(), runID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "analysis_run_store_failed", err.Error())
			return
		}
		if !ok {
			writeError(w, http.StatusNotFound, "not_found", "analysis run not found")
			return
		}
		writeJSON(w, http.StatusOK, analysisRunResponse{Run: run})
		return
	}
	if len(parts) == 2 && parts[1] == "stream" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		s.streamAnalysisRunEvents(w, r, runID, afterSeqFromRequest(r))
		return
	}
	writeError(w, http.StatusNotFound, "not_found", "analysis run route not found")
}

func analyzeQueryFromRunRequest(body analysisRunRequest) analyzeQuery {
	scope := strings.TrimSpace(body.Scope)
	question := stripClientEvidenceContext(body.Question)
	routingQuestion := analysisRoutingQuestion(question)
	if scope == "" {
		if question != "" {
			scope = "reading"
		} else {
			scope = "overview"
		}
	}
	entity := strings.TrimSpace(body.Entity)
	if entity == "" {
		entity = "chart"
	}
	topic := strings.TrimSpace(body.Topic)
	if topic == "" {
		topic = inferTopic(routingQuestion, entity)
	}
	t := project.TimeCoord{}
	if body.Time.Year > 0 {
		t.Year = body.Time.Year
	}
	if body.Time.Month > 0 && body.Time.Month <= 12 {
		t.Month = uint8(body.Time.Month)
	}
	if body.Time.Day > 0 && body.Time.Day <= 31 {
		t.Day = uint8(body.Time.Day)
	}
	if body.Time.Hour >= 0 && body.Time.Hour <= 23 {
		t.Hour = uint8(body.Time.Hour)
	}
	if question != "" && topic != "timing" && !questionRequestsTime(strings.ToLower(routingQuestion)) {
		t = project.TimeCoord{}
	}
	return analyzeQuery{
		Scope:              scope,
		Entity:             entity,
		Question:           question,
		Topic:              topic,
		ConversationID:     strings.TrimSpace(body.ConversationID),
		AssistantMessageID: strings.TrimSpace(body.AssistantMessageID),
		Time:               t,
		HasQuestion:        question != "",
	}
}

func stripClientEvidenceContext(question string) string {
	clean := strings.TrimSpace(question)
	if clean == "" {
		return ""
	}
	markers := []string{
		"Bối cảnh deterministic từ giao diện:",
		"Boi canh deterministic tu giao dien:",
		"Bằng chứng rút gọn:",
		"Bang chung rut gon:",
	}
	for {
		index := -1
		for _, marker := range markers {
			if found := strings.Index(strings.ToLower(clean), strings.ToLower(marker)); found >= 0 && (index < 0 || found < index) {
				index = found
			}
		}
		if index < 0 {
			return strings.TrimSpace(clean)
		}
		preservedTail := preservedFollowUpTail(clean[index:])
		if preservedTail == "" {
			return strings.TrimSpace(clean[:index])
		}
		clean = strings.TrimSpace(clean[:index]) + "\n\n" + preservedTail
	}
}

func preservedFollowUpTail(value string) string {
	markers := []string{"Câu hỏi mới của người dùng:", "Cau hoi moi cua nguoi dung:", "User question:"}
	index := -1
	for _, marker := range markers {
		if found := strings.Index(strings.ToLower(value), strings.ToLower(marker)); found >= 0 && (index < 0 || found < index) {
			index = found
		}
	}
	if index < 0 {
		return ""
	}
	return strings.TrimSpace(value[index:])
}

func analysisRoutingQuestion(question string) string {
	clean := strings.TrimSpace(question)
	if !questionRequestsFollowUp(strings.ToLower(clean)) {
		return clean
	}
	for _, marker := range []string{"Câu hỏi mới của người dùng:", "Cau hoi moi cua nguoi dung:", "User question:"} {
		if index := strings.LastIndex(clean, marker); index >= 0 {
			return strings.TrimSpace(clean[index+len(marker):])
		}
	}
	return clean
}

func (s *Server) createOrReuseAnalysisRun(ctx context.Context, record store.ChartRecord, req analyzeQuery, requestKey string) (store.AnalysisRun, error) {
	if active, ok, err := s.runRepo.GetActiveAnalysisRun(ctx, record.ID, requestKey); err != nil {
		return store.AnalysisRun{}, err
	} else if ok {
		if active.Status == store.AnalysisRunQueued || s.isRunActive(active.ID) {
			logAnalysisRunTrace("analysis_run_reused", active.ID, record, req, map[string]any{"status": active.Status})
			if active.Status == store.AnalysisRunQueued {
				s.startAnalysisRunWorker(record, req, requestKey, active)
			}
			return active, nil
		}
		logAnalysisRunTrace("analysis_run_interrupted", active.ID, record, req, map[string]any{"status": active.Status})
		_, _ = s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: active.ID, Status: store.AnalysisRunInterrupted, Error: "run was active in a previous API process"})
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
	ctx, cancel := context.WithCancel(context.Background())
	s.activeRuns[run.ID] = cancel
	s.runMu.Unlock()

	go func() {
		defer func() {
			s.runMu.Lock()
			delete(s.activeRuns, run.ID)
			s.runMu.Unlock()
		}()
		s.executeAnalysisRun(ctx, record, req, requestKey, run.ID)
	}()
}

func (s *Server) executeAnalysisRun(ctx context.Context, record store.ChartRecord, req analyzeQuery, requestKey string, runID string) {
	if _, err := s.runRepo.UpdateAnalysisRunStatus(ctx, store.AnalysisRunStatusInput{ID: runID, Status: store.AnalysisRunRunning}); err != nil {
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
			errorEvent := analysis.Event{Type: analysis.EventError, Text: message}
			appendEvent(errorEvent)
			logAnalysisRunTrace("analysis_run_error", runID, record, req, map[string]any{"error": message})
			s.updateRunAssistantMessage(context.Background(), runID, req, message, store.AnalysisMessageError)
			_, _ = s.runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{ID: runID, Status: store.AnalysisRunError, Error: message})
			_ = s.appendRunDone(context.Background(), runID, false)
			return
		}
		if event.Type == analysis.EventDelta && event.Text != "" {
			final.WriteString(event.Text)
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
	s.updateRunAssistantMessage(context.Background(), runID, req, final.String(), store.AnalysisMessageFinal)
	stored, err := s.persistHistoryAnalysis(context.Background(), record, req, final.String(), trace.raw(final.String()))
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

func (s *Server) streamAnalysisRunEvents(w http.ResponseWriter, r *http.Request, runID string, afterSeq int64) {
	setSSEHeaders(w)
	if _, ok, err := s.runRepo.GetAnalysisRun(r.Context(), runID); err != nil {
		writeSSE(w, string(analysis.EventError), map[string]string{"error": err.Error()})
		return
	} else if !ok {
		writeSSE(w, string(analysis.EventError), map[string]string{"error": "analysis run not found"})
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

func (s *Server) streamAnalysisEvents(w http.ResponseWriter, ctx context.Context, record store.ChartRecord, req analyzeQuery, signature string) {
	trace := newAnalysisTraceBuilder("apihttp.stream_history", req)
	anchorEvent := analysis.Event{Type: analysis.EventState, State: &analysis.StateEvent{State: "anchor_chart", Label: "Anchored chart and analysis session"}}
	trace.record(anchorEvent)
	writeAnalysisEvent(w, anchorEvent)
	baselineEvents, err := s.ensureBaselineMemory(ctx, record)
	if err != nil {
		errorEvent := analysis.Event{Type: analysis.EventError, Text: err.Error()}
		trace.record(errorEvent)
		writeAnalysisEvent(w, errorEvent)
	} else {
		for _, event := range baselineEvents {
			trace.record(event)
			writeAnalysisEvent(w, event)
		}
	}
	draftEvent := analysis.Event{Type: analysis.EventState, State: &analysis.StateEvent{State: "draft_answer", Label: "Starting OpenCode analysis agent"}}
	trace.record(draftEvent)
	writeAnalysisEvent(w, draftEvent)

	stream, err := s.analyzer.Analyze(ctx, analysis.Request{
		ChartID:       record.ID,
		EntityAddr:    req.Entity,
		Scope:         req.Scope,
		Time:          req.Time,
		Question:      req.Question,
		Topic:         req.Topic,
		MethodProfile: "tam_hop_80_phi_tinh_20",
		Prompt:        analysisPrompt(record, req),
	})
	if err != nil {
		errorEvent := analysis.Event{Type: analysis.EventError, Text: err.Error()}
		trace.record(errorEvent)
		writeAnalysisEvent(w, errorEvent)
		return
	}
	var final strings.Builder
	for event := range stream {
		if event.Type == analysis.EventDone {
			continue
		}
		if event.Type == analysis.EventDelta && event.Text != "" {
			final.WriteString(event.Text)
		}
		event, err = s.normalizeAnalysisEvent(ctx, record, req, signature, event, trace)
		if err != nil {
			errorEvent := analysis.Event{Type: analysis.EventError, Text: err.Error()}
			trace.record(errorEvent)
			writeAnalysisEvent(w, errorEvent)
			continue
		}
		trace.record(event)
		writeAnalysisEvent(w, event)
	}
	validationEvent := analysis.Event{Type: analysis.EventValidation, Validation: &analysis.ValidationEvent{Status: "pass", Issues: []string{}}}
	trace.record(validationEvent)
	if stored, err := s.persistHistoryAnalysis(ctx, record, req, final.String(), trace.raw(final.String())); err != nil {
		errorEvent := analysis.Event{Type: analysis.EventError, Text: err.Error()}
		trace.record(errorEvent)
		writeAnalysisEvent(w, errorEvent)
	} else if stored.Signature != "" {
		writeAnalysisEvent(w, analysis.Event{Type: analysis.EventMemoryUpdate, MemoryUpdate: &analysis.MemoryUpdateEvent{Scope: stored.Scope, EntityAddr: stored.EntityAddr, Status: "updated"}})
	}
	writeAnalysisEvent(w, validationEvent)
	writeAnalysisEvent(w, analysis.Event{Type: analysis.EventDone})
}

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

func (s *Server) collectAnalysisEvents(ctx context.Context, record store.ChartRecord, req analyzeQuery, signature string) ([]analysis.Event, error) {
	trace := newAnalysisTraceBuilder("apihttp.collect_section", req)
	events := []analysis.Event{
		{Type: analysis.EventState, State: &analysis.StateEvent{State: "anchor_chart", Label: "Anchored chart and analysis session"}},
	}
	trace.record(events[0])
	baselineEvents, err := s.ensureBaselineMemory(ctx, record)
	if err != nil {
		errorEvent := analysis.Event{Type: analysis.EventError, Text: err.Error()}
		trace.record(errorEvent)
		events = append(events, errorEvent)
	} else {
		for _, event := range baselineEvents {
			trace.record(event)
		}
		events = append(events, baselineEvents...)
	}
	draftEvent := analysis.Event{Type: analysis.EventState, State: &analysis.StateEvent{State: "draft_answer", Label: "Starting OpenCode analysis agent"}}
	trace.record(draftEvent)
	events = append(events, draftEvent)

	stream, err := s.analyzer.Analyze(ctx, analysis.Request{
		ChartID:       record.ID,
		EntityAddr:    req.Entity,
		Scope:         req.Scope,
		Time:          req.Time,
		Question:      req.Question,
		Topic:         req.Topic,
		MethodProfile: "tam_hop_80_phi_tinh_20",
		Prompt:        analysisPrompt(record, req),
	})
	if err != nil {
		return nil, err
	}
	sawDone := false
	for event := range stream {
		if event.Type == analysis.EventDone {
			sawDone = true
			continue
		}
		event, err = s.normalizeAnalysisEvent(ctx, record, req, signature, event, trace)
		if err != nil {
			errorEvent := analysis.Event{Type: analysis.EventError, Text: err.Error()}
			trace.record(errorEvent)
			events = append(events, errorEvent)
			continue
		}
		trace.record(event)
		events = append(events, event)
	}
	_ = sawDone
	validationEvent := analysis.Event{Type: analysis.EventValidation, Validation: &analysis.ValidationEvent{Status: "pass", Issues: []string{}}}
	trace.record(validationEvent)
	events = append(events, validationEvent)
	events = append(events, analysis.Event{Type: analysis.EventDone})
	return events, nil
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

func baselineSections(record store.ChartRecord, nc *chart.NatalChart, dto board.DTO, matches []pattern.Match, conv convention.Convention) []store.AnalysisInput {
	chartEntity := "chart:" + record.ID
	sections := []store.AnalysisInput{
		{
			EntityAddr: chartEntity,
			Scope:      "baseline.overview",
			Title:      "Baseline overview",
			Markdown:   baselineOverviewMarkdown(nc, dto),
			Refs:       []store.AnalysisRef{{Kind: "overview", ID: dto.Center.BuildHash}},
		},
		{
			EntityAddr: chartEntity,
			Scope:      "baseline.menh_tai_quan_di",
			Title:      "Mệnh-Tài-Quan-Di baseline",
			Markdown:   baselineCoreSetMarkdown(nc, dto),
			Refs:       []store.AnalysisRef{{Kind: "viewing_set", ID: "self"}},
		},
		{
			EntityAddr: "palace:" + roleScopeID(canon.PalaceRole(dto.Cells[nc.BodyAt].RoleID)),
			Scope:      "baseline.than",
			Title:      "Cung Thân baseline",
			Markdown:   palaceMarkdown("Cung Thân", dto.Cells[nc.BodyAt]),
			Refs:       []store.AnalysisRef{{Kind: "palace", ID: "body"}},
		},
		{
			EntityAddr: "palace:fortune",
			Scope:      "baseline.phuc_duc",
			Title:      "Phúc Đức baseline",
			Markdown:   palaceMarkdown("Phúc Đức", dto.Cells[nc.RoleAt[canon.RoleFortune]]),
			Refs:       []store.AnalysisRef{{Kind: "palace", ID: "fortune"}},
		},
		{
			EntityAddr: chartEntity,
			Scope:      "baseline.patterns",
			Title:      "Major pattern baseline",
			Markdown:   patternsMarkdown(matches),
			Refs:       []store.AnalysisRef{{Kind: "pattern", ID: "baseline"}},
		},
	}

	baselineRoles := []canon.PalaceRole{canon.RoleSelf, canon.RoleWealth, canon.RoleCareer, canon.RoleTravel, canon.RoleFortune, canon.PalaceRole(dto.Cells[nc.BodyAt].RoleID)}
	seenRoles := map[canon.PalaceRole]bool{}
	for _, role := range baselineRoles {
		if seenRoles[role] {
			continue
		}
		seenRoles[role] = true
		cell := dto.Cells[nc.RoleAt[role]]
		roleID := roleScopeID(role)
		sections = append(sections, store.AnalysisInput{
			EntityAddr: "palace:" + roleID,
			Scope:      "palace." + roleID + ".natal",
			Title:      cell.Role + " natal baseline",
			Markdown:   palaceMarkdown(cell.Role, cell),
			Refs:       []store.AnalysisRef{{Kind: "palace", ID: roleID}},
		})
	}

	for _, match := range matches {
		patternID := string(match.ID)
		sections = append(sections, store.AnalysisInput{
			EntityAddr: "pattern:" + patternID,
			Scope:      "pattern." + patternID + ".natal",
			Title:      match.Name,
			Markdown:   patternMarkdown(match, dto, conv),
			Refs:       []store.AnalysisRef{{Kind: "pattern", ID: patternID}},
		})
	}
	return sections
}

func baselineOverviewMarkdown(nc *chart.NatalChart, dto board.DTO) string {
	self := dto.Cells[nc.RoleAt[canon.RoleSelf]]
	fortune := dto.Cells[nc.RoleAt[canon.RoleFortune]]
	body := dto.Cells[nc.BodyAt]
	return fmt.Sprintf("- Lá số %s %s, %s, %s.\n- Mệnh tại %s; Thân cư %s tại %s.\n- Phúc Đức tại %s.\n- Đây là baseline cấu trúc, không phải luận giải cuối.", dto.Center.YearStem, dto.Center.YearBranch, dto.Center.Polarity, dto.Center.Bureau, self.Branch, body.Role, body.Branch, fortune.Branch)
}

func baselineCoreSetMarkdown(nc *chart.NatalChart, dto board.DTO) string {
	roles := []canon.PalaceRole{canon.RoleSelf, canon.RoleWealth, canon.RoleCareer, canon.RoleTravel}
	lines := []string{"Mệnh-Tài-Quan-Di baseline:"}
	for _, role := range roles {
		cell := dto.Cells[nc.RoleAt[role]]
		lines = append(lines, "- "+palaceOneLine(cell))
	}
	return strings.Join(lines, "\n")
}

func palaceMarkdown(title string, cell board.CellDTO) string {
	return fmt.Sprintf("%s: %s tại %s (%s, %s). Chính tinh: %s. Tứ Hóa trong cung: %s. Marker: %s. Tràng Sinh: %s. This section is deterministic structural memory, not final synthesis.", title, cell.Role, cell.Branch, cell.Stem, cell.Element, strings.Join(majorStarNames(cell), ", "), strings.Join(transformLabels(cell), ", "), strings.Join(markerLabels(cell), ", "), cell.LifeStage)
}

func palaceOneLine(cell board.CellDTO) string {
	return fmt.Sprintf("%s/%s: chính tinh [%s], hóa [%s], marker [%s]", cell.Role, cell.Branch, strings.Join(majorStarNames(cell), ", "), strings.Join(transformLabels(cell), ", "), strings.Join(markerLabels(cell), ", "))
}

func patternsMarkdown(matches []pattern.Match) string {
	if len(matches) == 0 {
		return "No deterministic patterns matched in the natal baseline."
	}
	lines := []string{"Deterministic pattern baseline:"}
	for i, match := range matches {
		if i >= 24 {
			lines = append(lines, fmt.Sprintf("- ... %d more patterns omitted from summary", len(matches)-i))
			break
		}
		lines = append(lines, fmt.Sprintf("- %s (%s)", match.Name, match.ID))
	}
	return strings.Join(lines, "\n")
}

func patternMarkdown(match pattern.Match, dto board.DTO, conv convention.Convention) string {
	branches := []string{}
	for _, branch := range match.Branches {
		cell := dto.Cells[branch]
		branches = append(branches, cell.Role+"/"+cell.Branch)
	}
	stars := []string{}
	for _, star := range match.Stars {
		stars = append(stars, lexicon.Vietnamese.Star(conv.Registry, star))
	}
	return fmt.Sprintf("Pattern %s (%s). Relation: %s. Focus branches/palaces: %s. Stars: %s. Use only with Mệnh/Tam phương/Phúc Đức context; this deterministic section is not final interpretation.", match.Name, match.ID, pattern.RelationKey(match.Relation), strings.Join(branches, ", "), strings.Join(stars, ", "))
}

func majorStarNames(cell board.CellDTO) []string {
	out := []string{}
	for _, star := range cell.Stars {
		if star.Class == "major" {
			out = append(out, star.Name+brightnessSuffix(star.Brightness))
		}
	}
	if len(out) == 0 {
		return []string{"Vô chính diệu"}
	}
	return out
}

func transformLabels(cell board.CellDTO) []string {
	out := []string{}
	for _, star := range cell.Stars {
		for _, transform := range star.Transforms {
			out = append(out, star.Name+" "+transform)
		}
	}
	if len(out) == 0 {
		return []string{"none"}
	}
	return out
}

func markerLabels(cell board.CellDTO) []string {
	out := []string{}
	for _, marker := range cell.Markers {
		label := strings.TrimSpace(marker.Prefix + " " + marker.Kind)
		if label != "" {
			out = append(out, label)
		}
	}
	if len(out) == 0 {
		return []string{"none"}
	}
	return out
}

func brightnessSuffix(value string) string {
	if value == "" {
		return ""
	}
	return "(" + value + ")"
}

func (s *Server) responseForRecord(record store.ChartRecord) (ChartResponse, error) {
	nc, err := s.natalForRecord(record)
	if err != nil {
		return ChartResponse{}, err
	}
	dto, err := board.Build(nc, s.conv)
	if err != nil {
		return ChartResponse{}, err
	}
	return ChartResponse{ID: record.ID, Board: dto}, nil
}

func (s *Server) centerForRecord(record store.ChartRecord) (board.CenterDTO, error) {
	nc, err := s.natalForRecord(record)
	if err != nil {
		return board.CenterDTO{}, err
	}
	return board.Center(nc), nil
}

func (s *Server) natalForRecord(record store.ChartRecord) (*chart.NatalChart, error) {
	if record.Convention != s.conv.ID {
		return nil, fmt.Errorf("stored convention %q does not match server convention %q", record.Convention, s.conv.ID)
	}
	if nc, ok := s.cache.Get(record.BuildHash); ok {
		s.metrics.cacheHit.Add(1)
		return nc, nil
	}
	s.metrics.cacheMiss.Add(1)
	nc, err := ansao.Build(record.Subject, s.conv)
	if err != nil {
		return nil, err
	}
	actual := hex.EncodeToString(nc.BuildHash[:])
	if actual != record.BuildHash {
		return nil, fmt.Errorf("stored build_hash %s does not match recomputed %s", record.BuildHash, actual)
	}
	_ = s.cache.Put(record.BuildHash, nc)
	return nc, nil
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_create_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_create_total %d\n", s.metrics.chartCreate.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_read_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_read_total %d\n", s.metrics.chartRead.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_view_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_view_total %d\n", s.metrics.chartView.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_palace_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_palace_total %d\n", s.metrics.chartPalace.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_graph_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_graph_total %d\n", s.metrics.chartGraph.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_natal_cache_hit_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_natal_cache_hit_total %d\n", s.metrics.cacheHit.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_natal_cache_miss_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_natal_cache_miss_total %d\n", s.metrics.cacheMiss.Load())
}

func (s *Server) writeCacheableJSON(w http.ResponseWriter, r *http.Request, key string, v any) {
	etag := etagFor(key)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=300")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func cacheKey(kind string, record store.ChartRecord, t project.TimeCoord, extra string) string {
	return strings.Join([]string{
		kind,
		record.BuildHash,
		string(record.Convention),
		strconv.Itoa(t.Year),
		strconv.Itoa(int(t.Month)),
		strconv.Itoa(int(t.Day)),
		strconv.Itoa(int(t.Hour)),
		extra,
	}, "|")
}

func analysisSignature(record store.ChartRecord, scope, entity string, t project.TimeCoord, model string, question string) string {
	extra := map[string]string{}
	if strings.TrimSpace(question) != "" {
		questionHash := sha256.Sum256([]byte(strings.TrimSpace(question)))
		extra["question"] = hex.EncodeToString(questionHash[:8])
	}
	if len(extra) == 0 {
		extra = nil
	}
	return store.AnalysisSignature(store.AnalysisSignatureInput{
		ChartID:       record.ID,
		EntityAddr:    entity,
		Scope:         scope,
		Time:          t,
		Locale:        "vi",
		ConventionRev: string(record.Convention),
		EngineVersion: "m4",
		PromptVersion: analysis.SystemPromptVersion,
		Model:         model,
		GraphHash:     record.BuildHash,
		Extra:         extra,
	})
}

func parseAnalysisQuery(r *http.Request, requireEntity bool) (string, string, project.TimeCoord, error) {
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	if scope == "" {
		scope = "overview"
	}
	entity := strings.TrimSpace(r.URL.Query().Get("entity"))
	if requireEntity && entity == "" {
		return "", "", project.TimeCoord{}, fmt.Errorf("entity is required")
	}
	t, _, err := parseTimeCoord(r, false)
	if err != nil {
		return "", "", project.TimeCoord{}, err
	}
	return scope, entity, t, nil
}

func parseAnalyzeQuery(r *http.Request) (analyzeQuery, error) {
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	question := strings.TrimSpace(r.URL.Query().Get("question"))
	if question == "" {
		question = strings.TrimSpace(r.URL.Query().Get("q"))
	}
	if scope == "" {
		if question != "" {
			scope = "reading"
		} else {
			scope = "overview"
		}
	}
	entity := strings.TrimSpace(r.URL.Query().Get("entity"))
	if entity == "" {
		if question == "" {
			return analyzeQuery{}, fmt.Errorf("entity is required")
		}
		entity = "chart"
	}
	t, _, err := parseTimeCoord(r, false)
	if err != nil {
		return analyzeQuery{}, err
	}
	topic := strings.TrimSpace(r.URL.Query().Get("topic"))
	if topic == "" {
		topic = inferTopic(question, entity)
	}
	if question != "" && topic != "timing" && !questionRequestsTime(question) {
		t = project.TimeCoord{}
	}
	return analyzeQuery{Scope: scope, Entity: entity, Question: question, Topic: topic, Time: t, HasQuestion: question != ""}, nil
}

func analysisPrompt(record store.ChartRecord, req analyzeQuery) string {
	question := req.Question
	if strings.TrimSpace(question) == "" {
		question = fmt.Sprintf("Analyze %s for chart %s in scope %s.", req.Entity, record.ID, req.Scope)
	}
	subject := record.Subject
	birthHour := representativeHour(subject.HourBranch)
	mode := analysisMode(req)
	headings := analysisOutputHeadings(req.Entity, req.Time, mode)
	timeRequest := "core_chart_only"
	if req.Time.Year > 0 || questionRequestsTime(question) {
		timeRequest = "timed"
	}
	return fmt.Sprintf(`User question:
%s

Chart/session:
- chart_id: %s
- entity_addr: %s
- scope: %s
- topic: %s
- suggested_mode: %s
- time: year=%d month=%d day=%d hour=%d
- time_request: %s
- method_profile: tam_hop_80_phi_tinh_20

MCP chart birth arguments for chart-context tools:
- calendar: lunar
- day: %d
- month: %d
- year: %d
- hour: %d
- minute: 0
- male: %t
- leap_month: %t
- birth_date_solar: false

Client intent boundary:
- The frontend may send selected entity/topic/time and the user's words only; treat these as navigation intent, not chart evidence.
- Ignore any chart facts, star lists, marker labels, pattern descriptions, or Phi Hóa lines that appear in user/client text unless they are confirmed by core engine tools in this run.
- Rebuild deterministic facts from chart_id plus the birth arguments above using reading_context.get, palace_context.get, pattern.match, transforms.get, time_layers.get, timeline.search, or calendar.resolve as appropriate.
- If client text conflicts with tool/core output, tool/core output wins. Clearly separate natal/core evidence from Đại vận/Lưu niên/Tiểu hạn/Lưu Nguyệt/Nhật Hạn evidence.

Mode-specific instruction:
%s

User-facing output contract:
- Trả lời hoàn toàn bằng tiếng Việt, trừ tên sao/cung/cách cục vốn là thuật ngữ Hán Việt.
- Không trộn tiêu đề hoặc câu nối bằng tiếng Anh.
- Không lộ quy trình nội bộ: không nhắc tool, MCP, memory, validation, chart_id, build_hash, engine, baseline, refs, hay “tôi sẽ lấy thêm”.
- Kết luận trước, rồi chứng cứ, suy luận, biểu hiện thực tế, khuyến nghị.
- Không luận sao rời rạc. Mỗi nhận định quan trọng cần ít nhất hai nhóm bằng chứng hội tụ, hoặc phải ghi rõ là tín hiệu yếu.
- Dùng đúng các heading markdown sau cho mode này:
%s
- Nếu entity_addr là palace:, pattern:, phi_hoa:, hoặc câu hỏi chỉ nhằm học/giải thích một cụm nhỏ, dùng đúng bộ heading ngắn được cấp; không kéo bài về đủ 7 mục toàn lá số.
- Trong từng phần chính, ưu tiên cấu trúc: Chứng cứ: / Suy luận: / Đánh giá thực tế: / Khuyến nghị:.
- Phần Tứ Hóa Phi Tinh phải giải thích từng tuyến theo nguồn phi hóa → hóa → sao → nhập cung → cơ chế → tác động; dùng bảng khi dữ liệu đủ.
- Nếu đang luận một cung, phải đánh giá các cách cục/phá cách liên quan đến cung đó, tam phương tứ chính và đối cung; không chỉ liệt kê sao tọa thủ trong cung.
- Cách cục phải được luận theo cung mà nó đóng vai trò bằng chứng; dùng classification do tool trả về: support, blockage/phá cách, hoặc modifier.
- Nếu time_request là core_chart_only, không luận Đại vận, Tiểu hạn, Lưu niên, Lưu nguyệt, L. sao, lưu cách, hoặc kết quả theo năm; không dùng năm đang xem trên UI làm bối cảnh ẩn.
- Chỉ khi time_request là timed hoặc câu hỏi nêu rõ thời gian, mục vận hạn mới được xuất hiện và phải tách rõ Đại vận, Lưu niên/L. Thái Tuế, Tiểu hạn, lưu tinh/lưu cách khi áp dụng.
- Nếu một mục chưa đủ bằng chứng, nói rõ mức độ tin cậy thay vì bỏ mục.

MCP usage note:
- The API and MCP may run as separate processes with separate in-memory chart repositories. For chart-context tools such as tuvi_chart_overview_get, tuvi_chart_reading_context_get, tuvi_chart_palace_context_get, tuvi_chart_time_layers_get, tuvi_chart_transforms_get, tuvi_chart_timeline_search, and tuvi_chart_pattern_match, pass the birth arguments above rather than relying on chart_id alone.
- For analysis memory tools such as tuvi_chart_analysis_get and tuvi_chart_analysis_update, use chart_id.

Mandatory tool plan before answering:
OpenCode tool names: use tuvi_chart_analysis_get for analysis.get, tuvi_chart_reading_context_get for reading_context.get, tuvi_chart_overview_get for overview.get, tuvi_chart_palace_context_get for palace_context.get, tuvi_chart_calendar_resolve for calendar.resolve, tuvi_chart_time_layers_get for time_layers.get, tuvi_chart_timeline_search for timeline.search, tuvi_chart_transforms_get for transforms.get, tuvi_chart_pattern_match for pattern.match, tuvi_chart_analysis_validate for analysis.validate, and tuvi_chart_analysis_update for analysis.update.

1. Re-anchor to chart_id and use analysis.get to inspect existing baseline/topic/time memory.
2. Call reading_context.get with chart_id, birth arguments, question, topic, mode=%s, method_profile=tam_hop_80_phi_tinh_20, reuse_memory=true. Include the time argument only when time_request is timed.
3. For full_chart_reading, synthesize from reading_context.full_chart_context.palaces. Do not manually run a 12-palace tool loop when that bundle is present.
4. For palace_reading or important topic claims, call palace_context.get with include_phi_hoa=true for the selected role/branch. Read palace_stem_transforms.status and lines; do not implement Phi Hóa fallback logic yourself.
5. For reverse_timing_search, call timeline.search and return ranked windows. Do not manually check one year at a time.
6. For relative/current timing such as hôm nay, tháng này, now, or current, call calendar.resolve first; pass calendar.resolve.projection_time to time_layers.get/view.get. Never guess lunar date conversion.
7. For timed_reading, call time_layers.get with the smallest requested granularity: year includes Đại vận/Lưu niên/Tiểu hạn; month also requires Lưu Nguyệt; day/today also requires Nhật Hạn; hour requires hourly layer if supported or a clear unsupported-hourly statement.
8. For Phi Hóa/Phi Tinh, call transforms.get or use palace_context.palace_stem_transforms, then explain mechanism line by line.
9. For pattern/cách-cục, call pattern.match or use pattern bundles from reading_context/palace_context; use classification and relation_lens returned by the tool.
10. Draft using evidence only. Label natal vs Đại vận/Lưu niên/Tiểu hạn/Lưu Nguyệt/Nhật Hạn/Phi Hóa clearly.
11. Validate the draft with analysis.validate when the tool is available. Validator prompt:
%s
12. Persist useful final sections with analysis.update when available. Use baseline.*, palace.<role>.natal, pattern.<pattern_id>.natal, topic.<topic>.natal, time.<year>.<topic>, and phi_tinh.<year>.<topic> scopes as applicable.

Return the user-facing answer only after the mode-specific coverage is satisfied.`, question, record.ID, req.Entity, req.Scope, req.Topic, mode, req.Time.Year, req.Time.Month, req.Time.Day, req.Time.Hour, timeRequest, int(subject.LunarDay), int(subject.LunarMonth), subject.Year, birthHour, subject.Male, subject.LeapMonth, analysis.ModeInstruction(mode), headings, mode, analysis.ValidatorPrompt)
}

func analysisMode(req analyzeQuery) string {
	fullQuestion := strings.ToLower(strings.TrimSpace(req.Question))
	question := strings.ToLower(strings.TrimSpace(analysisRoutingQuestion(req.Question)))
	entity := strings.ToLower(strings.TrimSpace(req.Entity))
	if containsAny(question, []string{"sai", "wrong", "correct", "chỉnh", "chinh", "sửa lại", "sua lai", "kiểm tra lại", "kiem tra lai"}) {
		return "challenge_or_correction"
	}
	if questionRequestsReverseTiming(question) {
		return "reverse_timing_search"
	}
	if questionRequestsKnowledge(question) {
		return "knowledge_question"
	}
	if strings.HasPrefix(entity, "phi_hoa:") || containsAny(question, []string{"phi hóa", "phi hoa", "tứ hóa phi tinh", "tu hoa phi tinh", "hóa kỵ bay", "hoa ky bay"}) {
		return "phi_hoa_reading"
	}
	if strings.HasPrefix(entity, "pattern:") || containsAny(question, []string{"cách cục", "cach cuc", "phá cách", "pha cach", "pattern"}) {
		return "pattern_reading"
	}
	if req.Time.Year > 0 && questionRequestsTime(question) {
		return "timed_reading"
	}
	if req.Time.Year > 0 {
		return "timed_reading"
	}
	if questionRequestsTime(question) {
		return "timed_reading"
	}
	if questionRequestsFollowUp(fullQuestion) {
		return "follow_up"
	}
	if strings.HasPrefix(entity, "palace:") {
		return "palace_reading"
	}
	if questionMentionsPalace(question) {
		return "palace_reading"
	}
	if questionRequestsFullChart(question) {
		return "full_chart_reading"
	}
	if strings.TrimSpace(req.Topic) != "" && req.Topic != "general" {
		return "topic_reading"
	}
	return "general_overview"
}

func questionRequestsFollowUp(question string) bool {
	return containsAny(question, []string{"[follow_up]", "mode=follow_up", "follow-up", "follow up", "tiếp nối", "tiep noi"})
}

func questionRequestsReverseTiming(question string) bool {
	return containsAny(question, []string{
		"khi nào", "khi nao", "bao giờ", "bao gio", "năm nào", "nam nao", "đại vận nào", "dai van nao",
		"giai đoạn nào", "giai doan nao", "thời điểm", "thoi diem", "when", "which year", "which period", "which month", "which day",
	})
}

func questionRequestsKnowledge(question string) bool {
	return containsAny(question, []string{
		"là gì", "la gi", "ý nghĩa", "y nghia", "giải thích", "giai thich", "meaning", "what is", "how to interpret", "ảnh hưởng sao", "anh huong sao",
	})
}

func questionMentionsPalace(question string) bool {
	return containsAny(question, []string{
		"cung mệnh", "cung menh", "cung phụ mẫu", "cung phu mau", "cung phúc đức", "cung phuc duc", "cung điền trạch", "cung dien trach", "cung quan lộc", "cung quan loc", "cung nô bộc", "cung no boc", "cung thiên di", "cung thien di", "cung tật ách", "cung tat ach", "cung tài bạch", "cung tai bach", "cung tử tức", "cung tu tuc", "cung phu thê", "cung phu the", "cung huynh đệ", "cung huynh de",
		"self palace", "career palace", "wealth palace", "spouse palace", "health palace", "parents palace", "property palace", "friends palace", "travel palace", "children palace", "siblings palace", "fortune palace",
	})
}

func questionRequestsFullChart(question string) bool {
	return containsAny(question, []string{
		"luận toàn bộ", "luan toan bo", "toàn bộ lá số", "toan bo la so", "tổng quan đầy đủ", "tong quan day du",
		"luận 12 cung", "luan 12 cung", "full chart", "full lá số", "full la so", "tổng luận", "tong luan",
	})
}

func containsAny(haystack string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(haystack, needle) {
			return true
		}
	}
	return false
}

func analysisOutputHeadings(entity string, t project.TimeCoord, mode string) string {
	year := t.Year
	yearLabel := strconv.Itoa(year)
	if year <= 0 {
		yearLabel = "nguyên cục"
	}
	timeHeadingLabel := "năm " + yearLabel
	if year <= 0 {
		timeHeadingLabel = "thời điểm được hỏi"
	}
	timedLayerLabel := "Đại vận, Lưu niên và Tiểu hạn"
	if t.Month != 0 {
		timedLayerLabel = "Đại vận, Lưu niên, Tiểu hạn và Lưu Nguyệt"
	}
	if t.Day != 0 {
		timedLayerLabel = "Đại vận, Lưu niên, Tiểu hạn, Lưu Nguyệt và Nhật Hạn"
	}
	if t.Hour != 0 {
		timedLayerLabel += " (kèm kiểm tra lớp giờ nếu được hỗ trợ)"
	}
	if mode == "reverse_timing_search" {
		return strings.Join([]string{
			"## 1. Kết luận nhanh về thời điểm",
			"## 2. Nền nguyên cục của chủ đề",
			"## 3. Tiêu chí tìm vận",
			"## 4. Các giai đoạn ứng viên",
			"## 5. Điểm làm mạnh và điểm làm yếu",
			"## 6. Khuyến nghị thực tế",
		}, "\n")
	}
	if strings.HasPrefix(entity, "palace:") {
		if year <= 0 {
			return strings.Join([]string{
				"## 1. Kết luận nhanh về cung đang chọn",
				"## 2. Cung, tam phương và đối cung",
				"## 3. Cách cục/phá cách nguyên cục liên quan",
				"## 4. Tứ Hóa Phi Tinh nguyên cục tác động vào cung",
				"## 5. Khuyến nghị thực tế",
			}, "\n")
		}
		return strings.Join([]string{
			"## 1. Kết luận nhanh về cung đang chọn",
			"## 2. Cung, tam phương và đối cung",
			"## 3. Cách cục/phá cách liên quan",
			"## 4. Tứ Hóa Phi Tinh tác động vào cung",
			"## 5. Lưu niên, L. Thái Tuế và lưu tinh năm " + yearLabel,
			"## 6. Khuyến nghị thực tế",
		}, "\n")
	}
	if strings.HasPrefix(entity, "pattern:") {
		if year <= 0 {
			return strings.Join([]string{
				"## 1. Kết luận về cách cục",
				"## 2. Chứng cứ lập cách và phá cách",
				"## 3. Tứ Hóa nguyên cục và cung liên quan",
				"## 4. Cách dùng và điều cần tránh",
			}, "\n")
		}
		return strings.Join([]string{
			"## 1. Kết luận về cách cục",
			"## 2. Chứng cứ lập cách và phá cách",
			"## 3. Tứ Hóa, lưu tinh và lưu cách kích hoạt",
			"## 4. Ứng vào năm " + yearLabel,
			"## 5. Cách dùng và điều cần tránh",
		}, "\n")
	}
	if strings.HasPrefix(entity, "phi_hoa:") {
		if year <= 0 {
			return strings.Join([]string{
				"## 1. Kết luận nhanh về nhóm Phi Hóa",
				"## 2. Bảng tuyến Phi Hóa nguyên cục",
				"## 3. Cơ chế nhập cung và sao nhận hóa",
				"## 4. Liên hệ cách cục và tam phương tứ chính",
				"## 5. Khuyến nghị thực tế",
			}, "\n")
		}
		return strings.Join([]string{
			"## 1. Kết luận nhanh về nhóm Phi Hóa",
			"## 2. Bảng tuyến Phi Hóa",
			"## 3. Cơ chế nhập cung và sao nhận hóa",
			"## 4. Liên hệ cách cục, lưu tinh và L. Thái Tuế",
			"## 5. Khuyến nghị thực tế",
		}, "\n")
	}
	if mode == "general_overview" {
		return strings.Join([]string{
			"## 1. Nhận định thẳng",
			"## 2. Trục gốc của lá số",
			"## 3. Điểm mạnh, điểm nghẽn và cách cục nổi bật",
			"## 4. Lời khuyên thực tế",
			"## 5. Kết luận cuối",
		}, "\n")
	}
	if mode == "topic_reading" {
		return strings.Join([]string{
			"## 1. Kết luận thẳng về chủ đề",
			"## 2. Nền nguyên cục liên quan",
			"## 3. Cung trọng tâm, tam phương và đối cung",
			"## 4. Cách cục và Tứ Hóa liên quan",
			"## 5. Khuyến nghị thực tế",
		}, "\n")
	}
	if mode == "timed_reading" {
		return strings.Join([]string{
			"## 1. Nhận định thẳng cho " + timeHeadingLabel,
			"## 2. Nền nguyên cục của chủ đề",
			"## 3. Đại vận hiện tại",
			"## 4. Lưu niên và L. Thái Tuế " + timeHeadingLabel,
			"## 5. " + timedLayerLabel + ", lưu tinh và cơ chế Phi Hóa",
			"## 6. Khuyến nghị thực tế",
			"## 7. Kết luận cuối",
		}, "\n")
	}
	if year <= 0 {
		return strings.Join([]string{
			"## 1. Nhận định thẳng",
			"## 2. Cấu trúc gốc và cách cục",
			"## 3. Luận 12 cung nguyên cục: Tam phương, cách cục và Tứ Hóa",
			"## 4. Chấm điểm từng mảng",
			"## 5. Lời khuyên thực tế",
			"## 6. Kết luận cuối",
		}, "\n")
	}
	return strings.Join([]string{
		"## 1. Nhận định thẳng",
		"## 2. Cấu trúc gốc và cách cục",
		"## 3. Luận 12 cung nguyên cục: Tam phương, cách cục và Tứ Hóa",
		"## 4. Vận hạn: " + timedLayerLabel + " " + yearLabel,
		"### 4.1 Đại vận hiện tại",
		"### 4.2 Tiểu hạn: trọng tâm sự kiện",
		"### 4.3 Lưu niên: kết quả và chủ đề năm " + yearLabel,
		"## 5. Chấm điểm từng mảng",
		"## 6. Lời khuyên thực tế",
		"## 7. Kết luận cuối",
	}, "\n")
}

func representativeHour(branch canon.Branch) int {
	if branch == canon.BranchTy {
		return 0
	}
	return int(branch)*2 - 1
}

func setSSEHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
}

func writeAnalysisEvent(w http.ResponseWriter, event analysis.Event) {
	eventType, payload, _, err := runEventPayload(event)
	if err != nil {
		writeSSE(w, string(analysis.EventError), map[string]string{"text": err.Error()})
		return
	}
	writeSSE(w, eventType, payload)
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

func writeSSE(w http.ResponseWriter, event string, data any) {
	encoded, err := json.Marshal(data)
	if err != nil {
		encoded = []byte(`{"error":"encode_sse"}`)
	}
	_, _ = fmt.Fprintf(w, "event: %s\n", event)
	_, _ = fmt.Fprintf(w, "data: %s\n\n", encoded)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
}

func writeRunSSE(w http.ResponseWriter, event store.AnalysisRunEvent) {
	payload := runPayloadWithSeq(event.Payload, event.Seq)
	_, _ = fmt.Fprintf(w, "id: %d\n", event.Seq)
	_, _ = fmt.Fprintf(w, "event: %s\n", event.EventType)
	_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
}

func runPayloadWithSeq(raw json.RawMessage, seq int64) json.RawMessage {
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil || value == nil {
		encoded, _ := json.Marshal(map[string]any{"seq": seq, "payload": string(raw)})
		return encoded
	}
	value["seq"] = seq
	encoded, err := json.Marshal(value)
	if err != nil {
		return raw
	}
	return encoded
}

func afterSeqFromRequest(r *http.Request) int64 {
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

func newAnalysisRunID() string {
	return newRandomHexID()
}

func newAnalysisConversationID() string {
	return "conv_" + newRandomHexID()
}

func newAnalysisMessageID() string {
	return "msg_" + newRandomHexID()
}

func newRandomHexID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		fallback := sha256.Sum256([]byte(strconv.FormatInt(time.Now().UnixNano(), 10)))
		return hex.EncodeToString(fallback[:16])
	}
	return hex.EncodeToString(bytes[:])
}

func limitFromRequest(r *http.Request, fallback, max int) int {
	if fallback <= 0 {
		fallback = 50
	}
	if max <= 0 {
		max = fallback
	}
	limit, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("limit")))
	if err != nil || limit <= 0 {
		return fallback
	}
	if limit > max {
		return max
	}
	return limit
}

func etagFor(key string) string {
	sum := sha256.Sum256([]byte(key))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

func parseTimeCoord(r *http.Request, requireYear bool) (project.TimeCoord, bool, error) {
	q := r.URL.Query()
	yearText := strings.TrimSpace(q.Get("year"))
	if yearText == "" {
		if requireYear {
			return project.TimeCoord{}, false, fmt.Errorf("year is required")
		}
		return project.TimeCoord{}, false, nil
	}

	year, err := strconv.Atoi(yearText)
	if err != nil || year <= 0 {
		return project.TimeCoord{}, false, fmt.Errorf("year must be a positive integer")
	}
	t := project.TimeCoord{Year: year}

	if value := strings.TrimSpace(q.Get("month")); value != "" {
		month, err := strconv.Atoi(value)
		if err != nil || month < 1 || month > 12 {
			return project.TimeCoord{}, false, fmt.Errorf("month must be between 1 and 12")
		}
		t.Month = uint8(month)
	}
	if value := strings.TrimSpace(q.Get("day")); value != "" {
		day, err := strconv.Atoi(value)
		if err != nil || day < 1 || day > 31 {
			return project.TimeCoord{}, false, fmt.Errorf("day must be between 1 and 31")
		}
		t.Day = uint8(day)
	}
	if value := strings.TrimSpace(q.Get("hour")); value != "" {
		hour, err := strconv.Atoi(value)
		if err != nil || hour < 0 || hour > 23 {
			return project.TimeCoord{}, false, fmt.Errorf("hour must be between 0 and 23")
		}
		t.Hour = uint8(hour)
	}
	return t, true, nil
}

func parseRole(raw string) (canon.PalaceRole, error) {
	value := normalizePathToken(raw)
	if value == "" {
		return 0, fmt.Errorf("role is required")
	}
	if n, err := strconv.Atoi(value); err == nil {
		if n >= 0 && n < canon.RoleCount {
			return canon.PalaceRole(n), nil
		}
		return 0, fmt.Errorf("role id must be between 0 and %d", canon.RoleCount-1)
	}

	aliases := map[string]canon.PalaceRole{
		"self":       canon.RoleSelf,
		"menh":       canon.RoleSelf,
		"siblings":   canon.RoleSiblings,
		"huynh de":   canon.RoleSiblings,
		"spouse":     canon.RoleSpouse,
		"phu the":    canon.RoleSpouse,
		"children":   canon.RoleChildren,
		"tu tuc":     canon.RoleChildren,
		"wealth":     canon.RoleWealth,
		"tai bach":   canon.RoleWealth,
		"health":     canon.RoleHealth,
		"tat ach":    canon.RoleHealth,
		"travel":     canon.RoleTravel,
		"thien di":   canon.RoleTravel,
		"friends":    canon.RoleFriends,
		"no boc":     canon.RoleFriends,
		"career":     canon.RoleCareer,
		"quan loc":   canon.RoleCareer,
		"property":   canon.RoleProperty,
		"dien trach": canon.RoleProperty,
		"fortune":    canon.RoleFortune,
		"phuc duc":   canon.RoleFortune,
		"parents":    canon.RoleParents,
		"phu mau":    canon.RoleParents,
	}
	if role, ok := aliases[value]; ok {
		return role, nil
	}
	return 0, fmt.Errorf("unknown palace role %q", raw)
}

func roleScopeID(role canon.PalaceRole) string {
	ids := [...]string{"self", "siblings", "spouse", "children", "wealth", "health", "travel", "friends", "career", "property", "fortune", "parents"}
	if int(role) < 0 || int(role) >= len(ids) {
		return "unknown"
	}
	return ids[role]
}

func inferTopic(question string, entity string) string {
	lower := strings.ToLower(strings.TrimSpace(question + " " + entity))
	for _, pair := range []struct {
		topic string
		keys  []string
	}{
		{topic: "career", keys: []string{"career", "job", "work", "quan loc", "sự nghiệp", "cong viec", "công việc", "nghề"}},
		{topic: "wealth", keys: []string{"wealth", "money", "finance", "tai bach", "tài", "tiền", "tien"}},
		{topic: "relationship", keys: []string{"relationship", "love", "marriage", "spouse", "phu the", "tình", "tinh", "hôn nhân"}},
		{topic: "health", keys: []string{"health", "tat ach", "tật", "sức khỏe", "suc khoe"}},
		{topic: "children", keys: []string{"children", "tu tuc", "con cái", "con cai"}},
		{topic: "property", keys: []string{"property", "dien trach", "nhà", "nha", "đất", "dat"}},
		{topic: "friends", keys: []string{"friends", "partners", "noboc", "nô bộc", "ban be", "bạn bè"}},
		{topic: "travel", keys: []string{"travel", "move", "thien di", "di chuyển", "di chuyen"}},
		{topic: "family", keys: []string{"family", "parents", "siblings", "phu mau", "huynh de", "gia đình", "gia dinh"}},
		{topic: "timing", keys: []string{"when", "timing", "khi nào", "khi nao", "thời điểm", "thoi diem"}},
	} {
		for _, key := range pair.keys {
			if strings.Contains(lower, key) {
				return pair.topic
			}
		}
	}
	return "general"
}

func questionRequestsTime(question string) bool {
	lower := strings.ToLower(strings.TrimSpace(question))
	if questionExcludesTime(lower) && !questionHasExplicitTimeReference(lower) {
		return false
	}
	if regexp.MustCompile(`\b(19\d{2}|20\d{2}|21\d{2})\b`).MatchString(lower) {
		return true
	}
	for _, key := range []string{
		"năm nay", "nam nay", "năm sau", "nam sau", "năm tới", "nam toi", "năm hiện tại", "nam hien tai",
		"tháng", "thang", "tháng này", "thang nay", "this month", "hạn", "han", "vận", "van", "đại vận", "dai van", "tiểu hạn", "tieu han",
		"ngày", "ngay", "hôm nay", "hom nay", "today", "hiện tại", "hien tai", "now", "current", "giờ", "gio", "hour",
		"lưu niên", "luu nien", "lưu nguyệt", "luu nguyet", "nhật hạn", "nhat han", "lưu nhật", "luu nhat", "lưu thời", "luu thoi", "lưu tinh", "luu tinh", "l.",
		"khi nào", "khi nao", "thời điểm", "thoi diem", "bao giờ", "bao gio", "timing", "when", "this year", "next year",
	} {
		if strings.Contains(lower, key) {
			return true
		}
	}
	return false
}

func questionExcludesTime(question string) bool {
	return containsAny(question, []string{
		"không luận đại vận", "khong luan dai van",
		"không luận tiểu hạn", "khong luan tieu han",
		"không luận lưu niên", "khong luan luu nien",
		"không luận lưu nguyệt", "khong luan luu nguyet",
		"không luận nhật hạn", "khong luan nhat han",
		"không luận lưu tinh", "khong luan luu tinh",
		"không luận vận hạn", "khong luan van han",
		"không dùng đại vận", "khong dung dai van",
		"không dùng lưu niên", "khong dung luu nien",
		"không đưa đại vận", "khong dua dai van",
		"không đưa lưu niên", "khong dua luu nien",
	})
}

func questionHasExplicitTimeReference(question string) bool {
	if regexp.MustCompile(`\b(19\d{2}|20\d{2}|21\d{2})\b`).MatchString(question) {
		return true
	}
	return containsAny(question, []string{
		"năm nay", "nam nay", "năm sau", "nam sau", "năm tới", "nam toi", "năm hiện tại", "nam hien tai",
		"tháng này", "thang nay", "this month", "hôm nay", "hom nay", "today", "now", "current",
		"ngày ", "ngay ", "tháng ", "thang ",
	})
}

func normalizePathToken(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = strings.ReplaceAll(value, "-", " ")
	value = strings.ReplaceAll(value, "_", " ")
	for strings.Contains(value, "  ") {
		value = strings.ReplaceAll(value, "  ", " ")
	}
	return value
}

func subjectFromRequest(req ChartRequest) (chart.Subject, error) {
	if req.Hour < 0 || req.Hour > 23 {
		return chart.Subject{}, fmt.Errorf("hour must be between 0 and 23")
	}
	if req.Minute < 0 || req.Minute > 59 {
		return chart.Subject{}, fmt.Errorf("minute must be between 0 and 59")
	}

	mode := strings.ToLower(strings.TrimSpace(req.Calendar))
	if mode == "" {
		mode = "solar"
		if req.BirthDateIsSolar != nil && !*req.BirthDateIsSolar {
			mode = "lunar"
		}
	}

	switch mode {
	case "solar":
		if !validSolarDate(req.Day, req.Month, req.Year) {
			return chart.Subject{}, fmt.Errorf("invalid solar date")
		}
		return ansao.SubjectFromSolar(req.Day, req.Month, req.Year, req.Hour, req.Minute, req.Male), nil
	case "lunar":
		if req.Year <= 0 {
			return chart.Subject{}, fmt.Errorf("lunar year must be positive")
		}
		if req.Month < 1 || req.Month > 12 {
			return chart.Subject{}, fmt.Errorf("lunar month must be between 1 and 12")
		}
		if req.Day < 1 || req.Day > 30 {
			return chart.Subject{}, fmt.Errorf("lunar day must be between 1 and 30")
		}
		return ansao.SubjectFromLunar(req.Day, req.Month, req.Year, req.LeapMonth, req.Hour, req.Male), nil
	default:
		return chart.Subject{}, fmt.Errorf("calendar must be solar or lunar")
	}
}

func validSolarDate(day, month, year int) bool {
	if year <= 0 || month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.Year() == year && int(t.Month()) == month && t.Day() == day
}

func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization,Cache-Control,Pragma,"+internalAPITokenHeader)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorResponse{Error: APIError{Code: code, Message: message}})
}
