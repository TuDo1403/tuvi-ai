package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/store"
)

func TestToolsListIncludesM4ReadSurfaceAndGatesWrites(t *testing.T) {
	readOnly := New(convention.CohocVNReference())
	require.ElementsMatch(t, []string{
		"chart.get",
		"palace.get",
		"viewing_set.get",
		"relations.get",
		"view.get",
		"graph.get",
		"node.get",
		"entity.search",
		"placement.explain",
		"knowledge.search",
		"knowledge.card.get",
		"knowledge.card.batch_get",
		"calendar.resolve",
		"overview.get",
		"palace_context.get",
		"time_layers.get",
		"timeline.search",
		"transforms.get",
		"reading_context.get",
		"analysis.validate",
		"pattern.match",
		"analysis.get",
	}, toolNames(readOnly.Tools()))
	require.NotContains(t, toolNames(readOnly.Tools()), "analysis.update")
	require.NotContains(t, toolNames(readOnly.Tools()), "knowledge.card.update")

	writable := NewWithOptions(convention.CohocVNReference(), Options{
		AnalysisWritesEnabled: true,
		AnalysisRepository:    store.NewMemoryAnalysisRepository(),
	})
	require.Contains(t, toolNames(writable.Tools()), "analysis.update")
	require.Contains(t, toolNames(writable.Tools()), "knowledge.card.update")
}

