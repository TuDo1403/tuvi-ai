package board

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	coregraph "tuvi/internal/core/graph"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
)

func TestBuildGraphLocalizesNodesAndEdges(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	require.NoError(t, err)
	view, err := project.Project(nc, project.TimeCoord{Year: 2026, Month: 4}, conv)
	require.NoError(t, err)

	dto := BuildGraph(view, conv)

	require.NotEmpty(t, dto.Nodes)
	require.NotEmpty(t, dto.Edges)
	palace := requireGraphNode(t, dto, coregraph.PalaceNodeID(canon.BranchTy))
	require.Equal(t, "palace", palace.Kind)
	require.Equal(t, "Tý", palace.Label)
	require.Equal(t, "Tý", palace.Branch)

	role := requireGraphNode(t, dto, coregraph.RoleNodeID(canon.RoleSelf))
	require.Equal(t, "role", role.Kind)
	require.Equal(t, "Mệnh", role.Label)
	require.Equal(t, "Mệnh", role.Role)

	cycle := requireGraphNode(t, dto, coregraph.CycleNodeID(canon.LayerAnnual))
	require.Equal(t, "cycle", cycle.Kind)
	require.Equal(t, "Lưu niên", cycle.Label)
	minor := requireGraphNode(t, dto, coregraph.CycleNodeID(canon.LayerMinorCycle))
	require.Equal(t, "cycle", minor.Kind)
	require.Equal(t, "Tiểu hạn", minor.Label)

	edge := requireGraphEdge(
		t,
		dto,
		coregraph.PalaceNodeID(canon.BranchTy),
		coregraph.PalaceNodeID(canon.BranchNgo),
		canon.EdgeOpposes,
	)
	require.Equal(t, "xung chiếu", edge.Label)

	patternNode := requireFirstPatternNode(t, dto)
	require.NotEmpty(t, patternNode.PatternMatchID)
	require.NotEqual(t, patternNode.PatternID, patternNode.PatternMatchID)
	require.NotEmpty(t, patternNode.PatternExplanation)
	require.NotNil(t, patternNode.PatternFocusID)
	require.NotEmpty(t, patternNode.PatternFocus)
	require.NotEmpty(t, patternNode.PatternRelation)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Kind)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Branches)
	require.NotEmpty(t, patternNode.PatternNarrative)
	require.Contains(t, patternNode.PatternNarrative, patternNode.Pattern)
	require.Contains(t, patternNode.PatternNarrative, patternNode.PatternFocus)
	require.Contains(t, patternNode.PatternNarrative, patternNode.PatternRelation)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Text)
	require.Contains(t, patternNode.PatternExplanation[0].Text, patternNode.PatternExplanation[0].Kind)
	require.Contains(t, patternNode.PatternExplanation[0].Text, patternNode.PatternExplanation[0].Branches[0].Name)
}

func TestBuildGraphMarksFocusAnchoredPatterns(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(14, 3, 2000, 15, 30, true), conv)
	require.NoError(t, err)
	view, err := project.NatalView(nc, conv)
	require.NoError(t, err)

	dto := BuildGraph(view, conv)

	anchoredPattern := findPatternNodeByID(t, dto, string(pattern.ID("an_quang_thien_quy")))
	regularPattern := findPatternNodeByID(t, dto, string(pattern.ID("ta_phu_huu_bat")))
	require.True(t, anchoredPattern.PatternFocusAnchor)
	require.False(t, regularPattern.PatternFocusAnchor)
}

func requireGraphNode(t *testing.T, dto GraphDTO, id string) GraphNodeDTO {
	t.Helper()
	for _, node := range dto.Nodes {
		if node.ID == id {
			return node
		}
	}
	t.Fatalf("graph node %q not found", id)
	return GraphNodeDTO{}
}

func requireGraphEdge(t *testing.T, dto GraphDTO, from, to string, kind canon.RelationKind) GraphEdgeDTO {
	t.Helper()
	for _, edge := range dto.Edges {
		if edge.From == from && edge.To == to && edge.KindID == uint8(kind) {
			return edge
		}
	}
	t.Fatalf("graph edge %q -> %q kind %d not found", from, to, kind)
	return GraphEdgeDTO{}
}

func requireFirstPatternNode(t *testing.T, dto GraphDTO) GraphNodeDTO {
	t.Helper()
	for _, node := range dto.Nodes {
		if node.Kind == "pattern" {
			return node
		}
	}
	t.Fatalf("pattern node not found")
	return GraphNodeDTO{}
}

func findPatternNodeByID(t *testing.T, dto GraphDTO, patternID string) GraphNodeDTO {
	t.Helper()
	for _, node := range dto.Nodes {
		if node.Kind == "pattern" && node.PatternID == patternID {
			return node
		}
	}
	t.Fatalf("pattern node %q not found", patternID)
	return GraphNodeDTO{}
}
