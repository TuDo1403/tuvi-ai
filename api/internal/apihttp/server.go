// Package apihttp exposes the chart engine through a small JSON HTTP API.
package apihttp

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

const defaultNatalCacheCapacity = 128

// Server is the read API for chart creation and board retrieval.
type Server struct {
	conv    convention.Convention
	repo    store.ChartRepository
	cache   *store.NatalCache
	metrics serverMetrics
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
	if repo == nil {
		repo = store.NewMemoryChartRepository()
	}
	if cache == nil {
		cache = store.NewNatalCache(defaultNatalCacheCapacity)
	}
	return &Server{conv: conv, repo: repo, cache: cache}
}

// Handler returns the full HTTP handler with CORS preflight support.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/metrics", s.handleMetrics)
	mux.HandleFunc("/v1/charts", s.handleCharts)
	mux.HandleFunc("/v1/charts/", s.handleChartByID)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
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
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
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
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorResponse{Error: APIError{Code: code, Message: message}})
}
