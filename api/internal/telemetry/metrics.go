package telemetry

import (
	"fmt"
	"io"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var defaultBuckets = []float64{0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60}

var (
	httpRequestDuration = newHistogram("tuvi_http_request_duration_seconds", "HTTP request latency by route, method, and status.", []string{"method", "route", "status"}, defaultBuckets)
	mcpToolDuration     = newHistogram("tuvi_mcp_tool_call_duration_seconds", "MCP tool call latency by tool and status.", []string{"tool", "status"}, defaultBuckets)
	algorithmDuration   = newHistogram("tuvi_algorithm_duration_seconds", "Deterministic algorithm latency by operation and status.", []string{"operation", "status"}, defaultBuckets)
	postgresDuration    = newHistogram("tuvi_postgres_query_duration_seconds", "Postgres repository latency by operation and status.", []string{"operation", "status"}, defaultBuckets)
	llmRequests         = newCounter("tuvi_llm_requests_total", "LLM requests by provider, model, and status.", []string{"provider", "model", "status"})
	llmTokens           = newCounter("tuvi_llm_tokens_total", "LLM token usage by provider, model, token type, and estimate status.", []string{"provider", "model", "type", "estimated"})
	llmRateLimitGauge   = newGauge("tuvi_llm_rate_limit_remaining", "Latest observed LLM rate-limit remaining value.", []string{"provider", "model", "status"})
	llmRateResetGauge   = newGauge("tuvi_llm_rate_limit_reset_seconds", "Latest observed LLM rate-limit reset window in seconds.", []string{"provider", "model", "status"})
)

func ObserveHTTPRequest(method, route, status string, seconds float64) {
	httpRequestDuration.Observe(seconds, method, route, status)
}

func ObserveMCPTool(tool, status string, seconds float64) {
	mcpToolDuration.Observe(seconds, tool, status)
}

func ObserveAlgorithm(operation, status string, seconds float64) {
	algorithmDuration.Observe(seconds, operation, status)
}

func ObservePostgres(operation, status string, seconds float64) {
	postgresDuration.Observe(seconds, operation, status)
}

type LLMUsageObservation struct {
	ProviderID            string
	ModelID               string
	Status                string
	PromptTokens          int
	CompletionTokens      int
	ReasoningTokens       int
	CachedInputTokens     int
	TotalTokens           int
	Estimated             bool
	RateLimitRemaining    int
	RateLimitResetSeconds int
}

func ObserveLLMUsage(obs LLMUsageObservation) {
	provider := metricLabelOrUnknown(obs.ProviderID)
	model := metricLabelOrUnknown(obs.ModelID)
	status := metricLabelOrUnknown(obs.Status)
	estimated := strconv.FormatBool(obs.Estimated)
	llmRequests.Add(1, provider, model, status)
	llmTokens.Add(float64(nonNegative(obs.PromptTokens)), provider, model, "prompt", estimated)
	llmTokens.Add(float64(nonNegative(obs.CompletionTokens)), provider, model, "completion", estimated)
	llmTokens.Add(float64(nonNegative(obs.ReasoningTokens)), provider, model, "reasoning", estimated)
	llmTokens.Add(float64(nonNegative(obs.CachedInputTokens)), provider, model, "cached_input", estimated)
	llmTokens.Add(float64(nonNegative(obs.TotalTokens)), provider, model, "total", estimated)
	if obs.RateLimitRemaining > 0 {
		llmRateLimitGauge.Set(float64(obs.RateLimitRemaining), provider, model, status)
	}
	if obs.RateLimitResetSeconds > 0 {
		llmRateResetGauge.Set(float64(obs.RateLimitResetSeconds), provider, model, status)
	}
}

func Status(err error) string {
	if err != nil {
		return "error"
	}
	return "ok"
}

func Since(started time.Time) float64 {
	return time.Since(started).Seconds()
}

func WritePrometheus(w io.Writer) {
	httpRequestDuration.WritePrometheus(w)
	mcpToolDuration.WritePrometheus(w)
	algorithmDuration.WritePrometheus(w)
	postgresDuration.WritePrometheus(w)
	llmRequests.WritePrometheus(w)
	llmTokens.WritePrometheus(w)
	llmRateLimitGauge.WritePrometheus(w)
	llmRateResetGauge.WritePrometheus(w)
	writeProcessMetrics(w)
}

type histogram struct {
	name       string
	help       string
	labelNames []string
	buckets    []float64
	mu         sync.Mutex
	series     map[string]*histogramSeries
}

type histogramSeries struct {
	labels []string
	counts []uint64
	count  uint64
	sum    float64
}

func newHistogram(name, help string, labels []string, buckets []float64) *histogram {
	sortedBuckets := append([]float64(nil), buckets...)
	sort.Float64s(sortedBuckets)
	return &histogram{name: name, help: help, labelNames: labels, buckets: sortedBuckets, series: map[string]*histogramSeries{}}
}

func (h *histogram) Observe(value float64, labels ...string) {
	if len(labels) != len(h.labelNames) {
		return
	}
	if value < 0 {
		value = 0
	}
	key := strings.Join(labels, "\xff")
	h.mu.Lock()
	defer h.mu.Unlock()
	series := h.series[key]
	if series == nil {
		series = &histogramSeries{labels: append([]string(nil), labels...), counts: make([]uint64, len(h.buckets))}
		h.series[key] = series
	}
	for i, bucket := range h.buckets {
		if value <= bucket {
			series.counts[i]++
		}
	}
	series.count++
	series.sum += value
}

func (h *histogram) WritePrometheus(w io.Writer) {
	h.mu.Lock()
	names := append([]string(nil), h.labelNames...)
	buckets := append([]float64(nil), h.buckets...)
	snapshot := make([]*histogramSeries, 0, len(h.series))
	for _, series := range h.series {
		copySeries := &histogramSeries{
			labels: append([]string(nil), series.labels...),
			counts: append([]uint64(nil), series.counts...),
			count:  series.count,
			sum:    series.sum,
		}
		snapshot = append(snapshot, copySeries)
	}
	h.mu.Unlock()

	sort.Slice(snapshot, func(i, j int) bool {
		return strings.Join(snapshot[i].labels, "\xff") < strings.Join(snapshot[j].labels, "\xff")
	})
	_, _ = fmt.Fprintf(w, "# HELP %s %s\n", h.name, h.help)
	_, _ = fmt.Fprintf(w, "# TYPE %s histogram\n", h.name)
	for _, series := range snapshot {
		for i, bucket := range buckets {
			_, _ = fmt.Fprintf(w, "%s_bucket{%s,le=%q} %d\n", h.name, labels(names, series.labels), formatBucket(bucket), series.counts[i])
		}
		_, _ = fmt.Fprintf(w, "%s_bucket{%s,le=\"+Inf\"} %d\n", h.name, labels(names, series.labels), series.count)
		_, _ = fmt.Fprintf(w, "%s_sum{%s} %.9f\n", h.name, labels(names, series.labels), series.sum)
		_, _ = fmt.Fprintf(w, "%s_count{%s} %d\n", h.name, labels(names, series.labels), series.count)
	}
}

type counter struct {
	name       string
	help       string
	labelNames []string
	mu         sync.Mutex
	series     map[string]*metricSeries
}

type gauge struct {
	name       string
	help       string
	labelNames []string
	mu         sync.Mutex
	series     map[string]*metricSeries
}

type metricSeries struct {
	labels []string
	value  float64
}

func newCounter(name, help string, labels []string) *counter {
	return &counter{name: name, help: help, labelNames: labels, series: map[string]*metricSeries{}}
}

func (c *counter) Add(value float64, labels ...string) {
	if len(labels) != len(c.labelNames) {
		return
	}
	if value < 0 {
		value = 0
	}
	key := strings.Join(labels, "\xff")
	c.mu.Lock()
	defer c.mu.Unlock()
	series := c.series[key]
	if series == nil {
		series = &metricSeries{labels: append([]string(nil), labels...)}
		c.series[key] = series
	}
	series.value += value
}

func (c *counter) WritePrometheus(w io.Writer) {
	snapshot := c.snapshot()
	_, _ = fmt.Fprintf(w, "# HELP %s %s\n", c.name, c.help)
	_, _ = fmt.Fprintf(w, "# TYPE %s counter\n", c.name)
	for _, series := range snapshot {
		_, _ = fmt.Fprintf(w, "%s{%s} %.9f\n", c.name, labels(c.labelNames, series.labels), series.value)
	}
}

func (c *counter) snapshot() []*metricSeries {
	c.mu.Lock()
	snapshot := make([]*metricSeries, 0, len(c.series))
	for _, series := range c.series {
		snapshot = append(snapshot, &metricSeries{labels: append([]string(nil), series.labels...), value: series.value})
	}
	c.mu.Unlock()
	sort.Slice(snapshot, func(i, j int) bool {
		return strings.Join(snapshot[i].labels, "\xff") < strings.Join(snapshot[j].labels, "\xff")
	})
	return snapshot
}

func newGauge(name, help string, labels []string) *gauge {
	return &gauge{name: name, help: help, labelNames: labels, series: map[string]*metricSeries{}}
}

func (g *gauge) Set(value float64, labels ...string) {
	if len(labels) != len(g.labelNames) {
		return
	}
	if value < 0 {
		value = 0
	}
	key := strings.Join(labels, "\xff")
	g.mu.Lock()
	defer g.mu.Unlock()
	series := g.series[key]
	if series == nil {
		series = &metricSeries{labels: append([]string(nil), labels...)}
		g.series[key] = series
	}
	series.value = value
}

func (g *gauge) WritePrometheus(w io.Writer) {
	snapshot := g.snapshot()
	_, _ = fmt.Fprintf(w, "# HELP %s %s\n", g.name, g.help)
	_, _ = fmt.Fprintf(w, "# TYPE %s gauge\n", g.name)
	for _, series := range snapshot {
		_, _ = fmt.Fprintf(w, "%s{%s} %.9f\n", g.name, labels(g.labelNames, series.labels), series.value)
	}
}

func (g *gauge) snapshot() []*metricSeries {
	g.mu.Lock()
	snapshot := make([]*metricSeries, 0, len(g.series))
	for _, series := range g.series {
		snapshot = append(snapshot, &metricSeries{labels: append([]string(nil), series.labels...), value: series.value})
	}
	g.mu.Unlock()
	sort.Slice(snapshot, func(i, j int) bool {
		return strings.Join(snapshot[i].labels, "\xff") < strings.Join(snapshot[j].labels, "\xff")
	})
	return snapshot
}

func labels(names, values []string) string {
	parts := make([]string, 0, len(names))
	for i, name := range names {
		parts = append(parts, name+"="+quoteLabel(values[i]))
	}
	return strings.Join(parts, ",")
}

func quoteLabel(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func formatBucket(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

func metricLabelOrUnknown(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "unknown"
	}
	return value
}

func nonNegative(value int) int {
	if value < 0 {
		return 0
	}
	return value
}

func writeProcessMetrics(w io.Writer) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	_, _ = fmt.Fprintf(w, "# HELP tuvi_process_memory_bytes Go process memory gauges.\n")
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_process_memory_bytes gauge\n")
	_, _ = fmt.Fprintf(w, "tuvi_process_memory_bytes{type=\"alloc\"} %d\n", mem.Alloc)
	_, _ = fmt.Fprintf(w, "tuvi_process_memory_bytes{type=\"sys\"} %d\n", mem.Sys)
	_, _ = fmt.Fprintf(w, "tuvi_process_memory_bytes{type=\"heap_alloc\"} %d\n", mem.HeapAlloc)
	_, _ = fmt.Fprintf(w, "tuvi_process_memory_bytes{type=\"heap_inuse\"} %d\n", mem.HeapInuse)
	_, _ = fmt.Fprintf(w, "tuvi_process_memory_bytes{type=\"stack_inuse\"} %d\n", mem.StackInuse)
	_, _ = fmt.Fprintf(w, "# HELP tuvi_process_goroutines Go goroutine count.\n")
	_, _ = fmt.Fprintf(w, "# TYPE tuvi_process_goroutines gauge\n")
	_, _ = fmt.Fprintf(w, "tuvi_process_goroutines %d\n", runtime.NumGoroutine())

	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err == nil {
		user := float64(usage.Utime.Sec) + float64(usage.Utime.Usec)/1e6
		system := float64(usage.Stime.Sec) + float64(usage.Stime.Usec)/1e6
		_, _ = fmt.Fprintf(w, "# HELP tuvi_process_cpu_seconds_total Process CPU seconds by mode.\n")
		_, _ = fmt.Fprintf(w, "# TYPE tuvi_process_cpu_seconds_total counter\n")
		_, _ = fmt.Fprintf(w, "tuvi_process_cpu_seconds_total{mode=\"user\"} %.6f\n", user)
		_, _ = fmt.Fprintf(w, "tuvi_process_cpu_seconds_total{mode=\"system\"} %.6f\n", system)
	}
}
