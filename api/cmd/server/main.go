package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/urfave/cli/v3"
	_ "time/tzdata"

	"tuvi/internal/analysis"
	"tuvi/internal/apihttp"
	"tuvi/internal/app"
	"tuvi/internal/core/convention"
	"tuvi/pkg/config"
	"tuvi/pkg/logger"
)

func main() {
	cmd := &cli.Command{
		Name:  "tuvi-api",
		Usage: "serve the TuVi HTTP backend",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return run(ctx, cmd)
		},
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "addr", Usage: "HTTP listen address", Sources: cli.EnvVars("TUVI_HTTP_ADDR")},
			&cli.StringFlag{Name: "web-dir", Usage: "frontend static directory", Sources: cli.EnvVars("TUVI_WEB_DIR")},
			&cli.StringFlag{Name: "database-url", Usage: "Postgres connection URL", Sources: cli.EnvVars("DATABASE_URL")},
			&cli.StringFlag{Name: "knowledge-root", Usage: "knowledge corpus root", Sources: cli.EnvVars("TUVI_KNOWLEDGE_ROOT")},
			&cli.StringFlag{Name: "log-level", Usage: "zap log level", Sources: cli.EnvVars("TUVI_LOG_LEVEL")},
			&cli.StringFlag{Name: "log-format", Usage: "zap log format: console or json", Sources: cli.EnvVars("TUVI_LOG_FORMAT")},
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "tuvi-api: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	applyOverrides(&settings, cmd)

	log, err := logger.New(settings.Logger)
	if err != nil {
		return err
	}
	defer func() { _ = log.Sync() }()
	logf := logger.Logf(log)

	conv := convention.CohocVNReference()
	runtime, err := app.NewRuntime(ctx, settings.Runtime, logf)
	if err != nil {
		return err
	}
	defer runtime.Close()

	var analyzer analysis.Analyzer
	opencodeProcess, err := startOpencodeIfRequested(logf)
	if err != nil {
		return err
	}
	if opencodeProcess != nil {
		defer func() {
			if err := opencodeProcess.Process.Kill(); err != nil {
				logf("stop opencode: %v", err)
			}
		}()
	}
	if baseURL := strings.TrimSpace(os.Getenv("OPENCODE_BASE_URL")); baseURL != "" {
		analyzer = analysis.NewOpencodeAnalyzer(analysis.OpencodeConfig{
			BaseURL:  baseURL,
			Model:    opencodeModel(),
			Username: os.Getenv("OPENCODE_SERVER_USERNAME"),
			Password: os.Getenv("OPENCODE_SERVER_PASSWORD"),
		})
		logf("tuvi-ai api analysis connected to opencode at %s", baseURL)
	}
	apiServer := apihttp.NewServerWithConversationStore(
		conv,
		runtime.ChartRepo,
		nil,
		runtime.AnalysisRepo,
		runtime.RunRepo,
		runtime.ConversationRepo,
		analyzer,
	)
	api := apiServer.Handler()
	mux := http.NewServeMux()
	mux.Handle("/healthz", api)
	mux.Handle("/metrics", api)
	mux.Handle("/v1/", api)

	if _, err := os.Stat(settings.HTTP.WebDir); err == nil {
		mux.Handle("/", http.FileServer(http.Dir(settings.HTTP.WebDir)))
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("tuvi-ai api: POST /v1/charts"))
		})
	}

	logf("tuvi-ai server listening on %s", settings.HTTP.Addr)
	return http.ListenAndServe(settings.HTTP.Addr, mux)
}

func applyOverrides(settings *config.Settings, cmd *cli.Command) {
	if value := strings.TrimSpace(cmd.String("addr")); value != "" {
		settings.HTTP.Addr = value
	}
	if value := strings.TrimSpace(cmd.String("web-dir")); value != "" {
		settings.HTTP.WebDir = value
	}
	if value := strings.TrimSpace(cmd.String("database-url")); value != "" {
		settings.Runtime.DatabaseURL = value
	}
	if value := strings.TrimSpace(cmd.String("knowledge-root")); value != "" {
		settings.Runtime.KnowledgeRoot = value
	}
	if value := strings.TrimSpace(cmd.String("log-level")); value != "" {
		settings.Logger.Level = value
	}
	if value := strings.TrimSpace(cmd.String("log-format")); value != "" {
		settings.Logger.Format = value
	}
}

func startOpencodeIfRequested(logf app.Logf) (*exec.Cmd, error) {
	if !shouldAutostartOpencode() || strings.TrimSpace(os.Getenv("OPENCODE_BASE_URL")) != "" {
		return nil, nil
	}
	port := 4096
	if raw := strings.TrimSpace(os.Getenv("OPENCODE_PORT")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("invalid OPENCODE_PORT %q", raw)
		}
		port = parsed
	}
	cmd := exec.Command("opencode", "serve", "--hostname", "127.0.0.1", "--port", strconv.Itoa(port))
	if root := opencodeConfigDir(); root != "" {
		cmd.Dir = root
	}
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start opencode serve: %w", err)
	}
	os.Setenv("OPENCODE_BASE_URL", "http://127.0.0.1:"+strconv.Itoa(port))
	logf("started opencode serve on 127.0.0.1:%d", port)
	return cmd, nil
}

func shouldAutostartOpencode() bool {
	value := strings.TrimSpace(os.Getenv("TUVI_OPENCODE_AUTOSTART"))
	if value == "0" || strings.EqualFold(value, "false") {
		return false
	}
	if value == "1" || strings.EqualFold(value, "true") {
		return true
	}
	return opencodeConfigDir() != ""
}

func opencodeConfigDir() string {
	candidates := []string{"opencode.jsonc", "../opencode.jsonc"}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			dir := strings.TrimSuffix(candidate, "/opencode.jsonc")
			if dir == "opencode.jsonc" {
				return "."
			}
			return dir
		}
	}
	return ""
}

func opencodeModel() analysis.Model {
	if provider := strings.TrimSpace(os.Getenv("OPENCODE_PROVIDER_ID")); provider != "" {
		return analysis.Model{ProviderID: provider, ModelID: strings.TrimSpace(os.Getenv("OPENCODE_MODEL_ID"))}
	}
	raw := strings.TrimSpace(os.Getenv("OPENCODE_MODEL"))
	if raw == "" {
		return analysis.Model{}
	}
	parts := strings.SplitN(raw, "/", 2)
	if len(parts) == 2 {
		return analysis.Model{ProviderID: parts[0], ModelID: parts[1]}
	}
	return analysis.Model{ModelID: raw}
}
