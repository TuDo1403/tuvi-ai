package graph

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
	"tuvi/internal/core/resolve"
)

func TestToGraphBuildsFixedBranchAndProjectionEdges(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	require.NoError(t, err)
	view, err := project.Project(nc, project.TimeCoord{Year: 2026, Month: 4, Day: 10}, conv)
	require.NoError(t, err)
	matches := pattern.Detect(view)
	require.NotEmpty(t, matches)

	g := ToGraph(view)

	require.NotNil(t, g.Node(PalaceNodeID(canon.BranchTy)))
	require.NotNil(t, g.Node(PalaceNodeID(canon.BranchNgo)))
	require.True(t, g.HasEdge(PalaceNodeID(canon.BranchTy), PalaceNodeID(canon.BranchNgo), canon.EdgeOpposes))
	require.True(t, g.HasEdge(PalaceNodeID(canon.BranchTy), PalaceNodeID(canon.BranchThin), canon.EdgeTriad))
	require.True(t, g.HasEdge(PalaceNodeID(canon.BranchTy), PalaceNodeID(canon.BranchThan), canon.EdgeTriad))
	require.True(t, g.HasEdge(PalaceNodeID(canon.BranchTy), PalaceNodeID(canon.BranchSuu), canon.EdgeHarmonizes))
	require.True(t, g.HasEdge(PalaceNodeID(canon.BranchTy), PalaceNodeID(canon.BranchHoi), canon.EdgeFlanks))
	require.True(t, g.HasEdge(PalaceNodeID(canon.BranchTy), PalaceNodeID(canon.BranchSuu), canon.EdgeFlanks))

	require.True(t, g.HasEdge(ChartNodeID, PalaceNodeID(nc.BodyAt), canon.EdgeBodySeat))
	require.True(t, g.HasEdge(CycleNodeID(canon.LayerMajorCycle), PalaceNodeID(view.Cycles.Major.Palace), canon.EdgeActivatedByCycle))
	require.True(t, g.HasEdge(CycleNodeID(canon.LayerAnnual), PalaceNodeID(view.Cycles.Annual.Palace), canon.EdgeActivatedByCycle))
	require.True(t, g.HasEdge(CycleNodeID(canon.LayerMinorCycle), PalaceNodeID(view.Cycles.Minor.Palace), canon.EdgeActivatedByCycle))
	require.True(t, g.HasEdge(CycleNodeID(canon.LayerMonthly), PalaceNodeID(view.Cycles.Monthly.Palace), canon.EdgeActivatedByCycle))
	require.True(t, g.HasEdge(CycleNodeID(canon.LayerDaily), PalaceNodeID(view.Cycles.Daily.Palace), canon.EdgeActivatedByCycle))
	spt := requireGraphPattern(t, matches, pattern.PatternSatPhaTham)
	sptNodeID := PatternMatchNodeID(spt)
	patternNode := g.Node(sptNodeID)
	require.NotNil(t, patternNode)
	require.Equal(t, spt.Focus, patternNode.PatternFocus)
	require.Equal(t, spt.Relation, patternNode.PatternRelation)
	require.NotEmpty(t, patternNode.PatternExplanation)
	require.Equal(t, spt.Explanation[0].Kind, patternNode.PatternExplanation[0].Kind)
	require.True(t, g.HasEdge(sptNodeID, PlacementNodeID(spt.Placements[0]), canon.EdgeFormsPattern))
}

func TestToGraphBuildsDistinctNodesForRepeatedPatternID(t *testing.T) {
	view := project.ChartView{Effective: []resolve.ResolvedPlacement{
		{
			Placement: chart.Placement{
				ID:     canon.StarTaPhu,
				At:     canon.BranchTy,
				Source: chart.SourceRef{Layer: canon.LayerNatal},
			},
		},
		{
			Placement: chart.Placement{
				ID:     canon.StarHuuBat,
				At:     canon.BranchSuu,
				Source: chart.SourceRef{Layer: canon.LayerNatal},
			},
		},
	}}
	matches := []pattern.Match{
		{
			ID:         pattern.ID("repeat"),
			Name:       "Repeat",
			Focus:      canon.BranchTy,
			Relation:   pattern.RelationConjunction,
			Branches:   []canon.Branch{canon.BranchTy},
			Placements: []int{0},
		},
		{
			ID:         pattern.ID("repeat"),
			Name:       "Repeat",
			Focus:      canon.BranchSuu,
			Relation:   pattern.RelationConjunction,
			Branches:   []canon.Branch{canon.BranchSuu},
			Placements: []int{1},
		},
	}

	g := ToGraphWithPatterns(view, matches)
	firstID := PatternMatchNodeID(matches[0])
	secondID := PatternMatchNodeID(matches[1])

	require.NotEqual(t, PatternNodeID(pattern.ID("repeat")), firstID)
	require.NotEqual(t, firstID, secondID)
	require.NotNil(t, g.Node(firstID))
	require.NotNil(t, g.Node(secondID))
	require.True(t, g.HasEdge(firstID, PlacementNodeID(0), canon.EdgeFormsPattern))
	require.True(t, g.HasEdge(secondID, PlacementNodeID(1), canon.EdgeFormsPattern))
	require.Len(t, patternNodes(g, pattern.ID("repeat")), 2)
}

func requireGraphPattern(t *testing.T, matches []pattern.Match, id pattern.ID) pattern.Match {
	t.Helper()
	for _, match := range matches {
		if match.ID == id {
			return match
		}
	}
	require.Failf(t, "missing pattern", "pattern %s not found in %v", id, matches)
	return pattern.Match{}
}

func patternNodes(g Graph, id pattern.ID) []Node {
	var out []Node
	for _, node := range g.Nodes {
		if node.Kind == NodePattern && node.Pattern == id {
			out = append(out, node)
		}
	}
	return out
}
