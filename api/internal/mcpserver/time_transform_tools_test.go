package mcpserver

import (
	"context"
	"encoding/json"
	"testing"
	"tuvi/internal/board"
	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"

	"github.com/stretchr/testify/require"
)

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
