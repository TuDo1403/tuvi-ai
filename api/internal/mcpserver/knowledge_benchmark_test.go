package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/convention"
)

func BenchmarkKnowledgeSearch(b *testing.B) {
	dir := b.TempDir()
	writeKnowledgeCorpus(b, dir, 300)
	srv := NewWithOptions(convention.CohocVNReference(), Options{KnowledgeRoot: dir})
	args := map[string]any{"query": "vu khuc quan ly tien bac", "limit": 10}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := srv.CallTool(context.Background(), "knowledge.search", args)
		if err != nil {
			b.Fatal(err)
		}
		if result.IsError {
			b.Fatalf("knowledge.search returned tool error: %s", result.Content[0].Text)
		}
	}
}

func BenchmarkKnowledgeSearchMiss(b *testing.B) {
	dir := b.TempDir()
	writeKnowledgeCorpus(b, dir, 300)
	srv := NewWithOptions(convention.CohocVNReference(), Options{KnowledgeRoot: dir})
	args := map[string]any{"query": "khong co cum tu nay trong corpus", "limit": 10}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := srv.CallTool(context.Background(), "knowledge.search", args)
		if err != nil {
			b.Fatal(err)
		}
		if result.IsError {
			b.Fatalf("knowledge.search returned tool error: %s", result.Content[0].Text)
		}
	}
}

func FuzzKnowledgeSearch(f *testing.F) {
	dir := f.TempDir()
	writeKnowledgeCorpus(f, dir, 20)
	srv := NewWithOptions(convention.CohocVNReference(), Options{KnowledgeRoot: dir})

	f.Add("vu khuc")
	f.Add("Vũ Khúc")
	f.Add("")
	f.Add("\x00\xff sao lưu hà")
	f.Add(strings.Repeat("thiên trù ", 64))

	f.Fuzz(func(t *testing.T, query string) {
		result, err := srv.CallTool(context.Background(), "knowledge.search", map[string]any{
			"query": query,
			"limit": 5,
		})
		require.NoError(t, err)
		if strings.TrimSpace(query) == "" {
			require.True(t, result.IsError)
			return
		}
		if result.IsError {
			require.Contains(t, result.Content[0].Text, "query is required")
			return
		}
		var payload KnowledgeSearchPayload
		require.NoError(t, json.Unmarshal([]byte(result.Content[0].Text), &payload))
		require.LessOrEqual(t, len(payload.Results), 5)
	})
}

type knowledgeTestWriter interface {
	Helper()
	Fatalf(format string, args ...any)
}

func writeKnowledgeCorpus(t knowledgeTestWriter, dir string, files int) {
	t.Helper()
	for i := 0; i < files; i++ {
		name := filepath.Join(dir, fmt.Sprintf("topic-%03d.txt", i))
		text := fmt.Sprintf(
			"Vũ Khúc chủ tài tinh và năng lực quản lý tiền bạc. Sao Lưu Hà chủ ăn nói lưu loát. Thiên Trù chủ lộc ăn uống. Mẫu %03d.",
			i,
		)
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatalf("write corpus file: %v", err)
		}
	}
}
