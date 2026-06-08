package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tuvi/internal/core/convention"
	"tuvi/internal/knowledge"
	"tuvi/internal/mcpserver"
	"tuvi/internal/store"
)

func main() {
	log.SetOutput(os.Stderr)
	conv := convention.CohocVNReference()
	knowledgeRoot := postgresKnowledgeRoot()
	opts := mcpserver.Options{KnowledgeRoot: knowledgeRoot}
	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pool, err := pgxpool.New(ctx, databaseURL)
		if err != nil {
			log.Fatalf("create postgres pool: %v", err)
		}
		if err := pool.Ping(ctx); err != nil {
			log.Fatalf("ping postgres: %v", err)
		}
		if !autoMigrateDisabled() {
			migrationsDir := postgresMigrationsDir()
			if err := store.MigratePostgres(ctx, pool, migrationsDir); err != nil {
				log.Fatalf("migrate postgres: %v", err)
			}
			log.Printf("tuvi-ai mcp applied postgres migrations from %s", migrationsDir)
		}
		defer pool.Close()
		opts.ChartRepository = store.NewPostgresChartRepository(pool)
		opts.AnalysisRepository = store.NewPostgresAnalysisRepository(pool)
		knowledgeIndex := knowledge.NewPostgresIndex(pool, knowledge.LocalEmbedder{})
		if !knowledgeIndexOnStartDisabled() {
			indexed, err := knowledgeIndex.IndexDirectory(ctx, knowledgeRoot)
			if err != nil {
				log.Fatalf("index knowledge vectors: %v", err)
			}
			log.Printf("tuvi-ai mcp indexed %d knowledge chunks from %s", indexed, knowledgeRoot)
		}
		opts.KnowledgeSearcher = knowledgeIndex
		log.Print("tuvi-ai mcp using postgres stores")
	}
	srv := mcpserver.NewWithOptions(conv, opts)
	if err := srv.Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func autoMigrateDisabled() bool {
	value := strings.TrimSpace(os.Getenv("TUVI_AUTO_MIGRATE"))
	return value == "0" || strings.EqualFold(value, "false")
}

func postgresMigrationsDir() string {
	if dir := strings.TrimSpace(os.Getenv("TUVI_MIGRATIONS_DIR")); dir != "" {
		return dir
	}
	return "db/migrations"
}

func postgresKnowledgeRoot() string {
	if root := strings.TrimSpace(os.Getenv("TUVI_KNOWLEDGE_ROOT")); root != "" {
		return root
	}
	for _, candidate := range []string{
		"/app/data/preprocessed/1",
		"../data/preprocessed/1",
		"data/preprocessed/1",
	} {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return "../data/preprocessed/1"
}

func knowledgeIndexOnStartDisabled() bool {
	value := strings.TrimSpace(os.Getenv("TUVI_KNOWLEDGE_INDEX_ON_START"))
	return value == "0" || strings.EqualFold(value, "false")
}
