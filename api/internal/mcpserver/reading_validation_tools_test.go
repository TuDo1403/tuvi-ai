package mcpserver

import (
	"context"
	"encoding/json"
	"testing"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/store"

	"github.com/stretchr/testify/require"
)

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

func TestAnalysisValidateRequiresFullChartRootCyclesAndPalaceLocalMechanics(t *testing.T) {
	srv := New(convention.CohocVNReference())

	shallow, err := srv.CallTool(context.Background(), "analysis.validate", map[string]any{
		"chart_id":       chartIDFromBirth(t, srv),
		"mode":           "full_chart_reading",
		"question":       "Luận giải toàn lá số.",
		"topic":          "general",
		"draft":          "## 1. Nhận định thẳng\nMệnh, Tật Ách, Thân, Phúc Đức và Mệnh-Tài-Quan-Di đã được phân tích. ## 3. Luận 12 cung nguyên cục. Có đủ 12 cung và khuyến nghị.",
		"method_profile": "tam_hop_80_phi_tinh_20",
		"evidence_refs":  []string{"root.menh", "root.tat_ach", "root.than", "root.phuc", "root.menh_tai_quan_di", "palaces.12", "recommendation"},
	})
	require.NoError(t, err)
	require.False(t, shallow.IsError)

	var shallowPayload AnalysisValidatePayload
	require.NoError(t, json.Unmarshal([]byte(shallow.Content[0].Text), &shallowPayload))
	require.Equal(t, "fail", shallowPayload.Status)
	require.Contains(t, shallowPayload.MissingSections, "root.trang_sinh_circle")
	require.Contains(t, shallowPayload.MissingSections, "root.thai_tue_circle")
	require.Contains(t, shallowPayload.MissingSections, "palaces.each.pattern_effects")
	require.Contains(t, shallowPayload.MissingSections, "palaces.each.phi_hoa")

	complete, err := srv.CallTool(context.Background(), "analysis.validate", map[string]any{
		"chart_id":       chartIDFromBirth(t, srv),
		"mode":           "full_chart_reading",
		"question":       "Luận giải toàn lá số.",
		"topic":          "general",
		"draft":          "## 1. Nhận định thẳng\nMệnh, Tật Ách, Thân, Phúc Đức và Mệnh-Tài-Quan-Di đã được phân tích. Vòng Tràng Sinh cho biết nhịp sinh-vượng-suy của khí cục. Vòng Thái Tuế cho biết khí chất xã hội và phản ứng điển hình. ## 3. Luận 12 cung nguyên cục. Có đủ 12 cung. Palace-local pattern: mỗi cung giải thích cách cục tại cung và tác động. Palace-local Phi Hóa: mỗi cung giải thích nguồn hóa, sao nhận hóa, nhập cung và cơ chế. Khuyến nghị: nên giữ kỷ luật.",
		"method_profile": "tam_hop_80_phi_tinh_20",
		"evidence_refs":  []string{"root.menh", "root.tat_ach", "root.than", "root.phuc", "root.menh_tai_quan_di", "palaces.12", "recommendation"},
	})
	require.NoError(t, err)
	require.False(t, complete.IsError)

	var completePayload AnalysisValidatePayload
	require.NoError(t, json.Unmarshal([]byte(complete.Content[0].Text), &completePayload))
	require.Equal(t, "pass", completePayload.Status)
}
