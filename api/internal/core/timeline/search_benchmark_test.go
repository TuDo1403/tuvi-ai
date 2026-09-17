package timeline

import (
	"testing"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
)

func BenchmarkTimelineSearchAnnualTransform(b *testing.B) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(15, 8, 1990, 12, 0, true), conv)
	if err != nil {
		b.Fatal(err)
	}
	req := SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeYear, FromYear: 2020, ToYear: 2045},
		Grain:      GrainYear,
		Topic:      Topic{Role: canon.RoleCareer},
		Query: Query{
			Should: []Criterion{
				{
					ID:          "annual_ky_to_career",
					Kind:        CriterionTransform,
					SourceLayer: canon.LayerAnnual,
					Transform:   canon.TransformKy,
					To:          Selector{Role: canon.RoleCareer, Relations: []Relation{RelationFocus, RelationTriad, RelationOpposition}},
					Weight:      50,
				},
				{
					ID:     "annual_tuvi_near_career",
					Kind:   CriterionPlacement,
					Layer:  canon.LayerAnnual,
					Star:   canon.StarTuVi,
					Where:  Selector{Role: canon.RoleCareer, Relations: []Relation{RelationAny}},
					Weight: 10,
				},
			},
			MinimumShouldMatch: 1,
		},
		Return: ReturnOptions{Limit: 10, IncludeEvidence: true, IncludeScores: true},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := Search(req)
		if err != nil {
			b.Fatal(err)
		}
		if len(result.Matches) == 0 {
			b.Fatal("expected timeline matches")
		}
	}
}

func BenchmarkTimelineSearchDailyCycleWindow(b *testing.B) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(15, 8, 1990, 12, 0, true), conv)
	if err != nil {
		b.Fatal(err)
	}
	req := SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range:      Range{Mode: RangeYear, FromYear: 2026, ToYear: 2026, FromMonth: 1, ToMonth: 12},
		Grain:      GrainDay,
		Topic:      Topic{Role: canon.RoleCareer},
		Query: Query{Should: []Criterion{{
			ID:     "daily_cycle_anywhere",
			Kind:   CriterionCycle,
			Cycle:  CycleDaily,
			Where:  Selector{Relations: []Relation{RelationAny}},
			Weight: 1,
		}}, MinimumShouldMatch: 1},
		Return: ReturnOptions{Limit: 50, IncludeEvidence: true},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := Search(req)
		if err != nil {
			b.Fatal(err)
		}
		if len(result.Matches) == 0 {
			b.Fatal("expected timeline matches")
		}
	}
}
