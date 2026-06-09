package timeline

import (
	"fmt"
	"sort"
	"tuvi/internal/core/canon"
)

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
