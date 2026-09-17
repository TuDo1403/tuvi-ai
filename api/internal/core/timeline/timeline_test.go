package timeline

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
)

func TestNormalizeRangeResolvesAgeBoundsToInclusiveYears(t *testing.T) {
	nc, _ := testNatalChart(t)

	got, err := NormalizeRange(nc, Range{Mode: RangeAge, FromAge: 30, ToAge: 32}, 2026)
	require.NoError(t, err)

	require.Equal(t, RangeAge, got.Mode)
	require.Equal(t, 30, got.FromAge)
	require.Equal(t, 32, got.ToAge)
	require.Equal(t, nc.Subject.Year+29, got.FromYear)
	require.Equal(t, nc.Subject.Year+31, got.ToYear)
}

func TestSearchFindsAnnualTransformWithEvidence(t *testing.T) {
	nc, conv := testNatalChart(t)
	hit := firstAnnualTransformHit(t, nc, conv, canon.TransformKy, 2020, 2045)

	result, err := Search(SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeYear, FromYear: hit.year, ToYear: hit.year},
		Grain:      GrainYear,
		Topic:      Topic{Role: hit.role},
		Query: Query{
			Must: []Criterion{{
				ID:          "annual_ky_to_topic",
				Kind:        CriterionTransform,
				SourceLayer: canon.LayerAnnual,
				Transform:   canon.TransformKy,
				To:          Selector{Role: hit.role, Relations: []Relation{RelationFocus}},
				Weight:      50,
			}},
		},
		Return: ReturnOptions{Limit: 5, IncludeEvidence: true, IncludeScores: true},
	})
	require.NoError(t, err)
	require.Len(t, result.Matches, 1)

	match := result.Matches[0]
	require.Equal(t, hit.year, match.Period.Year)
	require.Equal(t, 50, match.Score)
	require.Equal(t, "annual_ky_to_topic", match.Criteria[0].CriterionID)
	require.Equal(t, CriterionMatched, match.Criteria[0].Status)
	require.NotEmpty(t, match.Criteria[0].EvidenceIDs)
	require.NotEmpty(t, match.Evidence)
	require.Equal(t, FactTransform, match.Evidence[0].Kind)
	require.Equal(t, canon.LayerAnnual, match.Evidence[0].Layer)
	require.Equal(t, canon.TransformKy, match.Evidence[0].Transform)
	require.Equal(t, hit.role, match.Evidence[0].ToRole)
	require.Equal(t, hit.branch, match.Evidence[0].ToBranch)
	require.Equal(t, RelationFocus, match.Evidence[0].RelationToTopic)
}

func TestSearchMustNotExcludesMatchingPeriods(t *testing.T) {
	nc, conv := testNatalChart(t)
	hit := firstAnnualTransformHit(t, nc, conv, canon.TransformKy, 2020, 2045)

	result, err := Search(SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeYear, FromYear: hit.year, ToYear: hit.year},
		Grain:      GrainYear,
		Topic:      Topic{Role: hit.role},
		Query: Query{
			Should: []Criterion{{
				ID:     "any_major_cycle",
				Kind:   CriterionCycle,
				Cycle:  CycleMajor,
				Where:  Selector{Role: hit.role, Relations: []Relation{RelationAny}},
				Weight: 1,
			}},
			MustNot: []Criterion{{
				ID:          "exclude_annual_ky_to_topic",
				Kind:        CriterionTransform,
				SourceLayer: canon.LayerAnnual,
				Transform:   canon.TransformKy,
				To:          Selector{Role: hit.role, Relations: []Relation{RelationFocus}},
				Weight:      50,
			}},
			MinimumShouldMatch: 1,
		},
		Return: ReturnOptions{Limit: 5},
	})
	require.NoError(t, err)
	require.Empty(t, result.Matches)
}

func TestSearchMinimumShouldMatchRequiresEnoughShouldCriteria(t *testing.T) {
	nc, conv := testNatalChart(t)
	hit := firstAnnualTransformHit(t, nc, conv, canon.TransformKy, 2020, 2045)

	result, err := Search(SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeYear, FromYear: hit.year, ToYear: hit.year},
		Grain:      GrainYear,
		Topic:      Topic{Role: hit.role},
		Query: Query{
			Should: []Criterion{
				{
					ID:          "annual_ky_to_topic",
					Kind:        CriterionTransform,
					SourceLayer: canon.LayerAnnual,
					Transform:   canon.TransformKy,
					To:          Selector{Role: hit.role, Relations: []Relation{RelationFocus}},
					Weight:      50,
				},
				{
					ID:     "annual_tuvi_to_topic",
					Kind:   CriterionPlacement,
					Layer:  canon.LayerAnnual,
					Star:   canon.StarTuVi,
					Where:  Selector{Role: hit.role, Relations: []Relation{RelationFocus}},
					Weight: 10,
				},
			},
			MinimumShouldMatch: 2,
		},
		Return: ReturnOptions{Limit: 5},
	})
	require.NoError(t, err)
	require.Empty(t, result.Matches)
}

