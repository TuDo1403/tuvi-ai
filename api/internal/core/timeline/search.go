package timeline

import (
	"encoding/hex"
	"fmt"
	"sort"
	"time"

	"tuvi/internal/core/canon"
)

func Search(req SearchRequest) (SearchResult, error) {
	if req.Chart == nil {
		return SearchResult{}, fmt.Errorf("timeline: nil natal chart")
	}
	if req.Grain == "" {
		req.Grain = GrainYear
	}
	if req.Grain != GrainYear && req.Grain != GrainMajorCycle && req.Grain != GrainMonth && req.Grain != GrainDay && req.Grain != GrainHour {
		return SearchResult{}, fmt.Errorf("timeline: unsupported grain %q", req.Grain)
	}
	if req.Return.Limit <= 0 {
		req.Return.Limit = 10
	}

	normalized, err := NormalizeRange(req.Chart, req.Range, req.NowYear)
	if err != nil {
		return SearchResult{}, err
	}
	topicRole := req.Topic.Role
	topicBranch := req.Chart.RoleAt[topicRole]
	index, err := buildIndex(req, normalized, topicBranch)
	if err != nil {
		return SearchResult{}, err
	}

	matches := make([]Match, 0, len(index))
	for _, period := range index {
		match, ok := evaluatePeriod(req, period, topicRole)
		if ok {
			matches = append(matches, match)
		}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score > matches[j].Score
		}
		return periodLess(matches[i].Period, matches[j].Period)
	})
	if len(matches) > req.Return.Limit {
		matches = matches[:req.Return.Limit]
	}

	id := hex.EncodeToString(req.Chart.BuildHash[:])
	return SearchResult{
		ID:          id,
		SearchID:    fmt.Sprintf("search_%s_%s_%d_%d", id, req.Grain, normalized.FromYear, normalized.ToYear),
		Grain:       req.Grain,
		Range:       normalized,
		Topic:       req.Topic,
		TopicRole:   topicRole,
		TopicBranch: topicBranch,
		Matches:     matches,
		Facets:      buildFacets(matches),
		CreatedAt:   time.Now().UTC(),
	}, nil
}

func evaluatePeriod(req SearchRequest, period IndexedPeriod, topicRole canon.PalaceRole) (Match, bool) {
	for _, criterion := range req.Query.MustNot {
		if matched, _ := evaluateCriterion(req, period, topicRole, criterion); matched {
			return Match{}, false
		}
	}

	score := 0
	criteria := make([]CriterionResult, 0, len(req.Query.Must)+len(req.Query.Should))
	evidence := make([]Evidence, 0, 8)
	evidenceSeen := map[string]bool{}
	addEvidence := func(items []Evidence) []string {
		ids := make([]string, 0, len(items))
		for _, item := range items {
			ids = append(ids, item.EvidenceID)
			if evidenceSeen[item.EvidenceID] {
				continue
			}
			evidenceSeen[item.EvidenceID] = true
			evidence = append(evidence, item)
		}
		return ids
	}

	for _, criterion := range req.Query.Must {
		matched, items := evaluateCriterion(req, period, topicRole, criterion)
		if !matched {
			return Match{}, false
		}
		score += criterion.Weight
		criteria = append(criteria, CriterionResult{
			CriterionID: criterionID(criterion),
			Status:      CriterionMatched,
			Score:       criterion.Weight,
			EvidenceIDs: addEvidence(items),
		})
	}

	shouldMatches := 0
	for _, criterion := range req.Query.Should {
		matched, items := evaluateCriterion(req, period, topicRole, criterion)
		status := CriterionNotMatched
		criterionScore := 0
		ids := []string{}
		if matched {
			status = CriterionMatched
			criterionScore = criterion.Weight
			score += criterion.Weight
			shouldMatches++
			ids = addEvidence(items)
		}
		criteria = append(criteria, CriterionResult{
			CriterionID: criterionID(criterion),
			Status:      status,
			Score:       criterionScore,
			EvidenceIDs: ids,
		})
	}

	minShould := req.Query.MinimumShouldMatch
	if minShould == 0 && len(req.Query.Must) == 0 && len(req.Query.Should) > 0 {
		minShould = 1
	}
	if shouldMatches < minShould {
		return Match{}, false
	}
	if len(req.Query.Must) == 0 && len(req.Query.Should) == 0 {
		return Match{}, false
	}

	return Match{
		MatchID:    "match_" + periodID(period.Key),
		Period:     period.Key,
		Score:      score,
		Confidence: confidenceFor(score, len(criteria)),
		Polarity:   polarityFor(evidence),
		Criteria:   criteria,
		Evidence:   evidence,
		Warnings:   []string{"Activation windows are not guaranteed events; verify natal structure and major-cycle quality."},
	}, true
}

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

