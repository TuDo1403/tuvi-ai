package mcpserver

import (
	"context"
	"encoding/json"
	"testing"
	"time"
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
	require.Contains(t, toolsByName, "knowledge.card.batch_get")
	require.NotContains(t, toolsByName, "knowledge.card.update")

	cardSchema := toolsByName["knowledge.card.get"].InputSchema
	cardProps := cardSchema["properties"].(map[string]any)
	require.Contains(t, cardProps, "pattern_id")
	require.Contains(t, cardProps, "pattern_ids")
	require.Contains(t, cardProps, "statuses")
	require.Contains(t, cardProps, "aliases")
	require.Contains(t, cardProps, "applicability_rules")
	require.Contains(t, cardProps, "source_chunk_ids")
	require.Contains(t, cardProps, "pattern_contract_version")
	require.Contains(t, cardProps, "knowledge_corpus_hash")
	require.Contains(t, cardProps, "prompt_version")
	require.Contains(t, cardProps, "validated_at")
	require.Contains(t, cardProps, "last_used_at")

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
	require.Contains(t, toolsByName, "knowledge.card.batch_get")
	validatedAt := time.Date(2026, 6, 9, 10, 0, 0, 0, time.UTC)
	lastUsedAt := time.Date(2026, 6, 9, 10, 5, 0, 0, time.UTC)

	update, err := srv.CallTool(context.Background(), "knowledge.card.update", map[string]any{
		"pattern_id":               "vcd_dac_tam_khong",
		"locale":                   "vi",
		"status":                   "validated",
		"aliases":                  []any{"VCD Đắc Tam Không", "vo chinh dieu dac tam khong"},
		"summary":                  "Vô chính diệu cần xét điều kiện Không và cứu giải.",
		"claims":                   []any{"Không được luận xấu/tốt cơ học."},
		"applicability_rules":      []any{"Chỉ áp dụng khi core engine xác nhận VCD và đủ Không liên quan."},
		"failure_modes":            []any{"Sát tinh phá cách hoặc thiếu hội tụ làm hạ confidence."},
		"source_chunk_ids":         []any{"doc.md#1"},
		"created_from_run_id":      "run-a",
		"confidence":               "high",
		"pattern_contract_version": "pattern-v2",
		"knowledge_corpus_hash":    "sha256:abc",
		"prompt_version":           "m18",
		"validated_at":             validatedAt.Format(time.RFC3339),
		"last_used_at":             lastUsedAt.Format(time.RFC3339),
		"metadata":                 map[string]any{"queries": []any{"vcd", "vo chinh dieu"}},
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
	require.Equal(t, "pattern-v2", payload.Cards[0].PatternContractVersion)
	require.Equal(t, "sha256:abc", payload.Cards[0].KnowledgeCorpusHash)
	require.Equal(t, "m18", payload.Cards[0].PromptVersion)
	require.NotNil(t, payload.Cards[0].ValidatedAt)
	require.True(t, payload.Cards[0].ValidatedAt.Equal(validatedAt))
	require.NotNil(t, payload.Cards[0].LastUsedAt)
	require.True(t, payload.Cards[0].LastUsedAt.Equal(lastUsedAt))

	batch, err := srv.CallTool(context.Background(), "knowledge.card.batch_get", map[string]any{
		"pattern_ids": []any{"vcd_dac_tam_khong", "missing_pattern"},
		"locale":      "vi",
		"statuses":    []any{"validated", "candidate"},
	})
	require.NoError(t, err)
	require.False(t, batch.IsError)

	var batchPayload PatternKnowledgePayload
	require.NoError(t, json.Unmarshal([]byte(batch.Content[0].Text), &batchPayload))
	require.Len(t, batchPayload.Cards, 1)
	require.Equal(t, "vcd_dac_tam_khong", batchPayload.Cards[0].PatternID)
}
