package pattern

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/project"
	"tuvi/internal/core/resolve"
)

func requireDefinition(t *testing.T, defs []Definition, id ID) Definition {
	t.Helper()
	for _, def := range defs {
		if def.ID == id {
			return def
		}
	}
	require.Failf(t, "missing definition", "definition %s not found in %v", id, defs)
	return Definition{}
}

func requirePattern(t *testing.T, matches []Match, id ID) Match {
	t.Helper()
	for _, m := range matches {
		if m.ID == id {
			return m
		}
	}
	require.Failf(t, "missing pattern", "pattern %s not found in %v", id, matches)
	return Match{}
}

func syntheticPatternView(placements []resolve.ResolvedPlacement, markers []chart.MarkerSpan) project.ChartView {
	nc := &chart.NatalChart{}
	nc.RoleAt[canon.RoleSelf] = canon.BranchTy
	for i := 0; i < canon.BranchCount; i++ {
		nc.Seats[i] = chart.Seat{Branch: canon.Branch(i)}
	}
	return project.ChartView{
		Natal:     nc,
		Effective: placements,
		Markers:   markers,
	}
}

func syntheticPlacement(star canon.StarID, branch canon.Branch, class canon.StarKind, brightness canon.Brightness, transforms canon.TransformBits) resolve.ResolvedPlacement {
	return resolve.ResolvedPlacement{
		Placement: chart.Placement{
			ID:     star,
			At:     branch,
			Source: chart.SourceRef{Layer: canon.LayerNatal},
		},
		Brightness: brightness,
		Transforms: transforms,
		Class:      class,
	}
}

func syntheticPlacementInLayer(star canon.StarID, branch canon.Branch, layer canon.SourceLayer) resolve.ResolvedPlacement {
	placement := syntheticPlacement(star, branch, canon.StarAssist, canon.BrightnessNone, 0)
	placement.Source.Layer = layer
	return placement
}

func placementSets(matches []Match) []string {
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		parts := make([]string, 0, len(match.Placements))
		for _, placement := range match.Placements {
			parts = append(parts, fmt.Sprintf("%d", placement))
		}
		out = append(out, strings.Join(parts, ","))
	}
	return out
}
