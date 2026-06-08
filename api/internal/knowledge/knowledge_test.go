package knowledge

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadDirectoryReadsMarkdownKnowledgeFiles(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "sao-thien-phu.knowledge.md"), []byte("# Sao Thiên Phủ\n\nThiên Phủ chủ kho tàng và quản trị."), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "skip.json"), []byte("{}"), 0o644))

	docs, err := LoadDirectory(root)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	require.Equal(t, "sao-thien-phu.knowledge.md", docs[0].SourcePath)
	require.Equal(t, "Sao Thiên Phủ", docs[0].Title)
	require.Equal(t, "knowledge", docs[0].Kind)
	require.NotEmpty(t, ChunksForDocument(docs[0]))
}

func TestMemoryIndexSearchUsesVectorSimilarity(t *testing.T) {
	docs := []Document{
		{
			SourcePath: "sao-thien-phu.knowledge.md",
			Title:      "Sao Thiên Phủ",
			Kind:       "knowledge",
			Metadata:   map[string]any{"tags": []string{"thien", "phu"}},
			Content:    "# Sao Thiên Phủ\nThiên Phủ gặp Song Hao là cách liên quan kho tàng, hao tán và quản trị tài sản.",
		},
		{
			SourcePath: "sao-thai-am.knowledge.md",
			Title:      "Sao Thái Âm",
			Kind:       "knowledge",
			Metadata:   map[string]any{"tags": []string{"thai", "am"}},
			Content:    "# Sao Thái Âm\nThái Âm chủ cảm xúc, mẹ, tài sản âm tính và ánh trăng.",
		},
	}
	index, err := NewMemoryIndex(context.Background(), docs, LocalEmbedder{})
	require.NoError(t, err)

	results, err := index.Search(context.Background(), "thien phu song hao kho tang", 1)
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.Equal(t, "sao-thien-phu.knowledge.md", results[0].Source)
	require.Greater(t, results[0].Score, 0.0)
}
