package mcpserver

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/convention"
)

func TestToolsListIncludesChartSurface(t *testing.T) {
	srv := New(convention.CohocVNReference())

	tools := srv.Tools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}

	require.Contains(t, names, "chart.get")
	require.Contains(t, names, "palace.get")
	require.Contains(t, names, "viewing_set.get")
	require.Contains(t, names, "relations.get")
}

func TestCallChartGetReturnsBoardDTO(t *testing.T) {
	srv := New(convention.CohocVNReference())

	result, err := srv.CallTool(context.Background(), "chart.get", birthArgs())
	require.NoError(t, err)
	require.False(t, result.IsError)
	require.Len(t, result.Content, 1)

	var payload ChartPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.ID)
	require.Equal(t, payload.ID, payload.Board.Center.BuildHash)
	require.Equal(t, "Canh", payload.Board.Center.YearStem)
	require.Equal(t, "Ngọ", payload.Board.Center.YearBranch)
}

func TestCallPalaceGetReturnsRequestedRoleCell(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["role"] = "Mệnh"

	result, err := srv.CallTool(context.Background(), "palace.get", args)
	require.NoError(t, err)

	var payload PalacePayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "Mệnh", payload.Cell.Role)
	require.Equal(t, "Sửu", payload.Cell.Branch)
	require.NotEmpty(t, payload.Cell.Stars)
}

func TestHandleJSONRPCToolsList(t *testing.T) {
	srv := New(convention.CohocVNReference())
	res := srv.Handle(context.Background(), Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/list"})

	require.Nil(t, res.Error)
	encoded, err := json.Marshal(res.Result)
	require.NoError(t, err)
	require.Contains(t, string(encoded), "chart.get")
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
