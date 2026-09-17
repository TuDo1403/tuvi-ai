package timeline

import "tuvi/internal/core/canon"

func evaluateCriterion(req SearchRequest, period IndexedPeriod, topicRole canon.PalaceRole, criterion Criterion) (bool, []Evidence) {
	switch criterion.Kind {
	case CriterionCycle:
		return evaluateCycle(req, period, topicRole, criterion)
	case CriterionPlacement:
		return evaluatePlacement(req, period, topicRole, criterion)
	case CriterionTransform:
		return evaluateTransform(req, period, topicRole, criterion)
	case CriterionCombo:
		return evaluateCombo(req, period, topicRole, criterion)
	case CriterionStarClassCount:
		return evaluateStarClassCount(req, period, topicRole, criterion)
	case CriterionActivation:
		return evaluateActivation(req, period, topicRole, criterion)
	default:
		return false, nil
	}
}

func evaluateCycle(req SearchRequest, period IndexedPeriod, topicRole canon.PalaceRole, criterion Criterion) (bool, []Evidence) {
	cycle := criterion.Cycle
	if cycle == "" {
		cycle = CycleMajor
	}
	matches := make([]Evidence, 0, 1)
	for _, idx := range period.ByKind[FactCycle] {
		fact := period.Facts[idx]
		if fact.Cycle != cycle {
			continue
		}
		if !selectorMatches(req.Chart, criterion.Where, topicRole, fact.Branch, fact.Role) {
			continue
		}
		matches = append(matches, evidenceFromFact(fact, criterion.Weight))
	}
	return len(matches) > 0, matches
}

func evaluatePlacement(req SearchRequest, period IndexedPeriod, topicRole canon.PalaceRole, criterion Criterion) (bool, []Evidence) {
	indices := period.ByKind[FactPlacement]
	if criterion.StarSet || criterion.Star != canon.StarNone {
		indices = intersectIndices(indices, period.ByStar[criterion.Star])
	}
	matches := make([]Evidence, 0, 2)
	for _, idx := range indices {
		fact := period.Facts[idx]
		if (criterion.LayerSet || criterion.Layer != 0) && fact.Layer != criterion.Layer {
			continue
		}
		if !selectorMatches(req.Chart, criterion.Where, topicRole, fact.Branch, fact.Role) {
			continue
		}
		matches = append(matches, evidenceFromFact(fact, criterion.Weight))
	}
	return len(matches) > 0, matches
}

func evaluateTransform(req SearchRequest, period IndexedPeriod, topicRole canon.PalaceRole, criterion Criterion) (bool, []Evidence) {
	indices := period.ByKind[FactTransform]
	if criterion.TransformSet || criterion.Transform != 0 {
		indices = intersectIndices(indices, period.ByTransform[criterion.Transform])
	}
	matches := make([]Evidence, 0, 2)
	for _, idx := range indices {
		fact := period.Facts[idx]
		if (criterion.SourceLayerSet || criterion.SourceLayer != 0) && fact.Layer != criterion.SourceLayer {
			continue
		}
		if !selectorIsEmpty(criterion.From) && !selectorMatches(req.Chart, criterion.From, topicRole, fact.FromBranch, fact.FromRole) {
			continue
		}
		if !selectorIsEmpty(criterion.To) && !selectorMatches(req.Chart, criterion.To, topicRole, fact.ToBranch, fact.ToRole) {
			continue
		}
		matches = append(matches, evidenceFromFact(fact, criterion.Weight))
	}
	return len(matches) > 0, matches
}

