package pattern

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/project"
)

// IsFocusAnchored reports whether a pattern definition is anchored to the focus branch.
func IsFocusAnchored(id ID) bool {
	for _, def := range defaultDefinitions {
		if def.ID == id {
			return def.Anchor == AnchorFocus
		}
	}
	return false
}

func Name(id ID) string {
	for _, def := range defaultDefinitions {
		if def.ID == id {
			return def.Name
		}
	}
	return string(id)
}

func DefinitionMetadata(id ID) (specialTags []string, requiresKnowledgeSearch bool, knowledgeQueries []string, knowledgeProfile KnowledgeProfile, interpretationRisk string) {
	for _, def := range defaultDefinitions {
		if def.ID == id {
			return append([]string(nil), def.SpecialTags...), def.RequiresKnowledgeSearch, append([]string(nil), def.KnowledgeQueries...), cloneKnowledgeProfile(def.KnowledgeProfile), def.InterpretationRisk
		}
	}
	return nil, false, nil, KnowledgeProfile{}, ""
}

func DefaultDefinitions() []Definition {
	out := make([]Definition, len(defaultDefinitions))
	for i, def := range defaultDefinitions {
		out[i] = cloneDefinition(def)
	}
	return out
}

func Detect(view project.ChartView) []Match {
	return DetectWithDefinitions(view, defaultDefinitions)
}

func DetectByFocus(view project.ChartView) []FocusMatch {
	return DetectWithDefinitionsByFocus(view, defaultDefinitions)
}

func DetectWithDefinitions(view project.ChartView, definitions []Definition) []Match {
	focusMatches := DetectWithDefinitionsByFocus(view, definitions)
	var out []Match
	seen := map[string]bool{}
	// occurrence collapses matches of the same pattern over the same placements
	// that differ only by the relation lens used to detect them: a conjunct pair
	// (đồng cung) also satisfies the looser opposition/triad pool, which would
	// otherwise surface one occurrence several times (e.g. Lộc Mã Giao Trì shown
	// as both đồng cung and xung chiếu). We keep the tightest satisfied relation.
	occurrence := map[string]int{}
	for _, fm := range focusMatches {
		key := matchKey(fm.Match)
		if seen[key] {
			continue
		}
		seen[key] = true

		occKey := occurrenceKey(fm.Match)
		if i, ok := occurrence[occKey]; ok {
			if relationRank(fm.Match.Relation) < relationRank(out[i].Relation) {
				out[i] = fm.Match
			}
			continue
		}
		occurrence[occKey] = len(out)
		out = append(out, fm.Match)
	}
	return out
}

func DetectWithDefinitionsByFocus(view project.ChartView, definitions []Definition) []FocusMatch {
	out := detectWithDefinitionsByFocus(view, definitions)
	projected, originalIndices := projectedOnlyView(view)
	if len(originalIndices) == 0 {
		return out
	}

	seen := map[string]bool{}
	for _, fm := range out {
		seen[focusMatchKey(fm.Focus, fm.Match)] = true
	}
	for _, fm := range detectWithDefinitionsByFocus(projected, projectedScopeDefinitions(definitions)) {
		fm.Match = remapMatchPlacements(fm.Match, originalIndices)
		key := focusMatchKey(fm.Focus, fm.Match)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, fm)
	}
	return out
}

func detectWithDefinitionsByFocus(view project.ChartView, definitions []Definition) []FocusMatch {
	ctx := newContext(view)
	var out []FocusMatch
	seen := map[string]bool{}
	for _, def := range definitions {
		if def.ID == "" || len(definitionRequirements(def)) == 0 {
			continue
		}
		for _, relation := range definitionRelations(def) {
			for i := 0; i < canon.BranchCount; i++ {
				candidate := candidateFor(canon.Branch(i), relation)
				match, ok := evaluateDefinition(def, relation, candidate, ctx)
				if !ok {
					continue
				}
				key := focusMatchKey(candidate.focus, match)
				if seen[key] {
					continue
				}
				seen[key] = true
				out = append(out, FocusMatch{Focus: candidate.focus, Match: match})
			}
		}
	}
	return out
}
