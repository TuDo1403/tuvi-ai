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
