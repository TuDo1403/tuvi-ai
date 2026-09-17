package timeline

import (
	"fmt"
	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/project"
)

type factNeeds struct {
	cycles     bool
	placements bool
	transforms bool
}

func factNeedsForQuery(query Query) factNeeds {
	needs := factNeeds{}
	for _, criterion := range query.Must {
		addCriterionNeeds(&needs, criterion)
	}
	for _, criterion := range query.Should {
		addCriterionNeeds(&needs, criterion)
	}
	for _, criterion := range query.MustNot {
		addCriterionNeeds(&needs, criterion)
	}
	return needs
}

func addCriterionNeeds(needs *factNeeds, criterion Criterion) {
	switch criterion.Kind {
	case CriterionCycle:
		needs.cycles = true
	case CriterionPlacement, CriterionCombo, CriterionStarClassCount:
		needs.placements = true
	case CriterionTransform:
		needs.transforms = true
	case CriterionActivation:
		addActivationNeeds(needs, criterion)
	}
}

func addActivationNeeds(needs *factNeeds, criterion Criterion) {
	if len(criterion.By) == 0 {
		needs.cycles = true
		needs.placements = true
		needs.transforms = true
		return
	}
	for _, by := range criterion.By {
		switch by {
		case "major_cycle_palace", "annual_menh":
			needs.cycles = true
		case "thai_tue":
			needs.placements = true
		case "transform":
			needs.transforms = true
		}
	}
}

func addNeededFacts(req SearchRequest, indexed *IndexedPeriod, view project.ChartView, topicBranch canon.Branch, includeAnnual bool, needs factNeeds) {
	if needs.cycles {
		addCycleFacts(req, indexed, view, topicBranch, includeAnnual)
	}
	if needs.placements {
		addPlacementFacts(req, indexed, view, topicBranch)
	}
	if needs.transforms {
		addTransformFacts(req, indexed, view, topicBranch)
	}
}

func addCycleFacts(req SearchRequest, indexed *IndexedPeriod, view project.ChartView, topicBranch canon.Branch, includeAnnual bool) {
	major := view.Cycles.Major
	majorRole := req.Chart.Seats[major.Palace].Role
	addFact(indexed, Fact{
		ID:              fmt.Sprintf("ev_%s_cycle_major_%d_%d", periodID(indexed.Key), indexed.Key.MajorFromAge, indexed.Key.MajorToAge),
		Kind:            FactCycle,
		Period:          indexed.Key,
		Cycle:           CycleMajor,
		Layer:           canon.LayerMajorCycle,
		Role:            majorRole,
		Branch:          major.Palace,
		RelationToTopic: relationBetween(topicBranch, major.Palace),
		Strength:        relationStrength(relationBetween(topicBranch, major.Palace)),
	})
	if !includeAnnual {
		return
	}
	minor := view.Cycles.Minor
	minorRole := req.Chart.Seats[minor.Palace].Role
	addFact(indexed, Fact{
		ID:              fmt.Sprintf("ev_%s_cycle_minor_%d", periodID(indexed.Key), indexed.Key.Year),
		Kind:            FactCycle,
		Period:          indexed.Key,
		Cycle:           CycleMinor,
		Layer:           canon.LayerMinorCycle,
		Role:            minorRole,
		Branch:          minor.Palace,
		RelationToTopic: relationBetween(topicBranch, minor.Palace),
		Strength:        relationStrength(relationBetween(topicBranch, minor.Palace)),
	})
	annual := view.Cycles.Annual
	annualRole := req.Chart.Seats[annual.Palace].Role
	addFact(indexed, Fact{
		ID:              fmt.Sprintf("ev_%s_cycle_annual_%d", periodID(indexed.Key), indexed.Key.Year),
		Kind:            FactCycle,
		Period:          indexed.Key,
		Cycle:           CycleAnnual,
		Layer:           canon.LayerAnnual,
		Role:            annualRole,
		Branch:          annual.Palace,
		RelationToTopic: relationBetween(topicBranch, annual.Palace),
		Strength:        relationStrength(relationBetween(topicBranch, annual.Palace)),
	})
	if view.Time.Month != 0 {
		monthly := view.Cycles.Monthly
		monthlyRole := req.Chart.Seats[monthly.Palace].Role
		addFact(indexed, Fact{
			ID:              fmt.Sprintf("ev_%s_cycle_monthly_%d_%02d", periodID(indexed.Key), indexed.Key.Year, indexed.Key.Month),
			Kind:            FactCycle,
			Period:          indexed.Key,
			Cycle:           CycleMonthly,
			Layer:           canon.LayerMonthly,
			Role:            monthlyRole,
			Branch:          monthly.Palace,
			RelationToTopic: relationBetween(topicBranch, monthly.Palace),
			Strength:        relationStrength(relationBetween(topicBranch, monthly.Palace)),
		})
	}
	if view.Time.Day != 0 {
		daily := view.Cycles.Daily
		dailyRole := req.Chart.Seats[daily.Palace].Role
		addFact(indexed, Fact{
			ID:              fmt.Sprintf("ev_%s_cycle_daily_%d_%02d_%02d", periodID(indexed.Key), indexed.Key.Year, indexed.Key.Month, indexed.Key.Day),
			Kind:            FactCycle,
			Period:          indexed.Key,
			Cycle:           CycleDaily,
			Layer:           canon.LayerDaily,
			Role:            dailyRole,
			Branch:          daily.Palace,
			RelationToTopic: relationBetween(topicBranch, daily.Palace),
			Strength:        relationStrength(relationBetween(topicBranch, daily.Palace)),
		})
	}
}

