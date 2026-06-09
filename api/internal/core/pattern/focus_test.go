package pattern

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
	"tuvi/internal/core/resolve"
)

func TestDetectWithDefinitionsByFocusReportsFocusPalace(t *testing.T) {
	view := project.ChartView{Effective: []resolve.ResolvedPlacement{
		{
			Placement: chart.Placement{
				ID:     canon.StarTaPhu,
				At:     canon.BranchTy,
				Source: chart.SourceRef{Layer: canon.LayerNatal},
			},
		},
		{
			Placement: chart.Placement{
				ID:     canon.StarHuuBat,
				At:     canon.BranchNgo,
				Source: chart.SourceRef{Layer: canon.LayerNatal},
			},
		},
	}}

	matches := DetectWithDefinitionsByFocus(view, []Definition{
		{
			ID:        ID("opposition_pair"),
			Name:      "Opposition Pair",
			Required:  []canon.StarID{canon.StarTaPhu, canon.StarHuuBat},
			Relations: []RelationMode{RelationOpposition},
			Scope:     ScopeNatal,
		},
	})

	require.Len(t, matches, 2)
	require.ElementsMatch(t, []canon.Branch{canon.BranchTy, canon.BranchNgo}, []canon.Branch{matches[0].Focus, matches[1].Focus})
	for _, fm := range matches {
		require.Equal(t, ID("opposition_pair"), fm.Match.ID)
		require.ElementsMatch(t, []canon.Branch{canon.BranchTy, canon.BranchNgo}, fm.Match.Branches)
	}
}

func TestDetectWithDefinitionsByFocusExplainsMatchedRequirements(t *testing.T) {
	view := project.ChartView{Effective: []resolve.ResolvedPlacement{
		{
			Placement: chart.Placement{
				ID:     canon.StarTaPhu,
				At:     canon.BranchTy,
				Source: chart.SourceRef{Layer: canon.LayerNatal},
			},
		},
		{
			Placement: chart.Placement{
				ID:     canon.StarHuuBat,
				At:     canon.BranchNgo,
				Source: chart.SourceRef{Layer: canon.LayerNatal},
			},
		},
	}}

	matches := DetectWithDefinitionsByFocus(view, []Definition{
		{
			ID:        ID("opposition_pair"),
			Name:      "Opposition Pair",
			Required:  []canon.StarID{canon.StarTaPhu, canon.StarHuuBat},
			Relations: []RelationMode{RelationOpposition},
			Scope:     ScopeNatal,
		},
	})

	require.NotEmpty(t, matches)
	require.Equal(t, RelationOpposition, matches[0].Match.Relation)
	require.Equal(t, matches[0].Focus, matches[0].Match.Focus)
	require.Len(t, matches[0].Match.Explanation, 2)
	require.Equal(t, RequirementStar, matches[0].Match.Explanation[0].Kind)
	require.Equal(t, canon.StarTaPhu, matches[0].Match.Explanation[0].Star)
	require.Contains(t, matches[0].Match.Explanation[0].Branches, canon.BranchTy)
	require.NotEmpty(t, matches[0].Match.Explanation[0].Placements)
}

func TestDetectWithDefinitionsMatchesTransformRequirements(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarVanXuong, canon.BranchTy, canon.StarAssist, canon.BrightnessNone, canon.TransformBits(0).Set(canon.LayerNatal, canon.TransformKy)),
	}, nil)

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("transform_requirement"),
			Name:      "Transform Requirement",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				StarRequirement(canon.StarVanXuong),
				TransformRequirement(canon.TransformKy),
			},
		},
	})

	match := requirePattern(t, matches, ID("transform_requirement"))
	require.ElementsMatch(t, []canon.Branch{canon.BranchTy}, match.Branches)
	require.ElementsMatch(t, []canon.StarID{canon.StarVanXuong}, match.Stars)
	require.Len(t, match.Placements, 1)
}

