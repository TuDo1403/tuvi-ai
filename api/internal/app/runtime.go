package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tuvi/internal/knowledge"
	"tuvi/internal/store"
	"tuvi/internal/telemetry"
	"tuvi/pkg/config"
	"tuvi/pkg/retry"
)

type Logf func(format string, args ...any)

// Config contains process-level infrastructure settings.
type Config = config.Runtime

// Runtime owns backend infrastructure dependencies shared by HTTP and MCP.
type Runtime struct {
	Pool              *pgxpool.Pool
	ChartRepo         store.ChartRepository
	AnalysisRepo      store.AnalysisRepository
	RunRepo           store.AnalysisRunRepository
	ConversationRepo  store.AnalysisConversationRepository
	PatternKnowledge  store.PatternKnowledgeRepository
	KnowledgeRoot     string
	KnowledgeSearcher knowledge.Searcher
}

func NewRuntime(ctx context.Context, cfg Config, logf Logf) (*Runtime, error) {
	rt := &Runtime{
		ChartRepo:        store.NewMemoryChartRepository(),
		AnalysisRepo:     store.NewMemoryAnalysisRepository(),
		RunRepo:          store.NewMemoryAnalysisRunRepository(),
		ConversationRepo: store.NewMemoryAnalysisConversationRepository(),
		PatternKnowledge: store.NewMemoryPatternKnowledgeRepository(),
		KnowledgeRoot:    strings.TrimSpace(cfg.KnowledgeRoot),
	}
	if rt.KnowledgeRoot == "" {
		rt.KnowledgeRoot = config.DiscoverKnowledgeRoot()
	}
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return rt, nil
	}

	migrationsDir := strings.TrimSpace(cfg.MigrationsDir)
	if migrationsDir == "" {
		migrationsDir = config.DefaultMigrationsDir
	}

	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(dbCtx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}
	if err := retry.Do(dbCtx, retry.DefaultConfig(), func() error {
		return pool.Ping(dbCtx)
	}, func(err error, next time.Duration) {
		log(logf, "postgres ping failed: %v; retrying in %s", err, next)
	}); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	if cfg.AutoMigrate {
		if err := store.MigratePostgres(dbCtx, pool, migrationsDir); err != nil {
			pool.Close()
			return nil, fmt.Errorf("migrate postgres: %w", err)
		}
		log(logf, "tuvi-ai applied postgres migrations from %s", migrationsDir)
	}

	rt.Pool = pool
	rt.ChartRepo = telemetry.WrapChartRepository(store.NewPostgresChartRepository(pool))
	rt.AnalysisRepo = telemetry.WrapAnalysisRepository(store.NewPostgresAnalysisRepository(pool))
	rt.RunRepo = telemetry.WrapAnalysisRunRepository(store.NewPostgresAnalysisRunRepository(pool))
	rt.ConversationRepo = telemetry.WrapAnalysisConversationRepository(store.NewPostgresAnalysisConversationRepository(pool))
	rt.PatternKnowledge = store.NewPostgresPatternKnowledgeRepository(pool)
	knowledgeIndex := knowledge.NewPostgresIndex(pool, knowledge.LocalEmbedder{})
	rt.KnowledgeSearcher = knowledgeIndex
	if cfg.KnowledgeIndexOnStart {
		indexCtx, indexCancel := context.WithTimeout(ctx, 2*time.Minute)
		defer indexCancel()
		indexed, err := knowledgeIndex.IndexDirectory(indexCtx, rt.KnowledgeRoot)
		if err != nil {
			rt.Close()
			return nil, fmt.Errorf("index knowledge vectors: %w", err)
		}
		log(logf, "tuvi-ai indexed %d knowledge chunks from %s", indexed, rt.KnowledgeRoot)
	}
	log(logf, "tuvi-ai using postgres stores")
	return rt, nil
}

func (rt *Runtime) Close() {
	if rt != nil && rt.Pool != nil {
		rt.Pool.Close()
	}
}

func log(logf Logf, format string, args ...any) {
	if logf != nil {
		logf(format, args...)
	}
}
