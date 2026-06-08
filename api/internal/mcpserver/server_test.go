package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func TestToolsListIncludesChartSurface(t *testing.T) {
	srv := New(convention.CohocVNReference())

	tools := srv.Tools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}

	require.Contains(t, names, "chart.get")
	require.Contains(t, names, "palace.get")
	require.Contains(t, names, "viewing_set.get")
	require.Contains(t, names, "relations.get")
}

func TestToolsExposeStrictInputSchemas(t *testing.T) {
	srv := New(convention.CohocVNReference())
	toolsByName := make(map[string]Tool)
	for _, tool := range srv.Tools() {
		toolsByName[tool.Name] = tool
		require.Equal(t, "object", tool.InputSchema["type"], tool.Name)
		for _, keyword := range []string{"oneOf", "anyOf", "allOf", "enum", "not"} {
			require.NotContains(t, tool.InputSchema, keyword, tool.Name)
		}
	}

	chartSchema := toolsByName["chart.get"].InputSchema
	chartProps := chartSchema["properties"].(map[string]any)
	require.Contains(t, chartProps, "chart_id")
	require.Contains(t, chartProps, "leap_month")
	require.Contains(t, chartProps, "birth_date_solar")

	timelineSchema := toolsByName["timeline.search"].InputSchema
	timelineProps := timelineSchema["properties"].(map[string]any)
	require.Contains(t, timelineProps, "range")
	require.Contains(t, timelineProps, "grain")
	require.ElementsMatch(t, []string{"major_cycle", "year", "month", "day", "hour"}, timelineProps["grain"].(map[string]any)["enum"])
	require.Contains(t, timelineProps, "topic")
	require.Contains(t, timelineProps, "query")
	require.Contains(t, timelineProps, "return")
	require.Contains(t, toolsByName, "calendar.resolve")

	canonicalRoles := []string{"self", "siblings", "spouse", "children", "wealth", "health", "travel", "friends", "career", "property", "fortune", "parents"}
	canonicalBranches := []string{"ty", "suu", "dan", "mao", "thin", "ti", "ngo", "mui", "than", "dau", "tuat", "hoi"}

	for _, name := range []string{"palace.get", "viewing_set.get", "relations.get"} {
		props := toolsByName[name].InputSchema["properties"].(map[string]any)
		require.ElementsMatch(t, canonicalRoles, props["role"].(map[string]any)["enum"], name)
		require.ElementsMatch(t, canonicalBranches, props["branch"].(map[string]any)["enum"], name)
		require.Contains(t, props, "time", name)
	}
}

func TestCallChartGetReturnsBoardDTO(t *testing.T) {
	srv := New(convention.CohocVNReference())

	result, err := srv.CallTool(context.Background(), "chart.get", birthArgs())
	require.NoError(t, err)
	require.False(t, result.IsError)
	require.Len(t, result.Content, 1)

	var payload ChartPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.ID)
	require.Equal(t, payload.ID, payload.Board.Center.BuildHash)
	require.Equal(t, "Canh", payload.Board.Center.YearStem)
	require.Equal(t, "Ngọ", payload.Board.Center.YearBranch)
}

func TestChartGetBuildHashCanBeReusedAsChartID(t *testing.T) {
	srv := New(convention.CohocVNReference())

	chartResult, err := srv.CallTool(context.Background(), "chart.get", birthArgs())
	require.NoError(t, err)
	require.False(t, chartResult.IsError)

	var chartPayload ChartPayload
	require.NoError(t, json.Unmarshal([]byte(chartResult.Content[0].Text), &chartPayload))
	require.NotEmpty(t, chartPayload.ID)

	palaceResult, err := srv.CallTool(context.Background(), "palace.get", map[string]any{
		"chart_id": chartPayload.ID,
		"role":     "career",
	})
	require.NoError(t, err)
	require.False(t, palaceResult.IsError)

	var palacePayload PalacePayload
	require.NoError(t, json.Unmarshal([]byte(palaceResult.Content[0].Text), &palacePayload))
	require.Equal(t, chartPayload.ID, palacePayload.ID)
	require.Equal(t, "Quan Lộc", palacePayload.Role)
}

func TestCallPalaceGetReturnsRequestedRoleCell(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["role"] = "Mệnh"

	result, err := srv.CallTool(context.Background(), "palace.get", args)
	require.NoError(t, err)

	var payload PalacePayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "Mệnh", payload.Cell.Role)
	require.Equal(t, "Sửu", payload.Cell.Branch)
	require.NotEmpty(t, payload.Cell.Stars)
}

