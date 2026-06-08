package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tuvi/internal/analysis"
	"tuvi/internal/apihttp"
	"tuvi/internal/core/convention"
	"tuvi/internal/knowledge"
	"tuvi/internal/store"
)

func main() {
	addr := os.Getenv("TUVI_HTTP_ADDR")
	if addr == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8081"
		}
		addr = ":" + port
	}

	conv := convention.CohocVNReference()
	chartRepo := store.ChartRepository(store.NewMemoryChartRepository())
	analysisRepo := store.AnalysisRepository(store.NewMemoryAnalysisRepository())
	runRepo := store.AnalysisRunRepository(store.NewMemoryAnalysisRunRepository())
	conversationRepo := store.AnalysisConversationRepository(store.NewMemoryAnalysisConversationRepository())
	var analyzer analysis.Analyzer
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
			log.Printf("tuvi-ai api applied postgres migrations from %s", migrationsDir)
		}
		if !knowledgeIndexOnStartDisabled() {
			knowledgeRoot := postgresKnowledgeRoot()
			indexCtx, indexCancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer indexCancel()
			indexed, err := knowledge.NewPostgresIndex(pool, knowledge.LocalEmbedder{}).IndexDirectory(indexCtx, knowledgeRoot)
			if err != nil {
				log.Fatalf("index knowledge vectors: %v", err)
			}
			log.Printf("tuvi-ai api indexed %d knowledge chunks from %s", indexed, knowledgeRoot)
		}
		defer pool.Close()
		chartRepo = store.NewPostgresChartRepository(pool)
		analysisRepo = store.NewPostgresAnalysisRepository(pool)
		runRepo = store.NewPostgresAnalysisRunRepository(pool)
		conversationRepo = store.NewPostgresAnalysisConversationRepository(pool)
		log.Print("tuvi-ai api using postgres stores")
	}
	opencodeProcess := startOpencodeIfRequested()
	if opencodeProcess != nil {
		defer func() {
			if err := opencodeProcess.Process.Kill(); err != nil {
				log.Printf("stop opencode: %v", err)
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
		log.Printf("tuvi-ai api analysis connected to opencode at %s", baseURL)
	}
	apiServer := apihttp.NewServerWithConversationStore(conv, chartRepo, nil, analysisRepo, runRepo, conversationRepo, analyzer)
	api := apiServer.Handler()
	mux := http.NewServeMux()
	mux.Handle("/healthz", api)
	mux.Handle("/metrics", api)
	mux.Handle("/v1/", api)

	webDir := os.Getenv("TUVI_WEB_DIR")
	if webDir == "" {
		webDir = "../web"
	}
	if _, err := os.Stat(webDir); err == nil {
		mux.Handle("/", http.FileServer(http.Dir(webDir)))
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("tuvi-ai api: POST /v1/charts"))
		})
	}

	log.Printf("tuvi-ai server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func startOpencodeIfRequested() *exec.Cmd {
	if !shouldAutostartOpencode() || strings.TrimSpace(os.Getenv("OPENCODE_BASE_URL")) != "" {
		return nil
	}
	port := 4096
	if raw := strings.TrimSpace(os.Getenv("OPENCODE_PORT")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			log.Fatalf("invalid OPENCODE_PORT %q", raw)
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
		log.Fatalf("start opencode serve: %v", err)
	}
	os.Setenv("OPENCODE_BASE_URL", "http://127.0.0.1:"+strconv.Itoa(port))
	log.Printf("started opencode serve on 127.0.0.1:%d", port)
	return cmd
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
