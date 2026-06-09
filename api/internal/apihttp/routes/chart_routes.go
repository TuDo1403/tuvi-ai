package routes

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
	"tuvi/internal/telemetry"
)

func (s *Server) createChart(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromRequest(r)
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

	nc, err := timedNatalBuild("api.chart_create.natal_build", func() (*chart.NatalChart, error) {
		return ansao.Build(subject, s.conv)
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	dto, err := timedBoardBuild("api.chart_create.board_build", func() (board.DTO, error) {
		return board.Build(nc, s.conv)
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_build_failed", err.Error())
		return
	}

	record, created, err := s.repo.UpsertChart(r.Context(), store.ChartInput{
		UserID:     userID,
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
	userID := userIDFromRequest(r)
	cursor, err := chartListCursorFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_cursor", err.Error())
		return
	}
	page, err := s.repo.ListCharts(r.Context(), store.ChartListQuery{
		UserID:             userID,
		Limit:              limitFromRequest(r, 100, 500),
		AfterCreatedAt:     cursor.CreatedAt,
		AfterRepositoryKey: cursor.RepositoryKey,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chart_store_failed", err.Error())
		return
	}

	charts := make([]ChartSummary, 0, len(page.Records))
	for _, record := range page.Records {
		center, err := s.centerForRecord(record)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "chart_build_failed", err.Error())
			return
		}
		charts = append(charts, ChartSummary{ID: record.ID, Center: center})
	}
	resp := ListChartsResponse{Charts: charts}
	if page.NextCursor != nil {
		resp.NextCursor = encodeChartListCursor(*page.NextCursor)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleChartByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/charts/")
	parts := strings.Split(rest, "/")
	id := parts[0]
	if id == "" {
		writeError(w, http.StatusNotFound, "not_found", "chart not found")
		return
	}

	record, ok, err := s.repo.GetChart(r.Context(), id, userIDFromRequest(r))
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
	dto, err := timedBoardBuild("api.chart_view.board_build", func() (board.DTO, error) {
		return board.BuildView(nc, t, s.conv)
	})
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
		dto, err = timedBoardBuild("api.chart_palace.projected_board_build", func() (board.DTO, error) {
			return board.BuildView(nc, t, s.conv)
		})
	} else {
		dto, err = timedBoardBuild("api.chart_palace.board_build", func() (board.DTO, error) {
			return board.Build(nc, s.conv)
		})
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
	view, err := timedChartView("api.chart_graph.project", func() (project.ChartView, error) {
		return project.Project(nc, t, s.conv)
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	resp := GraphResponse{ID: record.ID, Graph: timedGraphBuild("api.chart_graph.graph_build", func() board.GraphDTO {
		return board.BuildGraph(view, s.conv)
	})}
	s.metrics.chartGraph.Add(1)
	s.writeCacheableJSON(w, r, cacheKey("graph", record, t, ""), resp)
}

func (s *Server) responseForRecord(record store.ChartRecord) (ChartResponse, error) {
	nc, err := s.natalForRecord(record)
	if err != nil {
		return ChartResponse{}, err
	}
	dto, err := timedBoardBuild("api.response_for_record.board_build", func() (board.DTO, error) {
		return board.Build(nc, s.conv)
	})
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
	nc, err := timedNatalBuild("api.natal_for_record.natal_build", func() (*chart.NatalChart, error) {
		return ansao.Build(record.Subject, s.conv)
	})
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

func timedNatalBuild(operation string, run func() (*chart.NatalChart, error)) (nc *chart.NatalChart, err error) {
	started := time.Now()
	defer func() { telemetry.ObserveAlgorithm(operation, telemetry.Status(err), telemetry.Since(started)) }()
	return run()
}

func timedBoardBuild(operation string, run func() (board.DTO, error)) (dto board.DTO, err error) {
	started := time.Now()
	defer func() { telemetry.ObserveAlgorithm(operation, telemetry.Status(err), telemetry.Since(started)) }()
	return run()
}

func timedChartView(operation string, run func() (project.ChartView, error)) (view project.ChartView, err error) {
	started := time.Now()
	defer func() { telemetry.ObserveAlgorithm(operation, telemetry.Status(err), telemetry.Since(started)) }()
	return run()
}

func timedGraphBuild(operation string, run func() board.GraphDTO) board.GraphDTO {
	started := time.Now()
	defer func() { telemetry.ObserveAlgorithm(operation, "ok", telemetry.Since(started)) }()
	return run()
}
