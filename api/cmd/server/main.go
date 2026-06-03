package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tuvi/internal/apihttp"
	"tuvi/internal/core/convention"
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
	apiServer := apihttp.NewServer(conv)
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
		defer pool.Close()
		apiServer = apihttp.NewServerWithStore(conv, store.NewPostgresChartRepository(pool), nil)
		log.Print("tuvi-ai api using postgres chart store")
	}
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
