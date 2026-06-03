package main

import (
	"log"
	"net/http"
	"os"

	"tuvi/internal/apihttp"
	"tuvi/internal/core/convention"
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

	api := apihttp.NewServer(convention.CohocVNReference()).Handler()
	mux := http.NewServeMux()
	mux.Handle("/healthz", api)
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
