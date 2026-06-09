package mcpserver

import (
	"context"
	"encoding/json"
	"testing"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/vocab"

	"github.com/stretchr/testify/require"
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
	require.ElementsMatch(t, vocab.TimelineGrains.Enum(), timelineProps["grain"].(map[string]any)["enum"])
	require.Contains(t, timelineProps, "topic")
	require.Contains(t, timelineProps, "query")
	require.Contains(t, timelineProps, "return")
	require.Contains(t, toolsByName, "calendar.resolve")
	require.Contains(t, toolsByName, "knowledge.card.get")
	require.NotContains(t, toolsByName, "knowledge.card.update")

	cardSchema := toolsByName["knowledge.card.get"].InputSchema
	cardProps := cardSchema["properties"].(map[string]any)
	require.Contains(t, cardProps, "pattern_id")
	require.Contains(t, cardProps, "aliases")
	require.Contains(t, cardProps, "applicability_rules")
	require.Contains(t, cardProps, "source_chunk_ids")

	for _, name := range []string{"palace.get", "viewing_set.get", "relations.get"} {
		props := toolsByName[name].InputSchema["properties"].(map[string]any)
		require.ElementsMatch(t, vocab.Roles.Enum(), props["role"].(map[string]any)["enum"], name)
		require.ElementsMatch(t, vocab.Branches.Enum(), props["branch"].(map[string]any)["enum"], name)
		require.Contains(t, props, "time", name)
	}
}

func TestKnowledgeCardToolsRoundTripWhenWritesEnabled(t *testing.T) {
	srv := NewWithOptions(convention.CohocVNReference(), Options{AnalysisWritesEnabled: true})
	toolsByName := make(map[string]Tool)
	for _, tool := range srv.Tools() {
		toolsByName[tool.Name] = tool
	}
	require.Contains(t, toolsByName, "knowledge.card.update")

	update, err := srv.CallTool(context.Background(), "knowledge.card.update", map[string]any{
		"pattern_id":          "vcd_dac_tam_khong",
		"locale":              "vi",
		"status":              "validated",
		"aliases":             []any{"VCD Đắc Tam Không", "vo chinh dieu dac tam khong"},
		"summary":             "Vô chính diệu cần xét điều kiện Không và cứu giải.",
		"claims":              []any{"Không được luận xấu/tốt cơ học."},
		"applicability_rules": []any{"Chỉ áp dụng khi core engine xác nhận VCD và đủ Không liên quan."},
		"failure_modes":       []any{"Sát tinh phá cách hoặc thiếu hội tụ làm hạ confidence."},
		"source_chunk_ids":    []any{"doc.md#1"},
		"created_from_run_id": "run-a",
		"confidence":          "high",
		"metadata":            map[string]any{"queries": []any{"vcd", "vo chinh dieu"}},
	})
	require.NoError(t, err)
	require.False(t, update.IsError)

	get, err := srv.CallTool(context.Background(), "knowledge.card.get", map[string]any{
		"pattern_id": "vcd_dac_tam_khong",
		"locale":     "vi",
		"status":     "validated",
	})
	require.NoError(t, err)
	require.False(t, get.IsError)

	var payload PatternKnowledgePayload
	require.NoError(t, json.Unmarshal([]byte(get.Content[0].Text), &payload))
	require.Len(t, payload.Cards, 1)
	require.Equal(t, "vcd_dac_tam_khong", payload.Cards[0].PatternID)
	require.Equal(t, "validated", payload.Cards[0].Status)
	require.Contains(t, payload.Cards[0].Aliases, "vo chinh dieu dac tam khong")
	require.Contains(t, payload.Cards[0].ApplicabilityRules, "Chỉ áp dụng khi core engine xác nhận VCD và đủ Không liên quan.")
}