func TestGraphGetReturnsPatternContractForStoredChart(t *testing.T) {
	srv, chartID := mcpServerWithStoredChart(t)

	result, err := srv.CallTool(context.Background(), "graph.get", map[string]any{
		"chart_id": chartID,
		"time":     map[string]any{"year": 2026, "month": 4},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload GraphPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, chartID, payload.ID)
	patternNode := firstPatternNode(t, payload.Graph)
	require.NotEmpty(t, patternNode.PatternID)
	require.NotEmpty(t, patternNode.PatternMatchID)
	require.NotEqual(t, patternNode.PatternID, patternNode.PatternMatchID)
	require.NotEmpty(t, patternNode.PatternNarrative)
}

func TestPatternMatchReturnsDeterministicCandidates(t *testing.T) {
	srv, chartID := mcpServerWithStoredChart(t)

	result, err := srv.CallTool(context.Background(), "pattern.match", map[string]any{
		"chart_id": chartID,
		"time":     map[string]any{"year": 2026},
		"scope":    "natal_and_time",
		"topic":    "career",
		"limit":    20,
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload struct {
		ID      string `json:"id"`
		Matches []struct {
			PatternID          string   `json:"pattern_id"`
			Name               string   `json:"name"`
			Method             string   `json:"method"`
			Layer              string   `json:"layer"`
			Topic              string   `json:"topic"`
			Strength           string   `json:"strength"`
			SupportingEvidence []any    `json:"supporting_evidence"`
			BreakingEvidence   []any    `json:"breaking_evidence"`
			Cautions           []string `json:"cautions"`
		} `json:"matches"`
	}
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, chartID, payload.ID)
	require.NotEmpty(t, payload.Matches)
	require.NotEmpty(t, payload.Matches[0].PatternID)
	require.NotEmpty(t, payload.Matches[0].Name)
	require.NotEmpty(t, payload.Matches[0].Method)
	require.NotEmpty(t, payload.Matches[0].Layer)
	require.Equal(t, "career", payload.Matches[0].Topic)
	require.NotEmpty(t, payload.Matches[0].Strength)
	require.NotEmpty(t, payload.Matches[0].SupportingEvidence)
	require.NotNil(t, payload.Matches[0].BreakingEvidence)
	require.NotEmpty(t, payload.Matches[0].Cautions)
}

func TestGraphGetSupportsNatalModeWithoutTime(t *testing.T) {
	srv, chartID := mcpServerWithStoredChart(t)

	result, err := srv.CallTool(context.Background(), "graph.get", map[string]any{
		"chart_id": chartID,
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload GraphPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, chartID, payload.ID)
	require.NotEmpty(t, payload.Graph.Nodes)
	require.NotEmpty(t, payload.Graph.Edges)
}

func TestNodeGetReturnsNodeAndAdjacentEdges(t *testing.T) {
	srv, chartID := mcpServerWithStoredChart(t)
	graphResult, err := srv.CallTool(context.Background(), "graph.get", map[string]any{
		"chart_id": chartID,
		"time":     map[string]any{"year": 2026, "month": 4},
	})
	require.NoError(t, err)
	var graphPayload GraphPayload
	require.NoError(t, json.Unmarshal([]byte(graphResult.Content[0].Text), &graphPayload))
	patternNode := firstPatternNode(t, graphPayload.Graph)

	result, err := srv.CallTool(context.Background(), "node.get", map[string]any{
		"chart_id": chartID,
		"node_id":  patternNode.ID,
		"time":     map[string]any{"year": 2026, "month": 4},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload NodePayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Equal(t, patternNode.ID, payload.Node.ID)
	require.NotEmpty(t, payload.Edges)
	for _, edge := range payload.Edges {
		require.True(t, edge.From == patternNode.ID || edge.To == patternNode.ID)
	}
}

func TestEntitySearchFindsVietnameseAndAsciiAliases(t *testing.T) {
	srv, chartID := mcpServerWithStoredChart(t)

	for _, query := range []string{"Mệnh", "menh", "Sát Phá Liêm Tham"} {
		result, err := srv.CallTool(context.Background(), "entity.search", map[string]any{
			"chart_id": chartID,
			"query":    query,
			"time":     map[string]any{"year": 2026, "month": 4},
		})
		require.NoError(t, err)
		require.False(t, result.IsError)

		var payload EntitySearchPayload
		require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
		require.NotEmptyf(t, payload.Results, "query %q should match at least one entity", query)
	}
}

func TestKnowledgeSearchReturnsDeterministicLocalSnippets(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sao-vu-khuc.txt"), []byte("Vũ Khúc chủ tài tinh và năng lực quản lý tiền bạc."), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "cung-menh.txt"), []byte("Cung Mệnh là trọng tâm tính cách."), 0o644))
	srv := NewWithOptions(convention.CohocVNReference(), Options{KnowledgeRoot: dir})

	result, err := srv.CallTool(context.Background(), "knowledge.search", map[string]any{
		"query": "vu khuc",
		"limit": 3,
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload KnowledgeSearchPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Len(t, payload.Results, 1)
	require.Equal(t, "sao-vu-khuc.txt", payload.Results[0].Source)
	require.Contains(t, payload.Results[0].Snippet, "Vũ Khúc")
}

func TestAnalysisUpdateRequiresWriteModeAndPersistsSection(t *testing.T) {
	readOnly := NewWithOptions(convention.CohocVNReference(), Options{
		AnalysisRepository: store.NewMemoryAnalysisRepository(),
	})
	disabled, err := readOnly.CallTool(context.Background(), "analysis.update", analysisUpdateArgs("chart-a"))
	require.NoError(t, err)
	require.True(t, disabled.IsError)
	require.Contains(t, disabled.Content[0].Text, "disabled")

	repo := store.NewMemoryAnalysisRepository()
	writable := NewWithOptions(convention.CohocVNReference(), Options{
		AnalysisRepository:    repo,
		AnalysisWritesEnabled: true,
	})
	result, err := writable.CallTool(context.Background(), "analysis.update", analysisUpdateArgs("chart-a"))
	require.NoError(t, err)
	require.False(t, result.IsError)

	var payload AnalysisPayload
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
	require.Len(t, payload.Sections, 1)
	require.Equal(t, "palace:self", payload.Sections[0].EntityAddr)
	require.Equal(t, store.AnalysisStatusFinal, payload.Sections[0].Status)

	got, err := writable.CallTool(context.Background(), "analysis.get", map[string]any{
		"chart_id":    "chart-a",
		"entity_addr": "palace:self",
		"scope":       "palace",
		"time":        map[string]any{"year": 2026},
	})
	require.NoError(t, err)
	require.False(t, got.IsError)
	var fetched AnalysisPayload
	require.NoError(t, json.Unmarshal([]byte(got.Content[0].Text), &fetched))
	require.Len(t, fetched.Sections, 1)
	require.Equal(t, payload.Sections[0].Signature, fetched.Sections[0].Signature)
}

func analysisUpdateArgs(chartID string) map[string]any {
	return map[string]any{
		"chart_id":    chartID,
		"entity_addr": "palace:self",
		"scope":       "palace",
		"time":        map[string]any{"year": 2026},
		"title":       "Cung Mệnh",
		"markdown":    "Structured analysis.",
		"status":      "final",
		"refs": []any{
			map[string]any{"kind": "palace", "id": "self"},
		},
		"trace": map[string]any{"session_id": "sess-1"},
		"model": "openai/gpt-5",
	}
}

func mcpServerWithStoredChart(t *testing.T) (*Server, string) {
	t.Helper()
	conv := convention.CohocVNReference()
	repo := store.NewMemoryChartRepository()
	subject := ansao.SubjectFromLunar(15, 6, 1990, false, 12, true)
	nc, err := ansao.Build(subject, conv)
	require.NoError(t, err)
	dto, err := board.Build(nc, conv)
	require.NoError(t, err)
	record, _, err := repo.UpsertChart(context.Background(), store.ChartInput{
		Subject:    subject,
		Convention: canon.ConventionID("cohoc_vn_reference"),
		BuildHash:  dto.Center.BuildHash,
	})
	require.NoError(t, err)
	return NewWithOptions(conv, Options{ChartRepository: repo, AnalysisRepository: store.NewMemoryAnalysisRepository()}), record.ID
}

func firstPatternNode(t *testing.T, graph board.GraphDTO) board.GraphNodeDTO {
	t.Helper()
	for _, node := range graph.Nodes {
		if node.Kind == "pattern" {
			return node
		}
	}
	t.Fatal("pattern node not found")
	return board.GraphNodeDTO{}
}

func toolNames(tools []Tool) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	return names
}
