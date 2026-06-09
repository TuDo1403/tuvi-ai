package routes

import (
	"fmt"
	"net/http"
	"tuvi/internal/telemetry"
)

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_create_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_create_total %d\n", s.metrics.chartCreate.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_read_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_read_total %d\n", s.metrics.chartRead.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_view_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_view_total %d\n", s.metrics.chartView.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_palace_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_palace_total %d\n", s.metrics.chartPalace.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_chart_graph_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_chart_graph_total %d\n", s.metrics.chartGraph.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_natal_cache_hit_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_natal_cache_hit_total %d\n", s.metrics.cacheHit.Load())
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_natal_cache_miss_total counter\n")
	_, _ = fmt.Fprintf(w, "tuvi_natal_cache_miss_total %d\n", s.metrics.cacheMiss.Load())
	telemetry.WritePrometheus(w)
}
