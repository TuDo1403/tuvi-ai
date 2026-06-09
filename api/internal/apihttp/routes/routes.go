package routes

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"tuvi/internal/telemetry"
)

// Handler returns the full HTTP handler with CORS preflight support.
func (s *Server) Handler() http.Handler {
	internalToken := strings.TrimSpace(os.Getenv("TUVI_INTERNAL_API_TOKEN"))
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/metrics", s.handleMetrics)
	mux.HandleFunc("/v1/analysis-runs/", s.handleAnalysisRunByID)
	mux.HandleFunc("/v1/analysis-conversations", s.handleAnalysisConversations)
	mux.HandleFunc("/v1/analysis-conversations/", s.handleAnalysisConversationByID)
	mux.HandleFunc("/v1/charts", s.handleCharts)
	mux.HandleFunc("/v1/charts/", s.handleChartByID)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if internalToken != "" && r.URL.Path != "/healthz" && r.URL.Path != "/metrics" && r.Header.Get(internalAPITokenHeader) != internalToken {
			writeError(w, http.StatusUnauthorized, "unauthorized", "internal API token is required")
			return
		}
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		started := time.Now()
		mux.ServeHTTP(rec, r)
		telemetry.ObserveHTTPRequest(r.Method, routeLabel(r), strconv.Itoa(rec.status), telemetry.Since(started))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func routeLabel(r *http.Request) string {
	path := r.URL.Path
	switch {
	case path == "/healthz":
		return "/healthz"
	case path == "/metrics":
		return "/metrics"
	case path == "/v1/charts":
		return "/v1/charts"
	case strings.HasPrefix(path, "/v1/charts/"):
		return "/v1/charts/:id"
	case strings.HasPrefix(path, "/v1/analysis-runs/"):
		return "/v1/analysis-runs/:id"
	case path == "/v1/analysis-conversations":
		return "/v1/analysis-conversations"
	case strings.HasPrefix(path, "/v1/analysis-conversations/"):
		return "/v1/analysis-conversations/:id"
	default:
		return "other"
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCharts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.createChart(w, r)
	case http.MethodGet:
		s.listCharts(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}
