package pattern

import (
	"sort"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/project"
)

func projectedScopeDefinitions(definitions []Definition) []Definition {
	if usesDefaultDefinitions(definitions) {
		projectedDefaultDefinitionsOnce.Do(func() {
			projectedDefaultDefinitions = buildProjectedScopeDefinitions(defaultDefinitions)
		})
		return projectedDefaultDefinitions
	}
	return buildProjectedScopeDefinitions(definitions)
}

func usesDefaultDefinitions(definitions []Definition) bool {
	return len(definitions) == len(defaultDefinitions) &&
		len(definitions) > 0 &&
		&definitions[0] == &defaultDefinitions[0]
}

func buildProjectedScopeDefinitions(definitions []Definition) []Definition {
	out := make([]Definition, 0, len(definitions))
	for _, def := range definitions {
		// Empty-palace patterns such as VCD are natal structural conditions.
		// Running them against a projected-only view would make every palace look
		// empty of natal major stars, allowing L. malefics to create false VCDs.
		if definitionHasRequirement(def, RequirementEmptyMajorPalace) {
			continue
		}
		projected := cloneDefinition(def)
		projected.Scope = ScopeProjected
		out = append(out, projected)
	}
	return out
}

func definitionHasRequirement(def Definition, kind RequirementKind) bool {
	for _, req := range definitionRequirements(def) {
		if req.Kind == kind {
			return true
		}
	}
	return false
}

func projectedOnlyView(view project.ChartView) (project.ChartView, []int) {
	projected := view
	projected.Effective = nil
	originalIndices := []int{}
	for i, placement := range view.Effective {
		if placement.Source.Layer == canon.LayerNatal {
			continue
		}
		projected.Effective = append(projected.Effective, placement)
		originalIndices = append(originalIndices, i)
	}
	projected.Markers = nil
	for _, marker := range view.Markers {
		if marker.Source.Layer == canon.LayerNatal {
			continue
		}
		projected.Markers = append(projected.Markers, marker)
	}
	return projected, originalIndices
}

func remapMatchPlacements(match Match, originalIndices []int) Match {
	match.Placements = remapPlacementIndices(match.Placements, originalIndices)
	for i := range match.Explanation {
		match.Explanation[i].Placements = remapPlacementIndices(match.Explanation[i].Placements, originalIndices)
	}
	return match
}

func remapPlacementIndices(indices []int, originalIndices []int) []int {
	out := make([]int, 0, len(indices))
	for _, index := range indices {
		if index < 0 || index >= len(originalIndices) {
			continue
		}
		out = append(out, originalIndices[index])
	}
	sort.Ints(out)
	return out
}
