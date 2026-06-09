// Package mcpserver exposes the chart engine as MCP-style JSON-RPC tools.
package mcpserver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"tuvi/internal/core/convention"
	"tuvi/internal/knowledge"
	"tuvi/internal/mcpserver/tools"
	"tuvi/internal/store"
)

type Server struct {
	tools *tools.Server
}

// Options configures optional MCP integrations.
type Options struct {
	ChartRepository            store.ChartRepository
	AnalysisRepository         store.AnalysisRepository
	PatternKnowledgeRepository store.PatternKnowledgeRepository
	AnalysisWritesEnabled      bool
	KnowledgeRoot              string
	KnowledgeSearcher          knowledge.Searcher
	Cache                      *store.NatalCache
}

func New(conv convention.Convention) *Server { return NewWithOptions(conv, Options{}) }

// NewWithOptions creates an MCP server with explicit dependencies.
func NewWithOptions(conv convention.Convention, opts Options) *Server {
	analysisRepo := opts.AnalysisRepository
	if analysisRepo == nil {
		analysisRepo = store.NewMemoryAnalysisRepository()
	}
	cache := opts.Cache
	if cache == nil {
		cache = store.NewNatalCache(64)
	}
	knowledgeRoot := resolveKnowledgeRoot(opts.KnowledgeRoot)
	knowledgeSearcher := opts.KnowledgeSearcher
	if knowledgeSearcher == nil {
		if index, err := knowledge.NewDirectoryMemoryIndex(context.Background(), knowledgeRoot, knowledge.LocalEmbedder{}); err == nil {
			knowledgeSearcher = index
		}
	}
	writesEnabled := opts.AnalysisWritesEnabled || os.Getenv("TUVI_MCP_ANALYSIS_WRITES") == "1"
	return &Server{tools: tools.NewServer(conv, tools.Options{
		ChartRepository:            opts.ChartRepository,
		AnalysisRepository:         analysisRepo,
		PatternKnowledgeRepository: opts.PatternKnowledgeRepository,
		AnalysisWritesEnabled:      writesEnabled,
		KnowledgeRoot:              knowledgeRoot,
		KnowledgeSearcher:          knowledgeSearcher,
		Cache:                      cache,
	})}
}

func resolveKnowledgeRoot(requested string) string {
	requested = strings.TrimSpace(requested)
	if requested != "" {
		if candidate := normalizeKnowledgeRoot(requested); candidate != "" {
			return candidate
		}
	}
	if candidate := strings.TrimSpace(os.Getenv("TUVI_KNOWLEDGE_ROOT")); candidate != "" {
		if existing := normalizeKnowledgeRoot(candidate); existing != "" {
			return existing
		}
	}
	for _, candidate := range []string{
		filepath.Join("..", "data", "preprocessed", "1"),
		filepath.Join("data", "preprocessed", "1"),
		filepath.Join(".", "data", "preprocessed", "1"),
		filepath.Join("..", "..", "data", "preprocessed", "1"),
		filepath.Join(string(filepath.Separator), "data", "preprocessed", "1"),
		filepath.Join("..", "data", "preprocessed"),
		filepath.Join("data", "preprocessed"),
		filepath.Join(".", "data", "preprocessed"),
		filepath.Join("..", "..", "data", "preprocessed"),
		filepath.Join(string(filepath.Separator), "data", "preprocessed"),
	} {
		if existing := normalizeKnowledgeRoot(candidate); existing != "" {
			return existing
		}
	}
	return filepath.Join("..", "data", "preprocessed", "1")
}

func normalizeKnowledgeRoot(raw string) string {
	candidate := filepath.Clean(raw)
	info, err := os.Stat(candidate)
	if err != nil || !info.IsDir() {
		return ""
	}
	return candidate
}
