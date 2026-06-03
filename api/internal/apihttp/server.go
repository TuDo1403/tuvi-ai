// Package apihttp exposes the chart engine through a small JSON HTTP API.
package apihttp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
)

// Server is the in-memory read API for chart creation and board retrieval.
type Server struct {
	conv   convention.Convention
	mu     sync.RWMutex
	charts map[string]ChartResponse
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
	return &Server{conv: conv, charts: map[string]ChartResponse{}}
}

// Handler returns the full HTTP handler with CORS preflight support.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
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
		s.listCharts(w)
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

	resp := ChartResponse{ID: dto.Center.BuildHash, Board: dto}
	status := http.StatusCreated
	s.mu.Lock()
	if _, exists := s.charts[resp.ID]; exists {
		status = http.StatusOK
	}
	s.charts[resp.ID] = resp
	s.mu.Unlock()

	writeJSON(w, status, resp)
}

func (s *Server) listCharts(w http.ResponseWriter) {
	s.mu.RLock()
	ids := make([]string, 0, len(s.charts))
	for id := range s.charts {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	charts := make([]ChartSummary, 0, len(ids))
	for _, id := range ids {
		resp := s.charts[id]
		charts = append(charts, ChartSummary{ID: id, Center: resp.Board.Center})
	}
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, ListChartsResponse{Charts: charts})
}

func (s *Server) handleChartByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/v1/charts/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "not_found", "chart not found")
		return
	}

	s.mu.RLock()
	resp, ok := s.charts[id]
	s.mu.RUnlock()
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "chart not found")
		return
	}
	writeJSON(w, http.StatusOK, resp)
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
