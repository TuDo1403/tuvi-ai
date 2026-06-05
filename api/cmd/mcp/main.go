package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tuvi/internal/core/convention"
	"tuvi/internal/mcpserver"
	"tuvi/internal/store"
)

func main() {
	log.SetOutput(os.Stderr)
	conv := convention.CohocVNReference()
	opts := mcpserver.Options{}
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