func TestDetectWithDefinitionsMatchesMarkerRequirements(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarTuVi, canon.BranchTy, canon.StarMajor, canon.BrightnessMieu, 0),
	}, []chart.MarkerSpan{
		{Kind: canon.MarkerTriet, Seats: [2]canon.Branch{canon.BranchTy, canon.BranchSuu}, Source: chart.SourceRef{Layer: canon.LayerNatal}},
	})

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("marker_requirement"),
			Name:      "Marker Requirement",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				StarRequirement(canon.StarTuVi),
				MarkerRequirement(canon.MarkerTriet),
			},
		},
	})

	match := requirePattern(t, matches, ID("marker_requirement"))
	require.ElementsMatch(t, []canon.Branch{canon.BranchTy}, match.Branches)
}

func TestDetectWithDefinitionsMatchesEmptyMajorPalaceAndExaltedSelfElement(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarDiaKhong, canon.BranchTy, canon.StarMalefic, canon.BrightnessDac, 0),
	}, nil)
	view.Natal.Subject.YearStem = canon.StemBinh
	view.Natal.Subject.YearBranch = canon.BranchDan
	view.Natal.Seats[canon.BranchTy].Element = canon.ElementMetal
	view.Natal.RoleAt[canon.RoleSelf] = canon.BranchTy

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("vcd_exalted_self_element"),
			Name:      "VCD Exalted Self Element",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				EmptyMajorPalaceRequirement(),
				StarRequirement(canon.StarDiaKhong),
				ExaltedSelfElementRequirement(canon.StarDiaKhong),
			},
		},
	})

	requirePattern(t, matches, ID("vcd_exalted_self_element"))
}

func TestDetectWithDefinitionsMatchesDaLaAgainstBirthYearElement(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarDaLa, canon.BranchTy, canon.StarMalefic, canon.BrightnessDac, 0),
	}, nil)
	view.Natal.Subject.YearStem = canon.StemGiap
	view.Natal.Subject.YearBranch = canon.BranchTy
	view.Natal.Seats[canon.BranchTy].Element = canon.ElementFire
	view.Natal.RoleAt[canon.RoleSelf] = canon.BranchTy

	matches := DetectWithDefinitions(view, DefaultDefinitions())

	match := requirePattern(t, matches, ID("vcd_da_la_dac_dia_hop_hanh_voi_menh"))
	require.Equal(t, canon.BranchTy, match.Focus)
	require.ElementsMatch(t, []canon.StarID{canon.StarDaLa}, match.Stars)
}

func TestDetectWithDefinitionsRejectsEmptyMajorPalaceWhenMajorStarPresent(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarDiaKhong, canon.BranchTy, canon.StarMalefic, canon.BrightnessDac, 0),
		syntheticPlacement(canon.StarTuVi, canon.BranchTy, canon.StarMajor, canon.BrightnessMieu, 0),
	}, nil)
	view.Natal.Subject.YearStem = canon.StemBinh
	view.Natal.Subject.YearBranch = canon.BranchDan
	view.Natal.Seats[canon.BranchTy].Element = canon.ElementFire
	view.Natal.RoleAt[canon.RoleSelf] = canon.BranchTy

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("vcd_rejected"),
			Name:      "VCD Rejected",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				EmptyMajorPalaceRequirement(),
				StarRequirement(canon.StarDiaKhong),
				ExaltedSelfElementRequirement(canon.StarDiaKhong),
			},
		},
	})

	require.Empty(t, matches)
}

func TestDetectWithDefinitionsMatchesLifeStageRequirements(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarThienMa, canon.BranchTy, canon.StarAssist, canon.BrightnessNone, 0),
	}, nil)
	view.Natal.Seats[canon.BranchTy].LifeStage = canon.LifeOffice

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("life_stage_requirement"),
			Name:      "Life Stage Requirement",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				StarRequirement(canon.StarThienMa),
				LifeStageRequirement(canon.LifeOffice),
			},
		},
	})

	requirePattern(t, matches, ID("life_stage_requirement"))
}

func TestDetectWithDefinitionsUsesProvidedRegistry(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	require.NoError(t, err)
	view, err := project.Project(nc, project.TimeCoord{Year: 2026}, conv)
	require.NoError(t, err)

	customID := ID("custom_spt")
	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:       customID,
			Name:     "Custom SPT",
			Required: []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang},
			Relation: RelationTriad,
			Scope:    ScopeNatal,
		},
	})

	match := requirePattern(t, matches, customID)
	require.Equal(t, "Custom SPT", match.Name)
	require.ElementsMatch(t, []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang}, match.Stars)
}
