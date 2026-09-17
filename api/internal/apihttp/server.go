// Package apihttp exposes the chart engine through a small JSON HTTP API.
package apihttp

import (
	"net/http"
	"tuvi/internal/analysis"
	"tuvi/internal/apihttp/routes"
	"tuvi/internal/core/convention"
	"tuvi/internal/store"
)

const defaultNatalCacheCapacity = routes.DefaultNatalCacheCapacity
const internalAPITokenHeader = routes.InternalAPITokenHeader
const internalUserIDHeader = routes.InternalUserIDHeader

// Server is the public HTTP API facade.
type Server struct {
	routes *routes.Server
}

// NewServer creates a chart HTTP server using conv as the single source of truth.
func NewServer(conv convention.Convention) *Server {
	return &Server{routes: routes.NewServer(conv)}
}

// NewServerWithStore creates a chart HTTP server using an explicit repository and cache.
func NewServerWithStore(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache) *Server {
	return &Server{routes: routes.NewServerWithStore(conv, repo, cache)}
}

// NewServerWithAnalysis creates a chart HTTP server with analysis dependencies.
func NewServerWithAnalysis(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache, analysisRepo store.AnalysisRepository, analyzer analysis.Analyzer) *Server {
	return &Server{routes: routes.NewServerWithAnalysis(conv, repo, cache, analysisRepo, analyzer)}
}

// NewServerWithAnalysisRuns creates a chart HTTP server with durable run dependencies.
func NewServerWithAnalysisRuns(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache, analysisRepo store.AnalysisRepository, runRepo store.AnalysisRunRepository, analyzer analysis.Analyzer) *Server {
	return &Server{routes: routes.NewServerWithAnalysisRuns(conv, repo, cache, analysisRepo, runRepo, analyzer)}
}

// NewServerWithConversationStore creates a chart HTTP server with durable run and conversation dependencies.
func NewServerWithConversationStore(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache, analysisRepo store.AnalysisRepository, runRepo store.AnalysisRunRepository, conversationRepo store.AnalysisConversationRepository, analyzer analysis.Analyzer) *Server {
	return &Server{routes: routes.NewServerWithConversationStore(conv, repo, cache, analysisRepo, runRepo, conversationRepo, analyzer)}
}

// Handler returns the full HTTP handler with CORS preflight support.
func (s *Server) Handler() http.Handler {
	return s.routes.Handler()
}
