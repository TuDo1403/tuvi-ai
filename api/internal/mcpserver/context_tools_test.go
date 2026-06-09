package mcpserver

import (
	"context"
	"encoding/json"
	"testing"
	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"

	"github.com/stretchr/testify/require"
)

func TestPatternMatchReturnsPrintableEvidenceRelations(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["limit"] = 20

	result, err := srv.CallTool(context.Background(), "pattern.match", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload PatternMatchPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.Matches)
	for _, match := range payload.Matches {
		require.Contains(t, []string{"support", "blockage", "modifier"}, match.Classification)
		require.NotEmpty(t, match.FocusRole)
		require.NotEmpty(t, match.RelationLens)
		require.NotEmpty(t, match.Evidence)
		for _, evidence := range match.SupportingEvidence {
			require.NotEmpty(t, evidence.Relation)
			require.NotContains(t, evidence.Relation, "\x00")
		}
	}
}

func TestPatternMatchExposesKnowledgeSearchMetadataForSpecialPatterns(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := defaultSolarBirthArgs()
	args["limit"] = 80

	result, err := srv.CallTool(context.Background(), "pattern.match", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload PatternMatchPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))

	var vcd PatternMatchDTO
	for _, match := range payload.Matches {
		if match.PatternID == "vcd_da_la_dac_dia_hop_hanh_voi_menh" {
			vcd = match
			break
		}
	}
	require.Equal(t, "vcd_da_la_dac_dia_hop_hanh_voi_menh", vcd.PatternID)
	require.True(t, vcd.RequiresKnowledgeSearch)
	require.Contains(t, vcd.SpecialTags, "phan_vi_ky_cach")
	require.NotEmpty(t, vcd.KnowledgeQueries)
	require.Contains(t, vcd.KnowledgeQueries, "sát tinh đắc địa độc thủ")
	require.Contains(t, vcd.KnowledgeQueries, "Kim phùng Không tắc minh")
	require.Contains(t, vcd.KnowledgeProfile.PositiveTerms, "sát tinh đắc địa độc thủ")
	require.Contains(t, vcd.KnowledgeProfile.BreakerTerms, "Không Kiếp Triệt")
	require.Contains(t, vcd.KnowledgeProfile.RequiredAnswers, "does_chart_qualify_for_good_side")
	require.NotEmpty(t, vcd.InterpretationRisk)
	require.Contains(t, vcd.Cautions, "Run knowledge.search before interpreting this pattern as good or bad.")
}

func TestPalaceContextIncludesPatternsWithEvidenceInSelectedPalace(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := defaultSolarBirthArgs()
	args["role"] = "fortune"
	args["include_phi_hoa"] = true
	args["time"] = map[string]any{"year": 2026}

	result, err := srv.CallTool(context.Background(), "palace_context.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		Selector struct {
			RoleID   string `json:"role_id"`
			BranchID string `json:"branch_id"`
		} `json:"selector"`
		Patterns []struct {
			PatternID    string `json:"pattern_id"`
			FocusBranch  string `json:"focus_branch"`
			RelationLens string `json:"relation_lens"`
		} `json:"patterns"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "fortune", payload.Selector.RoleID)
	require.Equal(t, "dau", payload.Selector.BranchID)

	assistPairs := map[string]bool{}
	for _, match := range payload.Patterns {
		if match.PatternID == "ta_phu_huu_bat" {
			assistPairs[match.PatternID] = true
			require.Contains(t, []string{"suu", "ti", "dau"}, match.FocusBranch)
			require.Equal(t, "triad", match.RelationLens)
		}
	}
	require.True(t, assistPairs["ta_phu_huu_bat"], "Tả Phù/Hữu Bật should be included because Hữu Bật is in Phúc Đức")
}

func TestPalaceContextDoesNotAttachFocusedThamHoaToSupportingPalace(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := defaultSolarBirthArgs()
	args["role"] = "property"
	args["include_phi_hoa"] = true
	args["time"] = map[string]any{"year": 2026}

	result, err := srv.CallTool(context.Background(), "palace_context.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		Selector struct {
			RoleID   string `json:"role_id"`
			BranchID string `json:"branch_id"`
		} `json:"selector"`
		Patterns []struct {
			PatternID string `json:"pattern_id"`
		} `json:"patterns"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "property", payload.Selector.RoleID)
	require.Equal(t, "tuat", payload.Selector.BranchID)
	for _, match := range payload.Patterns {
		require.NotEqual(t, "tham_hoa_tinh", match.PatternID)
		require.NotEqual(t, "tham_linh_tinh", match.PatternID)
	}
}