func evaluateCombo(req SearchRequest, period IndexedPeriod, topicRole canon.PalaceRole, criterion Criterion) (bool, []Evidence) {
	if len(criterion.Stars) == 0 {
		return false, nil
	}
	mode := criterion.Mode
	if mode == "" {
		mode = ComboSameViewingSet
	}
	byStar := make(map[canon.StarID][]Fact, len(criterion.Stars))
	for _, star := range criterion.Stars {
		for _, idx := range intersectIndices(period.ByKind[FactPlacement], period.ByStar[star]) {
			fact := period.Facts[idx]
			if (criterion.LayerSet || criterion.Layer != 0) && fact.Layer != criterion.Layer {
				continue
			}
			if !selectorMatches(req.Chart, criterion.Where, topicRole, fact.Branch, fact.Role) {
				continue
			}
			byStar[star] = append(byStar[star], fact)
		}
		if len(byStar[star]) == 0 {
			return false, nil
		}
	}
	if mode == ComboSameViewingSet {
		out := make([]Evidence, 0, len(criterion.Stars))
		for _, star := range criterion.Stars {
			out = append(out, evidenceFromFact(byStar[star][0], criterion.Weight))
		}
		return true, out
	}
	for _, candidate := range byStar[criterion.Stars[0]] {
		if comboBranchMatches(mode, candidate.Branch, byStar, criterion.Stars) {
			out := []Evidence{evidenceFromFact(candidate, criterion.Weight)}
			for _, star := range criterion.Stars[1:] {
				out = append(out, evidenceFromFact(firstFactAtBranch(byStar[star], candidate.Branch), criterion.Weight))
			}
			return true, out
		}
	}
	return false, nil
}

func evaluateStarClassCount(req SearchRequest, period IndexedPeriod, topicRole canon.PalaceRole, criterion Criterion) (bool, []Evidence) {
	minCount := criterion.MinCount
	if minCount <= 0 {
		minCount = 1
	}
	matches := make([]Evidence, 0, minCount)
	for _, idx := range period.ByKind[FactPlacement] {
		fact := period.Facts[idx]
		if (criterion.LayerSet || criterion.Layer != 0) && fact.Layer != criterion.Layer {
			continue
		}
		if (criterion.StarClassSet || criterion.StarClass != 0) && fact.StarClass != criterion.StarClass {
			continue
		}
		if !selectorMatches(req.Chart, criterion.Where, topicRole, fact.Branch, fact.Role) {
			continue
		}
		matches = append(matches, evidenceFromFact(fact, criterion.Weight))
	}
	if len(matches) < minCount {
		return false, nil
	}
	return true, matches[:minCount]
}

func evaluateActivation(req SearchRequest, period IndexedPeriod, topicRole canon.PalaceRole, criterion Criterion) (bool, []Evidence) {
	target := criterion.Target
	if selectorIsEmpty(target) {
		target = criterion.Where
	}
	if selectorIsEmpty(target) {
		target = Selector{Role: topicRole, Relations: []Relation{RelationViewingSet}}
	}
	allowed := map[string]bool{}
	for _, by := range criterion.By {
		allowed[by] = true
	}
	if len(allowed) == 0 {
		allowed["major_cycle_palace"] = true
		allowed["annual_menh"] = true
		allowed["thai_tue"] = true
		allowed["transform"] = true
	}
	matches := make([]Evidence, 0, 4)
	for _, fact := range period.Facts {
		switch {
		case allowed["major_cycle_palace"] && fact.Kind == FactCycle && fact.Cycle == CycleMajor:
		case allowed["annual_menh"] && fact.Kind == FactCycle && fact.Cycle == CycleAnnual:
		case allowed["thai_tue"] && fact.Kind == FactPlacement && fact.Star == canon.StarThaiTue:
		case allowed["transform"] && fact.Kind == FactTransform:
		default:
			continue
		}
		if !selectorMatches(req.Chart, target, topicRole, fact.Branch, fact.Role) {
			continue
		}
		if !strengthAtLeast(fact.Strength, criterion.MinStrength) {
			continue
		}
		matches = append(matches, evidenceFromFact(fact, criterion.Weight))
	}
	return len(matches) > 0, matches
}

func evidenceFromFact(fact Fact, weight int) Evidence {
	return Evidence{
		EvidenceID:      fact.ID,
		Kind:            fact.Kind,
		Layer:           fact.Layer,
		Cycle:           fact.Cycle,
		Role:            fact.Role,
		Branch:          fact.Branch,
		Star:            fact.Star,
		StarClass:       fact.StarClass,
		Transform:       fact.Transform,
		FromRole:        fact.FromRole,
		FromBranch:      fact.FromBranch,
		ToRole:          fact.ToRole,
		ToBranch:        fact.ToBranch,
		RelationToTopic: fact.RelationToTopic,
		Effect:          fact.Polarity,
		Weight:          weight,
	}
}

func criterionID(criterion Criterion) string {
	if criterion.ID != "" {
		return criterion.ID
	}
	return string(criterion.Kind)
}