func addPlacementFacts(req SearchRequest, indexed *IndexedPeriod, view project.ChartView, topicBranch canon.Branch) {
	for placementIndex, placement := range view.Effective {
		role := req.Chart.Seats[placement.At].Role
		relation := relationBetween(topicBranch, placement.At)
		addFact(indexed, Fact{
			ID:              fmt.Sprintf("ev_%s_placement_%s_star_%d_%d", periodID(indexed.Key), SourceLayerID(placement.Source.Layer), placement.ID, placementIndex),
			Kind:            FactPlacement,
			Period:          indexed.Key,
			Layer:           placement.Source.Layer,
			Role:            role,
			Branch:          placement.At,
			Star:            placement.ID,
			StarClass:       placement.Class,
			RelationToTopic: relation,
			Strength:        relationStrength(relation),
		})
	}
}

func addTransformFacts(req SearchRequest, indexed *IndexedPeriod, view project.ChartView, topicBranch canon.Branch) {
	for placementIndex, placement := range view.Effective {
		for _, layer := range []canon.SourceLayer{canon.LayerNatal, canon.LayerMajorCycle, canon.LayerAnnual} {
			sourceStem, sourceBranch, ok := transformSource(req, view, layer, indexed.Key.Year)
			if !ok {
				continue
			}
			for transform := canon.TransformLoc; transform < canon.TransformCount; transform++ {
				if !placement.Transforms.Has(layer, transform) {
					continue
				}
				toRole := req.Chart.Seats[placement.At].Role
				fromRole := req.Chart.Seats[sourceBranch].Role
				relation := relationBetween(topicBranch, placement.At)
				addFact(indexed, Fact{
					ID:              fmt.Sprintf("ev_%s_transform_%s_%s_star_%d_%d", periodID(indexed.Key), SourceLayerID(layer), TransformID(transform), placement.ID, placementIndex),
					Kind:            FactTransform,
					Period:          indexed.Key,
					Layer:           layer,
					Role:            toRole,
					Branch:          placement.At,
					Star:            placement.ID,
					StarClass:       placement.Class,
					Transform:       transform,
					FromRole:        fromRole,
					FromBranch:      sourceBranch,
					ToRole:          toRole,
					ToBranch:        placement.At,
					RelationToTopic: relation,
					Strength:        relationStrength(relation),
					Polarity:        transformPolarity(transform),
				})
				_ = sourceStem
			}
		}
	}
}

func transformSource(req SearchRequest, view project.ChartView, layer canon.SourceLayer, year int) (canon.Stem, canon.Branch, bool) {
	switch layer {
	case canon.LayerNatal:
		return req.Chart.Subject.YearStem, req.Chart.Subject.YearBranch, true
	case canon.LayerMajorCycle:
		return view.Cycles.Major.Stem, view.Cycles.Major.Palace, true
	case canon.LayerAnnual:
		if year <= 0 {
			year = view.Time.Year
		}
		stem, branch := calendar.YearStemBranch(year)
		return stem, branch, true
	default:
		return 0, 0, false
	}
}
