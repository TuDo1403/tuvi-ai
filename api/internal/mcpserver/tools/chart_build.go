package tools

import (
	"context"
	"fmt"
	"strings"
	"time"
	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/project"
	"tuvi/internal/telemetry"
)

func (s *Server) buildBoard(args map[string]any) (*chart.NatalChart, board.DTO, error) {
	nc, dto, _, err := s.buildBoardWithArgs(args)
	return nc, dto, err
}

func (s *Server) buildBoardWithArgs(args map[string]any) (*chart.NatalChart, board.DTO, chartArgs, error) {
	started := time.Now()
	status := "ok"
	defer func() { telemetry.ObserveAlgorithm("mcp.chart_build", status, telemetry.Since(started)) }()
	parsed, err := decodeChartArgs(args)
	if err != nil {
		status = "error"
		return nil, board.DTO{}, chartArgs{}, err
	}
	if strings.TrimSpace(parsed.ChartID) != "" {
		nc, err := s.natalForChartID(context.Background(), parsed.ChartID)
		if err != nil && !hasBirthArgs(parsed) {
			status = "error"
			return nil, board.DTO{}, chartArgs{}, err
		} else if err == nil {
			dto, err := board.Build(nc, s.conv)
			if err != nil {
				status = "error"
				return nil, board.DTO{}, chartArgs{}, err
			}
			return nc, dto, parsed, nil
		}
	}
	subject, err := subjectFromArgs(parsed)
	if err != nil {
		status = "error"
		return nil, board.DTO{}, chartArgs{}, err
	}
	nc, err := ansao.Build(subject, s.conv)
	if err != nil {
		status = "error"
		return nil, board.DTO{}, chartArgs{}, err
	}
	dto, err := board.Build(nc, s.conv)
	if err != nil {
		status = "error"
		return nil, board.DTO{}, chartArgs{}, err
	}
	if s.cache != nil {
		_ = s.cache.Put(dto.Center.BuildHash, nc)
	}
	return nc, dto, parsed, nil
}

func hasBirthArgs(args chartArgs) bool {
	return strings.TrimSpace(args.Calendar) != "" && args.Day > 0 && args.Month > 0 && args.Year > 0 && args.Hour >= 0
}

func (s *Server) natalForChartID(ctx context.Context, chartID string) (*chart.NatalChart, error) {
	id := strings.TrimSpace(chartID)
	if id == "" {
		return nil, fmt.Errorf("chart_id is required")
	}
	if s.cache != nil {
		if nc, ok := s.cache.Get(id); ok {
			return nc, nil
		}
	}
	if s.chartRepo == nil {
		return nil, fmt.Errorf("chart repository is not configured and chart %q is not in cache", id)
	}
	record, ok, err := s.chartRepo.GetChart(ctx, id, "")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("chart %q not found", id)
	}
	if record.Convention != s.conv.ID {
		return nil, fmt.Errorf("stored convention %q does not match server convention %q", record.Convention, s.conv.ID)
	}
	if s.cache != nil {
		if nc, ok := s.cache.Get(record.BuildHash); ok {
			return nc, nil
		}
	}
	nc, err := ansao.Build(record.Subject, s.conv)
	if err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.Put(record.BuildHash, nc)
	}
	return nc, nil
}

func (s *Server) buildProjectedBoard(args map[string]any) (string, *chart.NatalChart, board.DTO, error) {
	started := time.Now()
	status := "ok"
	defer func() { telemetry.ObserveAlgorithm("mcp.projected_board", status, telemetry.Since(started)) }()
	nc, _, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		status = "error"
		return "", nil, board.DTO{}, err
	}
	t, err := timeCoordFromArgs(parsed, true)
	if err != nil {
		status = "error"
		return "", nil, board.DTO{}, err
	}
	dto, err := board.BuildView(nc, t, s.conv)
	if err != nil {
		status = "error"
		return "", nil, board.DTO{}, err
	}
	id := parsed.ChartID
	if strings.TrimSpace(id) == "" {
		id = dto.Center.BuildHash
	}
	return id, nc, dto, nil
}

func (s *Server) buildGraph(args map[string]any) (string, board.GraphDTO, error) {
	started := time.Now()
	status := "ok"
	defer func() { telemetry.ObserveAlgorithm("mcp.graph_build", status, telemetry.Since(started)) }()
	nc, _, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		status = "error"
		return "", board.GraphDTO{}, err
	}
	t, err := timeCoordFromArgs(parsed, false)
	if err != nil {
		status = "error"
		return "", board.GraphDTO{}, err
	}
	var view project.ChartView
	if t.Year > 0 {
		view, err = project.Project(nc, t, s.conv)
	} else {
		view, err = project.NatalView(nc, s.conv)
	}
	if err != nil {
		status = "error"
		return "", board.GraphDTO{}, err
	}
	id := parsed.ChartID
	if strings.TrimSpace(id) == "" {
		base, err := board.Build(nc, s.conv)
		if err != nil {
			status = "error"
			return "", board.GraphDTO{}, err
		}
		id = base.Center.BuildHash
	}
	return id, board.BuildGraph(view, s.conv), nil
}