func confidenceFor(score int, criteriaCount int) string {
	if score >= 80 || criteriaCount >= 3 {
		return "high"
	}
	if score >= 30 || criteriaCount >= 1 {
		return "medium"
	}
	return "low"
}

func polarityFor(evidence []Evidence) string {
	if len(evidence) == 0 {
		return "neutral"
	}
	hasPressure := false
	hasSupport := false
	for _, item := range evidence {
		if item.Transform == canon.TransformKy || item.StarClass == canon.StarMalefic {
			hasPressure = true
		} else {
			hasSupport = true
		}
	}
	switch {
	case hasPressure && hasSupport:
		return "mixed"
	case hasPressure:
		return "pressure"
	default:
		return "support"
	}
}

func periodLess(a, b PeriodKey) bool {
	if a.Kind == GrainMajorCycle || b.Kind == GrainMajorCycle {
		if a.MajorFromAge != b.MajorFromAge {
			return a.MajorFromAge < b.MajorFromAge
		}
		return a.MajorBranch < b.MajorBranch
	}
	if a.Year != b.Year {
		return a.Year < b.Year
	}
	if a.Month != b.Month {
		return a.Month < b.Month
	}
	if a.Day != b.Day {
		return a.Day < b.Day
	}
	if a.Hour != b.Hour {
		return a.Hour < b.Hour
	}
	return a.Age < b.Age
}

func buildFacets(matches []Match) Facets {
	byKey := map[string]*MajorCycleFacet{}
	order := make([]string, 0)
	for _, match := range matches {
		key := fmt.Sprintf("%d:%d:%d", match.Period.MajorFromAge, match.Period.MajorToAge, match.Period.MajorBranch)
		facet, ok := byKey[key]
		if !ok {
			facet = &MajorCycleFacet{
				FromAge: match.Period.MajorFromAge,
				ToAge:   match.Period.MajorToAge,
				Role:    match.Period.MajorRole,
				Branch:  match.Period.MajorBranch,
			}
			byKey[key] = facet
			order = append(order, key)
		}
		facet.MatchCount++
		if match.Score > facet.MaxScore {
			facet.MaxScore = match.Score
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		return byKey[order[i]].FromAge < byKey[order[j]].FromAge
	})
	out := make([]MajorCycleFacet, 0, len(order))
	for _, key := range order {
		out = append(out, *byKey[key])
	}
	return Facets{ByMajorCycle: out}
}

func intersectIndices(a, b []int) []int {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	seen := make(map[int]struct{}, len(b))
	for _, idx := range b {
		seen[idx] = struct{}{}
	}
	out := make([]int, 0, min(len(a), len(b)))
	for _, idx := range a {
		if _, ok := seen[idx]; ok {
			out = append(out, idx)
		}
	}
	return out
}

func comboBranchMatches(mode ComboMode, branch canon.Branch, byStar map[canon.StarID][]Fact, stars []canon.StarID) bool {
	for _, star := range stars[1:] {
		found := false
		for _, fact := range byStar[star] {
			switch mode {
			case ComboSamePalace, ComboSameBranch:
				found = fact.Branch == branch
			case ComboSameTriad:
				triad := [3]canon.Branch{branch, branch.Add(4), branch.Add(-4)}
				found = fact.Branch == triad[0] || fact.Branch == triad[1] || fact.Branch == triad[2]
			case ComboSameOppositionAxis:
				found = fact.Branch == branch || fact.Branch == branch.Add(6)
			default:
				found = fact.Branch == branch
			}
			if found {
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func firstFactAtBranch(facts []Fact, branch canon.Branch) Fact {
	for _, fact := range facts {
		if fact.Branch == branch {
			return fact
		}
	}
	if len(facts) > 0 {
		return facts[0]
	}
	return Fact{}
}

func strengthAtLeast(got string, want string) bool {
	if want == "" {
		return true
	}
	rank := map[string]int{"weak": 1, "medium": 2, "strong": 3}
	return rank[got] >= rank[want]
}
