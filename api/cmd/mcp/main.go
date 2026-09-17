package main

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"tuvi/internal/app"
	"tuvi/internal/core/convention"
	"tuvi/internal/mcpserver"
	"tuvi/pkg/config"
	"tuvi/pkg/logger"
)

func main() {
	cmd := &cli.Command{
		Name:  "tuvi-mcp",
		Usage: "serve the TuVi MCP stdio backend",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return run(ctx, cmd)
		},
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "database-url", Usage: "Postgres connection URL", Sources: cli.EnvVars("DATABASE_URL")},
			&cli.StringFlag{Name: "knowledge-root", Usage: "knowledge corpus root", Sources: cli.EnvVars("TUVI_KNOWLEDGE_ROOT")},
			&cli.StringFlag{Name: "log-level", Usage: "zap log level", Sources: cli.EnvVars("TUVI_LOG_LEVEL")},
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "tuvi-mcp: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	if value := cmd.String("database-url"); value != "" {
		settings.Runtime.DatabaseURL = value
	}
	if value := cmd.String("knowledge-root"); value != "" {
		settings.Runtime.KnowledgeRoot = value
	}
	if value := cmd.String("log-level"); value != "" {
		settings.Logger.Level = value
	}

	log, err := logger.New(settings.Logger)
	if err != nil {
		return err
	}
	defer func() { _ = log.Sync() }()

	conv := convention.CohocVNReference()
	runtime, err := app.NewRuntime(ctx, settings.Runtime, logger.Logf(log))
	if err != nil {
		return err
	}
	defer runtime.Close()

	opts := mcpserver.Options{
		ChartRepository:            runtime.ChartRepo,
		AnalysisRepository:         runtime.AnalysisRepo,
		PatternKnowledgeRepository: runtime.PatternKnowledge,
		KnowledgeRoot:              runtime.KnowledgeRoot,
		KnowledgeSearcher:          runtime.KnowledgeSearcher,
	}
	srv := mcpserver.NewWithOptions(conv, opts)
	return srv.Serve(ctx, os.Stdin, os.Stdout)
}
