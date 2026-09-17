package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"

	"github.com/stretchr/testify/require"
)

type mcpTransformHit struct {
	year int
	role canon.PalaceRole
}

func firstMCPAnnualTransformHit(t *testing.T, transform canon.Transform, fromYear, toYear int) mcpTransformHit {
	t.Helper()
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromLunar(15, 6, 1990, false, 12, true), conv)
	require.NoError(t, err)
	for year := fromYear; year <= toYear; year++ {
		view, err := project.Project(nc, project.TimeCoord{Year: year}, conv)
		require.NoError(t, err)
		for _, placement := range view.Effective {
			if placement.Transforms.Has(canon.LayerAnnual, transform) {
				return mcpTransformHit{year: year, role: nc.Seats[placement.At].Role}
			}
		}
	}
	require.Failf(t, "missing annual transform hit", "transform %d between %d and %d", transform, fromYear, toYear)
	return mcpTransformHit{}
}

func mcpFrame(payload string) string {
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(payload), payload)
}

func chartIDFromBirth(t *testing.T, srv *Server) string {
	t.Helper()
	result, err := srv.CallTool(context.Background(), "chart.get", birthArgs())
	require.NoError(t, err)
	require.False(t, result.IsError)
	var payload ChartPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.ID)
	return payload.ID
}

func birthArgs() map[string]any {
	return map[string]any{
		"calendar": "lunar",
		"day":      15,
		"month":    6,
		"year":     1990,
		"hour":     12,
		"minute":   0,
		"male":     true,
	}
}

func defaultSolarBirthArgs() map[string]any {
	return map[string]any{
		"calendar":         "solar",
		"birth_date_solar": true,
		"day":              14,
		"month":            3,
		"year":             2000,
		"hour":             15,
		"minute":           30,
		"male":             true,
		"leap_month":       false,
	}
}