func TestPalaceContextDoesNotAttachVCDToNonEmptySpousePalace(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := defaultSolarBirthArgs()
	args["role"] = "spouse"
	args["include_phi_hoa"] = true
	args["time"] = map[string]any{"year": 2026}

	result, err := srv.CallTool(context.Background(), "palace_context.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		Selector struct {
			RoleID   string `json:"role_id"`
			BranchID string `json:"branch_id"`
		} `json:"selector"`
		Focus struct {
			Placements []struct {
				Name  string `json:"name"`
				Class string `json:"class"`
			} `json:"placements"`
		} `json:"focus"`
		Patterns []struct {
			PatternID string `json:"pattern_id"`
		} `json:"patterns"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "spouse", payload.Selector.RoleID)
	require.Equal(t, "ti", payload.Selector.BranchID)
	require.Contains(t, payload.Focus.Placements, struct {
		Name  string `json:"name"`
		Class string `json:"class"`
	}{Name: "Thiên lương", Class: "major"})
	for _, match := range payload.Patterns {
		require.NotContains(t, match.PatternID, "vcd")
	}
}

func TestPatternTouchesBranchRespectsFocusAnchorForAnQuangThienQuy(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(14, 3, 2000, 15, 30, true), conv)
	require.NoError(t, err)
	view, err := project.NatalView(nc, conv)
	require.NoError(t, err)
	matches := pattern.Detect(view)

	var match pattern.Match
	found := false
	for _, m := range matches {
		if m.ID == pattern.ID("an_quang_thien_quy") {
			match = m
			found = true
			break
		}
	}
	require.True(t, found)
	require.Len(t, match.Branches, 3)

	var nonFocusBranch canon.Branch
	foundNonFocusBranch := false
	for _, branch := range match.Branches {
		if branch != match.Focus {
			nonFocusBranch = branch
			foundNonFocusBranch = true
			break
		}
	}
	require.True(t, foundNonFocusBranch)
	require.False(t, patternTouchesBranch(match, nonFocusBranch))
}

func TestPalaceContextDoesNotShowAnQuangThienQuyForNonFocusRole(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(14, 3, 2000, 15, 30, true), conv)
	require.NoError(t, err)
	view, err := project.NatalView(nc, conv)
	require.NoError(t, err)
	matches := pattern.Detect(view)

	var match pattern.Match
	found := false
	for _, m := range matches {
		if m.ID == pattern.ID("an_quang_thien_quy") {
			match = m
			found = true
			break
		}
	}
	require.True(t, found)
	require.Greater(t, len(match.Branches), 1)

	srv := New(conv)
	for _, branch := range match.Branches {
		if branch == match.Focus {
			continue
		}

		hasRole := false
		var role canon.PalaceRole
		for r := canon.RoleSelf; r < canon.RoleCount; r++ {
			if view.Natal != nil && view.Natal.SeatOf(r) == branch {
				role = r
				hasRole = true
				break
			}
		}
		require.True(t, hasRole)

		args := defaultSolarBirthArgs()
		args["role"] = roleID(role)
		args["time"] = map[string]any{"year": 2026}
		args["include_phi_hoa"] = true

		result, err := srv.CallTool(context.Background(), "palace_context.get", args)
		require.NoError(t, err)
		require.False(t, result.IsError)

		var payload struct {
			Selector struct {
				RoleID   string `json:"role_id"`
				BranchID string `json:"branch_id"`
			} `json:"selector"`
			Patterns []struct {
				PatternID string `json:"pattern_id"`
			} `json:"patterns"`
		}
		require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
		require.Equal(t, roleID(role), payload.Selector.RoleID)
		require.Equal(t, branchID(branch), payload.Selector.BranchID)

		for _, match := range payload.Patterns {
			require.NotEqual(t, "an_quang_thien_quy", match.PatternID)
		}
	}
}

func TestPatternMatchDTODoesNotUseNonAnchorBranchesAsPalaceEvidence(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(14, 3, 2000, 15, 30, true), conv)
	require.NoError(t, err)
	view, err := project.Project(nc, project.TimeCoord{Year: 2026}, conv)
	require.NoError(t, err)
	dto, err := board.BuildView(nc, project.TimeCoord{Year: 2026}, conv)
	require.NoError(t, err)

	var match pattern.Match
	for _, m := range pattern.Detect(view) {
		if m.ID == pattern.ID("an_quang_thien_quy") {
			match = m
			break
		}
	}
	require.Equal(t, pattern.ID("an_quang_thien_quy"), match.ID)
	require.NotEmpty(t, match.Anchors)
	require.Greater(t, len(match.Branches), len(match.Anchors))

	got := New(conv).patternMatchDTO(dto, view, match, "general", "natal")
	anchorIDs := map[string]bool{}
	for _, branch := range match.Anchors {
		anchorIDs[branchID(branch)] = true
	}
	for _, evidence := range got.Evidence {
		if evidence.Kind != "palace" {
			continue
		}
		require.Truef(t, anchorIDs[evidence.BranchID], "non-anchor palace evidence %s in %+v", evidence.BranchID, got.Evidence)
	}
}

func TestOverviewGetReturnsWholeChartAnchors(t *testing.T) {
	srv := New(convention.CohocVNReference())

	result, err := srv.CallTool(context.Background(), "overview.get", birthArgs())
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		ID        string `json:"id"`
		RoleIndex map[string]struct {
			BranchID string `json:"branch_id"`
			Branch   string `json:"branch"`
		} `json:"role_index"`
		BodySeat struct {
			RoleID   string `json:"role_id"`
			Role     string `json:"role"`
			BranchID string `json:"branch_id"`
			Branch   string `json:"branch"`
		} `json:"body_seat"`
		CoreSets struct {
			MenhTaiQuanDi map[string]any `json:"menh_tai_quan_di"`
			Than          map[string]any `json:"than"`
			Fortune       map[string]any `json:"fortune"`
		} `json:"core_sets"`
		GlobalFlags map[string]any `json:"global_flags"`
		Evidence    []struct {
			EvidenceID string `json:"evidence_id"`
			Layer      string `json:"layer"`
			RoleID     string `json:"role_id"`
			BranchID   string `json:"branch_id"`
			Kind       string `json:"kind"`
		} `json:"evidence"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.ID)
	for _, roleID := range []string{"self", "wealth", "career", "travel", "fortune"} {
		require.NotEmpty(t, payload.RoleIndex[roleID].BranchID, roleID)
	}
	require.NotEmpty(t, payload.BodySeat.RoleID)
	require.NotEmpty(t, payload.CoreSets.MenhTaiQuanDi["self"])
	require.NotEmpty(t, payload.CoreSets.MenhTaiQuanDi["wealth"])
	require.NotEmpty(t, payload.CoreSets.MenhTaiQuanDi["career"])
	require.NotEmpty(t, payload.CoreSets.MenhTaiQuanDi["travel"])
	require.NotEmpty(t, payload.CoreSets.Than)
	require.NotEmpty(t, payload.CoreSets.Fortune)
	require.Contains(t, payload.GlobalFlags, "major_star_distribution")
	require.NotEmpty(t, payload.Evidence)
}

