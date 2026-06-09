// Package routes owns HTTP route registration and handlers for the TuVi API.
package routes

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
	"tuvi/internal/analysis"
	"tuvi/internal/core/convention"
	"tuvi/internal/store"

	"golang.org/x/sync/singleflight"
)

const DefaultNatalCacheCapacity = 128

const (
	maxAnalysisTraceEvents           = 96
	maxAnalysisTraceJSONBytes        = 4096
	maxAnalysisTraceTextRunes        = 512
	defaultAnalysisRunWorkerCapacity = 3
	InternalAPITokenHeader           = "X-Tuvi-Internal-Token"
	InternalUserIDHeader             = "X-Tuvi-User-ID"
	runStreamPollInterval            = 125 * time.Millisecond
	runStreamBatchSize               = 200
)

const internalAPITokenHeader = InternalAPITokenHeader
const internalUserIDHeader = InternalUserIDHeader

// Server is the HTTP API route implementation.
type Server struct {
	conv             convention.Convention
	repo             store.ChartRepository
	cache            *store.NatalCache
	analysisRepo     store.AnalysisRepository
	runRepo          store.AnalysisRunRepository
	conversationRepo store.AnalysisConversationRepository
	analyzer         analysis.Analyzer
	analysisRuns     singleflight.Group
	runMu            sync.Mutex
	activeRuns       map[string]context.CancelFunc
	pendingRuns      map[string]pendingAnalysisRun
	runSlots         chan struct{}
	metrics          serverMetrics
}

type pendingAnalysisRun struct {
	record     store.ChartRecord
	req        analyzeQuery
	requestKey string
	run        store.AnalysisRun
}

type serverMetrics struct {
	chartCreate atomic.Uint64
	chartRead   atomic.Uint64
	chartView   atomic.Uint64
	chartPalace atomic.Uint64
	chartGraph  atomic.Uint64
	cacheHit    atomic.Uint64
	cacheMiss   atomic.Uint64
}

func NewServer(conv convention.Convention) *Server {
	return NewServerWithStore(conv, store.NewMemoryChartRepository(), store.NewNatalCache(DefaultNatalCacheCapacity))
}

func NewServerWithStore(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache) *Server {
	return NewServerWithAnalysis(conv, repo, cache, store.NewMemoryAnalysisRepository(), nil)
}

func NewServerWithAnalysis(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache, analysisRepo store.AnalysisRepository, analyzer analysis.Analyzer) *Server {
	return NewServerWithAnalysisRuns(conv, repo, cache, analysisRepo, store.NewMemoryAnalysisRunRepository(), analyzer)
}

func NewServerWithAnalysisRuns(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache, analysisRepo store.AnalysisRepository, runRepo store.AnalysisRunRepository, analyzer analysis.Analyzer) *Server {
	return NewServerWithConversationStore(conv, repo, cache, analysisRepo, runRepo, store.NewMemoryAnalysisConversationRepository(), analyzer)
}

func NewServerWithConversationStore(conv convention.Convention, repo store.ChartRepository, cache *store.NatalCache, analysisRepo store.AnalysisRepository, runRepo store.AnalysisRunRepository, conversationRepo store.AnalysisConversationRepository, analyzer analysis.Analyzer) *Server {
	if repo == nil {
		repo = store.NewMemoryChartRepository()
	}
	if cache == nil {
		cache = store.NewNatalCache(DefaultNatalCacheCapacity)
	}
	if analysisRepo == nil {
		analysisRepo = store.NewMemoryAnalysisRepository()
	}
	if runRepo == nil {
		runRepo = store.NewMemoryAnalysisRunRepository()
	}
	if conversationRepo == nil {
		conversationRepo = store.NewMemoryAnalysisConversationRepository()
	}
	return &Server{
		conv:             conv,
		repo:             repo,
		cache:            cache,
		analysisRepo:     analysisRepo,
		runRepo:          runRepo,
		conversationRepo: conversationRepo,
		analyzer:         analyzer,
		activeRuns:       map[string]context.CancelFunc{},
		pendingRuns:      map[string]pendingAnalysisRun{},
		runSlots:         make(chan struct{}, defaultAnalysisRunWorkerCapacity),
	}
}
