package mcpserver

import (
	"context"
	"encoding/json"
	"testing"
	"tuvi/internal/core/convention"

	"github.com/stretchr/testify/require"
)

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

func TestChartGetBuildHashCanBeReusedAsChartID(t *testing.T) {
	srv := New(convention.CohocVNReference())

	chartResult, err := srv.CallTool(context.Background(), "chart.get", birthArgs())
	require.NoError(t, err)
	require.False(t, chartResult.IsError)

	var chartPayload ChartPayload
	require.NoError(t, json.Unmarshal([]byte(chartResult.Content[0].Text), &chartPayload))
	require.NotEmpty(t, chartPayload.ID)

	palaceResult, err := srv.CallTool(context.Background(), "palace.get", map[string]any{
		"chart_id": chartPayload.ID,
		"role":     "career",
	})
	require.NoError(t, err)
	require.False(t, palaceResult.IsError)

	var palacePayload PalacePayload
	require.NoError(t, json.Unmarshal([]byte(palaceResult.Content[0].Text), &palacePayload))
	require.Equal(t, chartPayload.ID, palacePayload.ID)
	require.Equal(t, "Quan Lộc", palacePayload.Role)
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

func TestPalaceGetRequiresSelectorAndSupportsBranch(t *testing.T) {
	srv := New(convention.CohocVNReference())

	missingSelector, err := srv.CallTool(context.Background(), "palace.get", birthArgs())
	require.NoError(t, err)
	require.True(t, missingSelector.IsError)
	require.Contains(t, missingSelector.Content[0].Text, "role or branch is required")

	args := birthArgs()
	args["branch"] = "ngo"
	result, err := srv.CallTool(context.Background(), "palace.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload PalacePayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "ngo", payload.BranchID)
	require.Equal(t, "Ngọ", payload.Branch)
}

func TestRelationsGetReturnsCanonicalBranchRefs(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["role"] = "spouse"

	result, err := srv.CallTool(context.Background(), "relations.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload RelationsPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.BranchID)
	require.NotEmpty(t, payload.Branch)
	require.NotEmpty(t, payload.Opposition.BranchID)
	require.NotEmpty(t, payload.Opposition.Branch)
	require.Len(t, payload.Triad, 3)
	for _, branch := range payload.Triad {
		require.NotEmpty(t, branch.BranchID)
		require.NotEmpty(t, branch.Branch)
	}
	require.NotEmpty(t, payload.Harmony.BranchID)
	require.Len(t, payload.Flanking, 2)
}

func TestViewingSetGetReturnsRelationLabeledMembers(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["role"] = "self"

	result, err := srv.CallTool(context.Background(), "viewing_set.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload ViewingSetPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "self", payload.RoleID)
	require.Equal(t, "Mệnh", payload.Role)
	require.Len(t, payload.Members, 4)
	require.Equal(t, []string{"focus", "triad_forward", "triad_backward", "opposition"}, []string{
		payload.Members[0].Relation,
		payload.Members[1].Relation,
		payload.Members[2].Relation,
		payload.Members[3].Relation,
	})
	for _, member := range payload.Members {
		require.NotEmpty(t, member.RoleID)
		require.NotEmpty(t, member.Role)
		require.NotEmpty(t, member.BranchID)
		require.NotEmpty(t, member.Branch)
		require.NotEmpty(t, member.Cell.BranchID)
	}
}
