package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewRuntimeWithoutDatabaseUsesMemoryStores(t *testing.T) {
	rt, err := NewRuntime(context.Background(), Config{
		KnowledgeRoot: "/tmp/knowledge",
	}, nil)

	require.NoError(t, err)
	require.Nil(t, rt.Pool)
	require.NotNil(t, rt.ChartRepo)
	require.NotNil(t, rt.AnalysisRepo)
	require.NotNil(t, rt.RunRepo)
	require.NotNil(t, rt.ConversationRepo)
	require.Equal(t, "/tmp/knowledge", rt.KnowledgeRoot)
}

func TestNewRuntimeDiscoversKnowledgeRootWhenUnset(t *testing.T) {
	dir := t.TempDir()
	knowledgeRoot := filepath.Join(dir, "data", "preprocessed", "1")
	nestedBackendDir := filepath.Join(dir, "api", "internal", "app")
	require.NoError(t, os.MkdirAll(knowledgeRoot, 0o755))
	require.NoError(t, os.MkdirAll(nestedBackendDir, 0o755))
	chdir(t, nestedBackendDir)
	knowledgeRoot, err := filepath.EvalSymlinks(knowledgeRoot)
	require.NoError(t, err)

	rt, err := NewRuntime(context.Background(), Config{}, nil)

	require.NoError(t, err)
	require.Equal(t, knowledgeRoot, rt.KnowledgeRoot)
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	original, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(original))
	})
}