func TestPalaceGetRequiresSelectorAndSupportsBranch(t *testing.T) {
	srv := New(convention.CohocVNReference())

	missingSelector, err := srv.CallTool(context.Background(), "palace.get", birthArgs())
	require.NoError(t, err)
	require.True(t, missingSelector.IsError)
	require.Contains(t, missingSelector.Content[0].Text, "role or branch is required")

	args := birthArgs()
	args["branch"] = "ngo"
	result, err := srv.CallTool(context.Background(), "palace.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload PalacePayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "ngo", payload.BranchID)
	require.Equal(t, "Ngọ", payload.Branch)
}

func TestRelationsGetReturnsCanonicalBranchRefs(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["role"] = "spouse"

	result, err := srv.CallTool(context.Background(), "relations.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload RelationsPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.BranchID)
	require.NotEmpty(t, payload.Branch)
	require.NotEmpty(t, payload.Opposition.BranchID)
	require.NotEmpty(t, payload.Opposition.Branch)
	require.Len(t, payload.Triad, 3)
	for _, branch := range payload.Triad {
		require.NotEmpty(t, branch.BranchID)
		require.NotEmpty(t, branch.Branch)
	}
	require.NotEmpty(t, payload.Harmony.BranchID)
	require.Len(t, payload.Flanking, 2)
}

func TestViewingSetGetReturnsRelationLabeledMembers(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["role"] = "self"

	result, err := srv.CallTool(context.Background(), "viewing_set.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload ViewingSetPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "self", payload.RoleID)
	require.Equal(t, "Mệnh", payload.Role)
	require.Len(t, payload.Members, 4)
	require.Equal(t, []string{"focus", "triad_forward", "triad_backward", "opposition"}, []string{
		payload.Members[0].Relation,
		payload.Members[1].Relation,
		payload.Members[2].Relation,
		payload.Members[3].Relation,
	})
	for _, member := range payload.Members {
		require.NotEmpty(t, member.RoleID)
		require.NotEmpty(t, member.Role)
		require.NotEmpty(t, member.BranchID)
		require.NotEmpty(t, member.Branch)
		require.NotEmpty(t, member.Cell.BranchID)
	}
}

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

func TestTimeLayersGetReturnsCycleStack(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["time"] = map[string]any{"year": 2026, "month": 4}

	result, err := srv.CallTool(context.Background(), "time_layers.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		ID   string `json:"id"`
		Time struct {
			Year      int `json:"year"`
			Age       int `json:"age"`
			LunarYear struct {
				Stem     string `json:"stem"`
				Branch   string `json:"branch"`
				StemID   string `json:"stem_id"`
				BranchID string `json:"branch_id"`
			} `json:"lunar_year"`
		} `json:"time"`
		MajorCycle struct {
			Kind     string                 `json:"kind"`
			AgeRange struct{ From, To int } `json:"age_range"`
			RoleID   string                 `json:"role_id"`
			BranchID string                 `json:"branch_id"`
			Cell     board.CellDTO          `json:"cell"`
		} `json:"major_cycle"`
		Annual struct {
			Kind     string `json:"kind"`
			YearMenh struct {
				RoleID   string        `json:"role_id"`
				BranchID string        `json:"branch_id"`
				Cell     board.CellDTO `json:"cell"`
			} `json:"year_menh"`
			ThaiTue struct {
				BranchID string        `json:"branch_id"`
				Cell     board.CellDTO `json:"cell"`
			} `json:"thai_tue"`
			FlowingStarsSummary []any `json:"flowing_stars_summary"`
		} `json:"annual"`
		Minor struct {
			Kind     string        `json:"kind"`
			RoleID   string        `json:"role_id"`
			BranchID string        `json:"branch_id"`
			Cell     board.CellDTO `json:"cell"`
		} `json:"minor"`
		Monthly struct {
			Kind     string `json:"kind"`
			RoleID   string `json:"role_id"`
			BranchID string `json:"branch_id"`
		} `json:"monthly"`
		Evidence []EvidenceDTO `json:"evidence"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.ID)
	require.Equal(t, 2026, payload.Time.Year)
	require.Equal(t, 37, payload.Time.Age)
	require.NotEmpty(t, payload.Time.LunarYear.StemID)
	require.NotEmpty(t, payload.Time.LunarYear.BranchID)
	require.Equal(t, "dai_van", payload.MajorCycle.Kind)
	require.GreaterOrEqual(t, payload.MajorCycle.AgeRange.From, 1)
	require.NotEmpty(t, payload.MajorCycle.RoleID)
	require.Equal(t, "luu_nien", payload.Annual.Kind)
	require.NotEmpty(t, payload.Annual.YearMenh.BranchID)
	require.NotEmpty(t, payload.Annual.ThaiTue.BranchID)
	require.NotNil(t, payload.Annual.FlowingStarsSummary)
	require.Equal(t, "tieu_han", payload.Minor.Kind)
	require.NotEmpty(t, payload.Minor.RoleID)
	require.Equal(t, "nguyet_han", payload.Monthly.Kind)
	require.NotEmpty(t, payload.Monthly.RoleID)
	require.NotEmpty(t, payload.Evidence)
}

func TestCalendarResolveConvertsSolarDateToProjectionTime(t *testing.T) {
	srv := New(convention.CohocVNReference())

	result, err := srv.CallTool(context.Background(), "calendar.resolve", map[string]any{
		"mode":       "solar",
		"timezone":   "Asia/Ho_Chi_Minh",
		"year":       2000,
		"month":      3,
		"day":        14,
		"hour":       15,
		"minute":     30,
		"leap_month": false,
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload CalendarResolvePayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	expected := calendar.SolarToLunar(14, 3, 2000)
	require.Equal(t, 2000, payload.Solar.Year)
	require.Equal(t, 3, payload.Solar.Month)
	require.Equal(t, 14, payload.Solar.Day)
	require.Equal(t, expected.Year, payload.Lunar.Year)
	require.Equal(t, expected.Month, payload.Lunar.Month)
	require.Equal(t, expected.Day, payload.Lunar.Day)
	require.Equal(t, "engine_coord", payload.ProjectionTime.Calendar)
	require.Equal(t, expected.Year, payload.ProjectionTime.Year)
	require.Equal(t, expected.Month, payload.ProjectionTime.Month)
	require.Equal(t, expected.Day, payload.ProjectionTime.Day)
	require.Equal(t, 15, payload.ProjectionTime.Hour)
	require.Equal(t, "day", payload.Granularity)
	require.NotEmpty(t, payload.CanChi.YearStemID)
}

func TestCalendarResolveThisMonthOmitsDailyProjection(t *testing.T) {
	srv := New(convention.CohocVNReference())

	result, err := srv.CallTool(context.Background(), "calendar.resolve", map[string]any{
		"mode":     "relative",
		"relative": "this month",
		"timezone": "Asia/Ho_Chi_Minh",
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload CalendarResolvePayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "month", payload.Granularity)
	require.Equal(t, "engine_coord", payload.ProjectionTime.Calendar)
	require.Greater(t, payload.ProjectionTime.Year, 0)
	require.Greater(t, payload.ProjectionTime.Month, 0)
	require.Zero(t, payload.ProjectionTime.Day)
	require.Zero(t, payload.ProjectionTime.Hour)
	require.Zero(t, payload.ProjectionTime.Minute)
	require.Greater(t, payload.Lunar.Day, 0)
}

func TestTimelineSearchReturnsRankedTransformEvidence(t *testing.T) {
	srv := New(convention.CohocVNReference())
	hit := firstMCPAnnualTransformHit(t, canon.TransformKy, 2020, 2045)
	args := birthArgs()
	args["range"] = map[string]any{"mode": "year", "from_year": hit.year, "to_year": hit.year}
	args["grain"] = "year"
	args["topic"] = map[string]any{"role": roleID(hit.role)}
	args["query"] = map[string]any{
		"must": []any{
			map[string]any{
				"id":           "annual_ky_to_topic",
				"kind":         "transform",
				"source_layer": "annual",
				"transform_id": "ky",
				"to": map[string]any{
					"scope":     map[string]any{"role": roleID(hit.role)},
					"relations": []any{"focus"},
				},
				"weight": 50,
			},
		},
	}
	args["return"] = map[string]any{"limit": 5, "include_evidence": true, "include_scores": true}

	result, err := srv.CallTool(context.Background(), "timeline.search", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		ID    string `json:"id"`
		Grain string `json:"grain"`
		Range struct {
			Mode     string `json:"mode"`
			FromYear int    `json:"from_year"`
			ToYear   int    `json:"to_year"`
		} `json:"range"`
		Topic struct {
			RoleID   string `json:"role_id"`
			BranchID string `json:"branch_id"`
		} `json:"topic"`
		Matches []struct {
			MatchID string `json:"match_id"`
			Period  struct {
				Kind  string `json:"kind"`
				Year  int    `json:"year"`
				Age   int    `json:"age"`
				Major struct {
					FromAge  int    `json:"from_age"`
					ToAge    int    `json:"to_age"`
					RoleID   string `json:"role_id"`
					BranchID string `json:"branch_id"`
				} `json:"major_cycle"`
			} `json:"period"`
			Score    int `json:"score"`
			Criteria []struct {
				CriterionID string   `json:"criterion_id"`
				Status      string   `json:"status"`
				Score       int      `json:"score"`
				EvidenceIDs []string `json:"evidence_ids"`
			} `json:"criteria"`
			Evidence []struct {
				EvidenceID  string `json:"evidence_id"`
				Kind        string `json:"kind"`
				Layer       string `json:"layer"`
				StarID      string `json:"star_id"`
				TransformID string `json:"transform_id"`
				To          struct {
					RoleID   string `json:"role_id"`
					BranchID string `json:"branch_id"`
				} `json:"to"`
				RelationToTopic string `json:"relation_to_topic"`
			} `json:"evidence"`
		} `json:"matches"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.ID)
	require.Equal(t, "year", payload.Grain)
	require.Equal(t, "year", payload.Range.Mode)
	require.Equal(t, hit.year, payload.Range.FromYear)
	require.Equal(t, hit.year, payload.Range.ToYear)
	require.Equal(t, roleID(hit.role), payload.Topic.RoleID)
	require.Len(t, payload.Matches, 1)
	require.Equal(t, hit.year, payload.Matches[0].Period.Year)
	require.Equal(t, 50, payload.Matches[0].Score)
	require.Equal(t, "annual_ky_to_topic", payload.Matches[0].Criteria[0].CriterionID)
	require.Equal(t, "matched", payload.Matches[0].Criteria[0].Status)
	require.NotEmpty(t, payload.Matches[0].Criteria[0].EvidenceIDs)
	require.NotEmpty(t, payload.Matches[0].Evidence)
	require.Equal(t, "transform", payload.Matches[0].Evidence[0].Kind)
	require.Equal(t, "annual", payload.Matches[0].Evidence[0].Layer)
	require.Equal(t, "ky", payload.Matches[0].Evidence[0].TransformID)
	require.Equal(t, roleID(hit.role), payload.Matches[0].Evidence[0].To.RoleID)
	require.Equal(t, "focus", payload.Matches[0].Evidence[0].RelationToTopic)
}

func TestTimelineSearchSupportsMonthAndDayGrains(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["range"] = map[string]any{"mode": "year", "from_year": 2026, "to_year": 2026, "from_month": 4, "to_month": 4, "from_day": 10, "to_day": 10}
	args["grain"] = "day"
	args["topic"] = map[string]any{"role": "career"}
	args["query"] = map[string]any{
		"should": []any{
			map[string]any{
				"id":     "daily_cycle_anywhere",
				"kind":   "cycle",
				"cycle":  "daily",
				"where":  map[string]any{"relations": []any{"any"}},
				"weight": 5,
			},
		},
		"minimum_should_match": 1,
	}
	args["return"] = map[string]any{"limit": 5, "include_evidence": true, "include_scores": true}

	result, err := srv.CallTool(context.Background(), "timeline.search", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload TimelineSearchPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "day", payload.Grain)
	require.Equal(t, 4, payload.Range.FromMonth)
	require.Equal(t, 10, payload.Range.FromDay)
	require.Len(t, payload.Matches, 1)
	require.Equal(t, "day", payload.Matches[0].Period.Kind)
	require.Equal(t, 2026, payload.Matches[0].Period.Year)
	require.Equal(t, 4, payload.Matches[0].Period.Month)
	require.Equal(t, 10, payload.Matches[0].Period.Day)
	require.Equal(t, "daily", payload.Matches[0].Evidence[0].Cycle)
}

func TestTimelineSearchRejectsUnsupportedGrain(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["range"] = map[string]any{"mode": "age", "from_age": 20, "to_age": 30}
	args["grain"] = "minute"
	args["query"] = map[string]any{
		"should": []any{
			map[string]any{
				"id":     "any_cycle",
				"kind":   "cycle",
				"cycle":  "major_cycle",
				"where":  map[string]any{"relations": []any{"any"}},
				"weight": 1,
			},
		},
		"minimum_should_match": 1,
	}

	result, err := srv.CallTool(context.Background(), "timeline.search", args)
	require.NoError(t, err)
	require.True(t, result.IsError)
	require.Contains(t, result.Content[0].Text, "unsupported grain")
}

func TestTransformsGetLabelsLayeredTuHoaLines(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["role"] = "career"
	args["time"] = map[string]any{"year": 2026}
	args["source"] = "all"

	result, err := srv.CallTool(context.Background(), "transforms.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		ID    string         `json:"id"`
		Time  map[string]any `json:"time"`
		Topic PalaceRefDTO   `json:"topic"`
		Lines []struct {
			EvidenceID      string       `json:"evidence_id"`
			SourceLayer     string       `json:"source_layer"`
			SourceStemID    string       `json:"source_stem_id"`
			TransformID     string       `json:"transform_id"`
			Transform       string       `json:"transform"`
			StarID          string       `json:"star_id"`
			Star            string       `json:"star"`
			From            PalaceRefDTO `json:"from"`
			To              PalaceRefDTO `json:"to"`
			RelationToTopic string       `json:"relation_to_topic"`
			EffectClass     string       `json:"effect_class"`
			StrengthHint    string       `json:"strength_hint"`
		} `json:"lines"`
		Summary map[string][]any `json:"summary"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.ID)
	require.Equal(t, "career", payload.Topic.RoleID)
	require.NotEmpty(t, payload.Lines)
	layers := map[string]bool{}
	for _, line := range payload.Lines {
		require.NotEmpty(t, line.EvidenceID)
		require.NotEmpty(t, line.SourceLayer)
		require.NotEmpty(t, line.SourceStemID)
		require.NotEmpty(t, line.TransformID)
		require.NotEmpty(t, line.Transform)
		require.NotEmpty(t, line.StarID)
		require.NotEmpty(t, line.Star)
		require.NotEmpty(t, line.To.BranchID)
		require.Contains(t, []string{"focus", "triad", "opposition", "flanking", "harmony", "unrelated"}, line.RelationToTopic)
		require.NotEmpty(t, line.EffectClass)
		require.NotEmpty(t, line.StrengthHint)
		layers[line.SourceLayer] = true
	}
	require.True(t, layers["natal"])
	require.True(t, layers["major_cycle"])
	require.True(t, layers["annual"])
	require.Contains(t, payload.Summary, "hits_topic_viewing_set")
}

func TestTransformsGetReturnsSelectedPalaceStemLines(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["role"] = "self"
	args["source"] = "palace_stem"

	result, err := srv.CallTool(context.Background(), "transforms.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		Topic   PalaceRefDTO        `json:"topic"`
		Lines   []TransformLineDTO  `json:"lines"`
		Summary TransformSummaryDTO `json:"summary"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "self", payload.Topic.RoleID)
	require.Len(t, payload.Lines, 4)
	for _, line := range payload.Lines {
		require.Equal(t, "palace_stem", line.SourceLayer)
		require.Equal(t, payload.Topic.BranchID, line.From.BranchID)
		require.Contains(t, []string{"loc", "quyen", "khoa", "ky"}, line.TransformID)
		require.NotEmpty(t, line.Star)
		require.NotEmpty(t, line.To.RoleID)
	}
	require.Len(t, payload.Summary.OutgoingFromTopic, 4)
}

func TestTransformsGetReturnsPalaceStemLinesForDefaultSolarChart(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := map[string]any{
		"chart_id":         "74ffbe00cfb0b8b510ff07062eb431d7991f7f80b3a399615a4e21572466ac84",
		"calendar":         "solar",
		"birth_date_solar": true,
		"day":              14,
		"month":            3,
		"year":             2000,
		"hour":             15,
		"minute":           30,
		"male":             true,
		"leap_month":       false,
		"role":             "self",
		"branch":           "mui",
		"source":           "palace_stem",
		"time":             map[string]any{"year": 0, "month": 0, "day": 0, "hour": 0},
	}

	result, err := srv.CallTool(context.Background(), "transforms.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		Topic   PalaceRefDTO        `json:"topic"`
		Lines   []TransformLineDTO  `json:"lines"`
		Summary TransformSummaryDTO `json:"summary"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "self", payload.Topic.RoleID)
	require.Equal(t, "mui", payload.Topic.BranchID)
	require.Len(t, payload.Lines, 4)
	for _, line := range payload.Lines {
		require.Equal(t, "palace_stem", line.SourceLayer)
		require.Equal(t, "mui", line.From.BranchID)
		require.Contains(t, []string{"loc", "quyen", "khoa", "ky"}, line.TransformID)
		require.NotEmpty(t, line.Star)
		require.NotEmpty(t, line.To.RoleID)
	}
	require.Len(t, payload.Summary.OutgoingFromTopic, 4)
}

func TestReadingContextGetComposesContextAndReusesMemory(t *testing.T) {
	repo := store.NewMemoryAnalysisRepository()
	srv := NewWithOptions(convention.CohocVNReference(), Options{AnalysisRepository: repo})

	chartResult, err := srv.CallTool(context.Background(), "chart.get", birthArgs())
	require.NoError(t, err)
	require.False(t, chartResult.IsError)
	var chartPayload ChartPayload
	require.NoError(t, json.Unmarshal([]byte(chartResult.Content[0].Text), &chartPayload))

	_, err = repo.UpsertAnalysis(context.Background(), store.AnalysisInput{
		Signature:  "baseline-sig",
		ChartID:    chartPayload.ID,
		EntityAddr: "chart:" + chartPayload.ID,
		Scope:      "baseline.overview",
		Title:      "Baseline overview",
		Markdown:   "stored baseline",
		Status:     store.AnalysisStatusFinal,
	})
	require.NoError(t, err)

	result, err := srv.CallTool(context.Background(), "reading_context.get", map[string]any{
		"chart_id":       chartPayload.ID,
		"question":       "How is my career in 2026?",
		"topic":          "career",
		"time":           map[string]any{"year": 2026},
		"method_profile": "tam_hop_80_phi_tinh_20",
		"reuse_memory":   true,
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		ID      string `json:"id"`
		Request struct {
			Question      string `json:"question"`
			Topic         string `json:"topic"`
			RequestType   string `json:"request_type"`
			Mode          string `json:"mode"`
			MethodProfile string `json:"method_profile"`
		} `json:"request"`
		Memory struct {
			BaselineFound  bool     `json:"baseline_found"`
			TopicFound     bool     `json:"topic_found"`
			TimeFound      bool     `json:"time_found"`
			MissingContext []string `json:"missing_context"`
			ReusedScopes   []string `json:"reused_scopes"`
		} `json:"memory"`
		Overview             map[string]any `json:"overview"`
		RootContext          map[string]any `json:"root_context"`
		TopicContext         map[string]any `json:"topic_context"`
		TimeContext          map[string]any `json:"time_context"`
		PhiTinh              map[string]any `json:"phi_tinh"`
		Patterns             []any          `json:"patterns"`
		KnowledgeSuggestions []string       `json:"knowledge_suggestions"`
		Evidence             []EvidenceDTO  `json:"evidence"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, chartPayload.ID, payload.ID)
	require.Equal(t, "timed_reading", payload.Request.RequestType)
	require.Equal(t, "timed_reading", payload.Request.Mode)
	require.Equal(t, "career", payload.Request.Topic)
	require.True(t, payload.Memory.BaselineFound)
	require.Contains(t, payload.Memory.ReusedScopes, "baseline.overview")
	require.NotContains(t, payload.Memory.MissingContext, "baseline.overview")
	require.NotEmpty(t, payload.Overview)
	require.NotEmpty(t, payload.RootContext)
	require.Contains(t, payload.RootContext, "self_context")
	require.Contains(t, payload.RootContext, "health_context")
	require.Contains(t, payload.RootContext, "tat_ach")
	require.NotEmpty(t, payload.TopicContext)
	require.NotEmpty(t, payload.TimeContext)
	require.NotEmpty(t, payload.PhiTinh)
	require.NotNil(t, payload.Patterns)
	require.NotEmpty(t, payload.KnowledgeSuggestions)
	require.NotEmpty(t, payload.Evidence)
}

func TestReadingContextGetReturnsFullChartBundleForFullMode(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["question"] = "Luận toàn bộ lá số"
	args["topic"] = "general"
	args["mode"] = "full_chart_reading"
	args["method_profile"] = "tam_hop_80_phi_tinh_20"

	result, err := srv.CallTool(context.Background(), "reading_context.get", args)
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload ReadingContextPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "full_chart_reading", payload.Request.Mode)
	require.NotNil(t, payload.FullChartContext)
	require.Len(t, payload.FullChartContext.Palaces, canon.RoleCount)
	for _, palace := range payload.FullChartContext.Palaces {
		require.NotEmpty(t, palace.Selector.RoleID)
		require.Equal(t, "complete", palace.PalaceStemTransforms.Status)
		require.Len(t, palace.PalaceStemTransforms.Lines, 4)
	}
}

func TestDefaultChartMeetsFeedbackAgentContract(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := defaultSolarBirthArgs()
	args["question"] = "Luận toàn bộ lá số"
	args["topic"] = "general"
	args["mode"] = "full_chart_reading"
	args["method_profile"] = "tam_hop_80_phi_tinh_20"

	contextResult, err := srv.CallTool(context.Background(), "reading_context.get", args)
	require.NoError(t, err)
	require.False(t, contextResult.IsError)

	var contextPayload ReadingContextPayload
	require.NoError(t, json.Unmarshal([]byte(contextResult.Content[0].Text), &contextPayload))
	require.Equal(t, "full_chart_reading", contextPayload.Request.Mode)
	require.Contains(t, contextPayload.RootContext, "self_context")
	require.Contains(t, contextPayload.RootContext, "health_context")
	require.Contains(t, contextPayload.RootContext, "tat_ach")
	require.NotNil(t, contextPayload.FullChartContext)
	require.Len(t, contextPayload.FullChartContext.Palaces, canon.RoleCount)
	require.NotEmpty(t, contextPayload.Patterns)

	timeArgs := defaultSolarBirthArgs()
	timeArgs["time"] = map[string]any{"year": 2026, "month": 4, "day": 10}
	timeResult, err := srv.CallTool(context.Background(), "time_layers.get", timeArgs)
	require.NoError(t, err)
	require.False(t, timeResult.IsError)

	var timePayload TimeLayersPayload
	require.NoError(t, json.Unmarshal([]byte(timeResult.Content[0].Text), &timePayload))
	require.Equal(t, 2026, timePayload.Time.Year)
	require.Equal(t, 4, timePayload.Time.Month)
	require.Equal(t, 10, timePayload.Time.Day)
	require.NotNil(t, timePayload.Monthly)
	require.Equal(t, "nguyet_han", timePayload.Monthly.Kind)
	require.NotNil(t, timePayload.Daily)
	require.Equal(t, "nhat_han", timePayload.Daily.Kind)

	validateResult, err := srv.CallTool(context.Background(), "analysis.validate", map[string]any{
		"calendar":         "solar",
		"birth_date_solar": true,
		"day":              14,
		"month":            3,
		"year":             2000,
		"hour":             15,
		"minute":           30,
		"male":             true,
		"mode":             "timed_reading",
		"question":         "Ngày 10/4/2026 công việc thế nào?",
		"topic":            "career",
		"time":             map[string]any{"year": 2026, "month": 4, "day": 10},
		"draft":            "Nguyên cục có nền Mệnh/Thân/Phúc, Đại vận và Lưu niên kích hoạt công việc. Tiểu hạn và Lưu Nguyệt cho thấy nên thận trọng.",
		"method_profile":   "tam_hop_80_phi_tinh_20",
		"evidence_refs":    []string{"root.person_model", "topic.natal_promise", "time.major_cycle", "time.annual", "time.minor", "time.monthly"},
	})
	require.NoError(t, err)
	require.False(t, validateResult.IsError)

	var validatePayload AnalysisValidatePayload
	require.NoError(t, json.Unmarshal([]byte(validateResult.Content[0].Text), &validatePayload))
	require.Equal(t, "fail", validatePayload.Status)
	require.Contains(t, validatePayload.MissingSections, "time.daily")
}

func TestAnalysisValidateFlagsMissingChecksLayerMixingAndOverclaims(t *testing.T) {
	srv := New(convention.CohocVNReference())

	result, err := srv.CallTool(context.Background(), "analysis.validate", map[string]any{
		"chart_id":        chartIDFromBirth(t, srv),
		"time":            map[string]any{"year": 2026},
		"draft":           "This natal Lưu niên Hóa Kỵ guarantees a career disaster.",
		"method_profile":  "tam_hop_80_phi_tinh_20",
		"required_checks": []string{"baseline", "dai_van", "phi_tinh"},
		"evidence_refs":   []string{"baseline"},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		Status               string   `json:"status"`
		MissingChecks        []string `json:"missing_checks"`
		UnsupportedClaims    []any    `json:"unsupported_claims"`
		LayerMixing          []any    `json:"layer_mixing"`
		Overclaims           []any    `json:"overclaims"`
		SuggestedCorrections []string `json:"suggested_corrections"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, "fail", payload.Status)
	require.ElementsMatch(t, []string{"dai_van", "phi_tinh"}, payload.MissingChecks)
	require.NotEmpty(t, payload.LayerMixing)
	require.NotEmpty(t, payload.Overclaims)
	require.NotEmpty(t, payload.SuggestedCorrections)
}

func TestAnalysisValidateRequiresDailyTimingCoverage(t *testing.T) {
	srv := New(convention.CohocVNReference())

	missingDaily, err := srv.CallTool(context.Background(), "analysis.validate", map[string]any{
		"chart_id":       chartIDFromBirth(t, srv),
		"mode":           "timed_reading",
		"question":       "Ngày 10/4/2026 công việc thế nào?",
		"topic":          "career",
		"time":           map[string]any{"year": 2026, "month": 4, "day": 10},
		"draft":          "Nguyên cục có nền Mệnh/Thân/Phúc, Đại vận và Lưu niên có kích hoạt công việc. Tiểu hạn có áp lực. Lưu Nguyệt cho thấy tháng này cần thận trọng. Khuyến nghị: nên giảm rủi ro.",
		"method_profile": "tam_hop_80_phi_tinh_20",
		"evidence_refs":  []string{"root.person_model", "topic.natal_promise", "time.major_cycle", "time.annual", "time.minor", "time.monthly", "time.phi_hoa"},
	})
	require.NoError(t, err)
	require.False(t, missingDaily.IsError)

	var missingPayload AnalysisValidatePayload
	require.NoError(t, json.Unmarshal([]byte(missingDaily.Content[0].Text), &missingPayload))
	require.Equal(t, "fail", missingPayload.Status)
	require.Contains(t, missingPayload.MissingSections, "time.daily")

	complete, err := srv.CallTool(context.Background(), "analysis.validate", map[string]any{
		"chart_id":       chartIDFromBirth(t, srv),
		"mode":           "timed_reading",
		"question":       "Ngày 10/4/2026 công việc thế nào?",
		"topic":          "career",
		"time":           map[string]any{"year": 2026, "month": 4, "day": 10},
		"draft":          "Nguyên cục có nền Mệnh/Thân/Phúc phù hợp để xét công việc. Đại vận là môi trường chính, Lưu niên kích hoạt năm, Tiểu hạn cho trọng tâm sự kiện, Lưu Nguyệt thu hẹp bối cảnh tháng và Nhật Hạn chỉ tinh chỉnh nhịp ngày. Khuyến nghị: nên chọn việc chắc, tránh quyết định nóng.",
		"method_profile": "tam_hop_80_phi_tinh_20",
		"evidence_refs":  []string{"root.person_model", "topic.natal_promise", "time.major_cycle", "time.annual", "time.minor", "time.monthly", "time.daily", "time.phi_hoa"},
	})
	require.NoError(t, err)
	require.False(t, complete.IsError)

	var completePayload AnalysisValidatePayload
	require.NoError(t, json.Unmarshal([]byte(complete.Content[0].Text), &completePayload))
	require.Equal(t, "pass", completePayload.Status)
}

func TestHandleJSONRPCToolsList(t *testing.T) {
	srv := New(convention.CohocVNReference())
	res := srv.Handle(context.Background(), Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/list"})

	require.Nil(t, res.Error)
	encoded, err := json.Marshal(res.Result)
	require.NoError(t, err)
	require.Contains(t, string(encoded), "chart.get")
}

func TestHandleInitializeEchoesProtocolAndToolCapability(t *testing.T) {
	srv := New(convention.CohocVNReference())
	res := srv.Handle(context.Background(), Request{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`0`),
		Method:  "initialize",
		Params:  json.RawMessage(`{"protocolVersion":"2025-11-25"}`),
	})

	require.Nil(t, res.Error)
	result := res.Result.(map[string]any)
	require.Equal(t, "2025-11-25", result["protocolVersion"])
	capabilities := result["capabilities"].(map[string]any)
	tools := capabilities["tools"].(map[string]any)
	require.Equal(t, false, tools["listChanged"])
}

func TestChartIDFallsBackToBirthArgsWhenRepositoryUnavailable(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["chart_id"] = "missing-chart"

	result, err := srv.CallTool(context.Background(), "overview.get", args)

	require.NoError(t, err)
	require.False(t, result.IsError)
	require.Contains(t, result.Content[0].Text, "role_index")
}

func TestServeIgnoresInitializedNotification(t *testing.T) {
	srv := New(convention.CohocVNReference())
	input := bytes.NewBufferString(
		mcpFrame(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`) +
			mcpFrame(`{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`) +
			mcpFrame(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`),
	)
	var output bytes.Buffer

	require.NoError(t, srv.Serve(context.Background(), input, &output))
	text := output.String()
	require.Contains(t, text, `"id":1`)
	require.Contains(t, text, `"id":2`)
	require.Contains(t, text, "chart.get")
	require.NotContains(t, text, "method not found")
}

func TestServeRespondsWithLineDelimitedFrames(t *testing.T) {
	srv := New(convention.CohocVNReference())
	input := bytes.NewBufferString(
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}` + "\n" +
			`{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}` + "\n" +
			`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}` + "\n",
	)
	var output bytes.Buffer

	require.NoError(t, srv.Serve(context.Background(), input, &output))
	text := output.String()
	require.NotContains(t, text, "Content-Length")
	require.Contains(t, text, `"id":1`)
	require.Contains(t, text, `"id":2`)
	require.Contains(t, text, "chart.get")
	require.NotContains(t, text, "method not found")
}

type mcpTransformHit struct {
	year int
	role canon.PalaceRole
}

func firstMCPAnnualTransformHit(t *testing.T, transform canon.Transform, fromYear, toYear int) mcpTransformHit {
	t.Helper()
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromLunar(15, 6, 1990, false, 12, true), conv)
	require.NoError(t, err)
	for year := fromYear; year <= toYear; year++ {
		view, err := project.Project(nc, project.TimeCoord{Year: year}, conv)
		require.NoError(t, err)
		for _, placement := range view.Effective {
			if placement.Transforms.Has(canon.LayerAnnual, transform) {
				return mcpTransformHit{year: year, role: nc.Seats[placement.At].Role}
			}
		}
	}
	require.Failf(t, "missing annual transform hit", "transform %d between %d and %d", transform, fromYear, toYear)
	return mcpTransformHit{}
}

func mcpFrame(payload string) string {
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(payload), payload)
}

func chartIDFromBirth(t *testing.T, srv *Server) string {
	t.Helper()
	result, err := srv.CallTool(context.Background(), "chart.get", birthArgs())
	require.NoError(t, err)
	require.False(t, result.IsError)
	var payload ChartPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.NotEmpty(t, payload.ID)
	return payload.ID
}

func birthArgs() map[string]any {
	return map[string]any{
		"calendar": "lunar",
		"day":      15,
		"month":    6,
		"year":     1990,
		"hour":     12,
		"minute":   0,
		"male":     true,
	}
}

func defaultSolarBirthArgs() map[string]any {
	return map[string]any{
		"calendar":         "solar",
		"birth_date_solar": true,
		"day":              14,
		"month":            3,
		"year":             2000,
		"hour":             15,
		"minute":           30,
		"male":             true,
		"leap_month":       false,
	}
}