func TestPalaceContextGetReturnsRelationshipBundle(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["role"] = "career"
	args["include"] = map[string]any{
		"viewing_set": true,
		"flanking":    true,
		"harmony":     true,
		"markers":     true,
		"transforms":  true,
		"patterns":    true,
	}

	result, err := srv.CallTool(context.Background(), "palace_context.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		ID       string       `json:"id"`
		Selector PalaceRefDTO `json:"selector"`
		Focus    struct {
			Cell       board.CellDTO     `json:"cell"`
			Placements []board.StarDTO   `json:"placements"`
			Markers    []board.MarkerDTO `json:"markers"`
		} `json:"focus"`
		ViewingSet struct {
			Members []ViewingMemberDTO `json:"members"`
		} `json:"viewing_set"`
		Flanking             []ViewingMemberDTO            `json:"flanking"`
		Harmony              ViewingMemberDTO              `json:"harmony"`
		Transforms           map[string][]TransformLineDTO `json:"transforms"`
		PalaceStemTransforms TransformBundleDTO            `json:"palace_stem_transforms"`
		Patterns             []any                         `json:"patterns"`
		Evidence             []EvidenceDTO                 `json:"evidence"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.ID)
	require.Equal(t, "career", payload.Selector.RoleID)
	require.Equal(t, "Quan Lộc", payload.Selector.Role)
	require.Equal(t, payload.Selector.BranchID, branchID(canon.Branch(payload.Focus.Cell.BranchID)))
	require.NotEmpty(t, payload.Focus.Placements)
	require.Len(t, payload.ViewingSet.Members, 4)
	require.Equal(t, []string{"focus", "triad_forward", "triad_backward", "opposition"}, []string{
		payload.ViewingSet.Members[0].Relation,
		payload.ViewingSet.Members[1].Relation,
		payload.ViewingSet.Members[2].Relation,
		payload.ViewingSet.Members[3].Relation,
	})
	require.Len(t, payload.Flanking, 2)
	require.Equal(t, "left_flank", payload.Flanking[0].Relation)
	require.Equal(t, "right_flank", payload.Flanking[1].Relation)
	require.NotEmpty(t, payload.Harmony.BranchID)
	require.Contains(t, payload.Transforms, "incoming")
	require.Contains(t, payload.Transforms, "outgoing")
	require.Len(t, payload.Transforms["outgoing"], 4)
	require.Equal(t, "complete", payload.PalaceStemTransforms.Status)
	require.Equal(t, "board.phi_hoa", payload.PalaceStemTransforms.Source)
	require.Len(t, payload.PalaceStemTransforms.Lines, 4)
	for _, line := range payload.Transforms["outgoing"] {
		require.Equal(t, "palace_stem", line.SourceLayer)
		require.Equal(t, payload.Selector.BranchID, line.From.BranchID)
		require.NotEmpty(t, line.TransformID)
		require.NotEmpty(t, line.Star)
		require.NotEmpty(t, line.To.BranchID)
	}
	require.NotNil(t, payload.Patterns)
	require.NotEmpty(t, payload.Evidence)
}