func TestSearchMajorCycleGrainReturnsOneMatchPerOverlappingCycle(t *testing.T) {
	nc, conv := testNatalChart(t)

	result, err := Search(SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeAge, FromAge: 15, ToAge: 44},
		Grain:      GrainMajorCycle,
		Topic:      Topic{Role: canon.RoleCareer},
		Query: Query{
			Should: []Criterion{{
				ID:     "any_major_cycle",
				Kind:   CriterionCycle,
				Cycle:  CycleMajor,
				Where:  Selector{Role: canon.RoleCareer, Relations: []Relation{RelationAny}},
				Weight: 5,
			}},
			MinimumShouldMatch: 1,
		},
		Return: ReturnOptions{Limit: 20},
	})
	require.NoError(t, err)

	require.Equal(t, expectedMajorCycleCount(nc, 15, 44), len(result.Matches))
	for _, match := range result.Matches {
		require.Equal(t, GrainMajorCycle, match.Period.Kind)
		require.GreaterOrEqual(t, match.Period.MajorFromAge, 1)
		require.Equal(t, match.Period.MajorFromAge+9, match.Period.MajorToAge)
		require.NotEmpty(t, match.Evidence)
		require.Equal(t, FactCycle, match.Evidence[0].Kind)
	}
}

func TestSearchLowerGrainsIncludeMonthlyAndDailyCycles(t *testing.T) {
	nc, conv := testNatalChart(t)

	monthResult, err := Search(SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeYear, FromYear: 2026, ToYear: 2026, FromMonth: 4, ToMonth: 4},
		Grain:      GrainMonth,
		Topic:      Topic{Role: canon.RoleCareer},
		Query: Query{Should: []Criterion{{
			ID:     "monthly_cycle_anywhere",
			Kind:   CriterionCycle,
			Cycle:  CycleMonthly,
			Where:  Selector{Relations: []Relation{RelationAny}},
			Weight: 5,
		}}, MinimumShouldMatch: 1},
		Return: ReturnOptions{Limit: 5, IncludeEvidence: true},
	})
	require.NoError(t, err)
	require.Len(t, monthResult.Matches, 1)
	require.Equal(t, GrainMonth, monthResult.Matches[0].Period.Kind)
	require.Equal(t, 2026, monthResult.Matches[0].Period.Year)
	require.Equal(t, 4, monthResult.Matches[0].Period.Month)
	require.Equal(t, CycleMonthly, monthResult.Matches[0].Evidence[0].Cycle)

	dayResult, err := Search(SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeYear, FromYear: 2026, ToYear: 2026, FromMonth: 4, ToMonth: 4, FromDay: 10, ToDay: 10},
		Grain:      GrainDay,
		Topic:      Topic{Role: canon.RoleCareer},
		Query: Query{Should: []Criterion{{
			ID:     "daily_cycle_anywhere",
			Kind:   CriterionCycle,
			Cycle:  CycleDaily,
			Where:  Selector{Relations: []Relation{RelationAny}},
			Weight: 5,
		}}, MinimumShouldMatch: 1},
		Return: ReturnOptions{Limit: 5, IncludeEvidence: true},
	})
	require.NoError(t, err)
	require.Len(t, dayResult.Matches, 1)
	require.Equal(t, GrainDay, dayResult.Matches[0].Period.Kind)
	require.Equal(t, 2026, dayResult.Matches[0].Period.Year)
	require.Equal(t, 4, dayResult.Matches[0].Period.Month)
	require.Equal(t, 10, dayResult.Matches[0].Period.Day)
	require.Equal(t, CycleDaily, dayResult.Matches[0].Evidence[0].Cycle)
}

func TestSearchRejectsUnsupportedGrainAndInvalidRange(t *testing.T) {
	nc, conv := testNatalChart(t)

	_, err := Search(SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeAge, FromAge: 30, ToAge: 20},
		Grain:      GrainYear,
	})
	require.ErrorContains(t, err, "from_age")

	_, err = Search(SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeAge, FromAge: 20, ToAge: 30},
		Grain:      Grain("minute"),
	})
	require.ErrorContains(t, err, "unsupported grain")
}

type transformHit struct {
	year   int
	role   canon.PalaceRole
	branch canon.Branch
}

func testNatalChart(t *testing.T) (*chart.NatalChart, convention.Convention) {
	t.Helper()
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(15, 8, 1990, 12, 0, true), conv)
	require.NoError(t, err)
	return nc, conv
}

func firstAnnualTransformHit(t *testing.T, nc *chart.NatalChart, conv convention.Convention, transform canon.Transform, fromYear, toYear int) transformHit {
	t.Helper()
	for year := fromYear; year <= toYear; year++ {
		view, err := project.Project(nc, project.TimeCoord{Year: year}, conv)
		require.NoError(t, err)
		for _, placement := range view.Effective {
			if placement.Transforms.Has(canon.LayerAnnual, transform) {
				return transformHit{
					year:   year,
					role:   nc.Seats[placement.At].Role,
					branch: placement.At,
				}
			}
		}
	}
	require.Failf(t, "missing annual transform hit", "transform %d between %d and %d", transform, fromYear, toYear)
	return transformHit{}
}

func expectedMajorCycleCount(nc *chart.NatalChart, fromAge, toAge int) int {
	count := 0
	for _, seat := range nc.Seats {
		start := int(seat.MajorStartAge)
		end := start + 9
		if start <= toAge && end >= fromAge {
			count++
		}
	}
	return count
}
