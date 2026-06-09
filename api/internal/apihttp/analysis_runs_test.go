package apihttp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"tuvi/internal/analysis"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func TestAnalyzeQuestionRunsBaselinePreflightBeforeAgent(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{{Type: analysis.EventDelta, Text: "Career answer."}}}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&topic=career&year=2026&question=How%20is%20career%20in%202026")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "event: state")
	require.Contains(t, text, "event: memory_update")
	require.Contains(t, text, "baseline.overview")
	require.Contains(t, text, "palace.career.natal")
	require.Contains(t, text, "event: validation")
	require.Contains(t, text, "Career answer.")

	fake.mu.Lock()
	require.Len(t, fake.requests, 1)
	require.Equal(t, "How is career in 2026", fake.requests[0].Question)
	require.Equal(t, "career", fake.requests[0].Topic)
	require.Contains(t, fake.requests[0].Prompt, "reading_context.get")
	require.Contains(t, fake.requests[0].Prompt, "MCP chart birth arguments")
	require.Contains(t, fake.requests[0].Prompt, "calendar: lunar")
	require.Contains(t, fake.requests[0].Prompt, "birth_date_solar: false")
	require.Contains(t, fake.requests[0].Prompt, "tuvi_chart_reading_context_get")
	fake.mu.Unlock()

	baseline, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, Scope: "baseline.overview", Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.NotEmpty(t, baseline)
	career, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, EntityAddr: "palace:career", Scope: "palace.career.natal", Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.NotEmpty(t, career)
	history, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, EntityAddr: "chart", Scope: "history.reading", Time: project.TimeCoord{Year: 2026}, Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Equal(t, "How is career in 2026", history[0].Title)
	require.Contains(t, history[0].Markdown, "Career answer.")
}

func TestAnalyzeQuestionPersistsSafeTrace(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{
		{Type: analysis.EventThinking, Text: "raw chain-of-thought should not be stored"},
		{Type: analysis.EventToolCall, Tool: &analysis.ToolEvent{
			Name:  "tuvi_chart_transforms_get",
			State: "running",
			Input: json.RawMessage(`{"source":"palace_stem","role":"self","question":"abc\u0000def"}`),
		}},
		{Type: analysis.EventToolResult, Tool: &analysis.ToolEvent{
			Name:   "tuvi_chart_transforms_get",
			State:  "completed",
			Output: json.RawMessage(`{"lines":[]}`),
		}},
		{Type: analysis.EventDelta, Text: "Trace answer."},
	}}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&question=Trace%20test")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	_, err = io.ReadAll(res.Body)
	require.NoError(t, err)

	history, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, EntityAddr: "chart", Scope: "history.reading", Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Contains(t, history[0].Markdown, "Trace answer.")
	require.NotContains(t, string(history[0].Trace), "chain-of-thought")
	require.NotContains(t, string(history[0].Trace), "\x00")

	var trace struct {
		Source           string                   `json:"source"`
		PromptVersion    string                   `json:"prompt_version"`
		Events           []map[string]interface{} `json:"events"`
		StreamDeltaChars int                      `json:"stream_delta_chars"`
		OutputChars      int                      `json:"output_chars"`
	}
	require.NoError(t, json.Unmarshal(history[0].Trace, &trace))
	require.Equal(t, "apihttp.durable_run", trace.Source)
	require.Equal(t, analysis.SystemPromptVersion, trace.PromptVersion)
	require.Equal(t, len([]rune("Trace answer.")), trace.StreamDeltaChars)
	require.Equal(t, len([]rune("Trace answer.")), trace.OutputChars)

	foundCall := false
	foundResult := false
	for _, event := range trace.Events {
		if event["tool"] != "tuvi_chart_transforms_get" {
			continue
		}
		switch event["type"] {
		case string(analysis.EventToolCall):
			foundCall = true
			input, ok := event["input"].(map[string]interface{})
			require.True(t, ok)
			require.Equal(t, "palace_stem", input["source"])
			require.Equal(t, "abcdef", input["question"])
		case string(analysis.EventToolResult):
			foundResult = true
			output, ok := event["output"].(map[string]interface{})
			require.True(t, ok)
			require.Contains(t, output, "lines")
		}
	}
	require.True(t, foundCall)
	require.True(t, foundResult)
}

func TestAnalyzeQuestionFailsWhenMCPToolIsNotConnected(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	runRepo := store.NewMemoryAnalysisRunRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{
		{Type: analysis.EventDelta, Text: "Partial answer should not persist."},
		{Type: analysis.EventToolResult, Tool: &analysis.ToolEvent{
			Name:   "tuvi_chart_analysis_get",
			State:  "error",
			Output: json.RawMessage(`"Not connected"`),
		}},
		{Type: analysis.EventDelta, Text: "More degraded answer."},
	}}
	srv := NewServerWithAnalysisRuns(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, runRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&question=Tool%20failure")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "event: tool_result")
	require.Contains(t, text, "event: error")
	require.Contains(t, strings.ToLower(text), "not connected")
	require.Contains(t, text, "event: done")
	require.NotContains(t, text, "More degraded answer.")

	runs, err := runRepo.ListAnalysisRuns(context.Background(), store.AnalysisRunsQuery{ChartID: created.ID})
	require.NoError(t, err)
	require.Len(t, runs, 1)
	require.Equal(t, store.AnalysisRunError, runs[0].Status)

	history, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, Scope: "history.reading", Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.Empty(t, history)
}

func TestAnalyzeQuestionReturnsAgentErrorWithoutPersistingEmptyFinal(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	runRepo := store.NewMemoryAnalysisRunRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{
		{Type: analysis.EventError, Text: "OpenCode agent error: The usage limit has been reached (HTTP 429)."},
	}}
	srv := NewServerWithAnalysisRuns(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, runRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&question=Agent%20failure")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "event: error")
	require.Contains(t, text, "usage limit")
	require.Contains(t, text, "event: done")

	runs, err := runRepo.ListAnalysisRuns(context.Background(), store.AnalysisRunsQuery{ChartID: created.ID})
	require.NoError(t, err)
	require.Len(t, runs, 1)
	require.Equal(t, store.AnalysisRunError, runs[0].Status)
	require.Contains(t, runs[0].Error, "usage limit")

	history, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, Scope: "history.reading", Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.Empty(t, history)
}

func TestAnalyzeQuestionPersistsUsageEvents(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	runRepo := store.NewMemoryAnalysisRunRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{
		{Type: analysis.EventUsage, Usage: &analysis.UsageEvent{
			ProviderID:            "openai",
			ModelID:               "gpt-5.5",
			Status:                "ok",
			PromptTokens:          100,
			CompletionTokens:      40,
			ReasoningTokens:       10,
			TotalTokens:           150,
			RateLimitRemaining:    900,
			RateLimitResetSeconds: 60,
		}},
		{Type: analysis.EventDelta, Text: "Usage answer."},
	}}
	srv := NewServerWithAnalysisRuns(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, runRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&question=Usage%20test")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Contains(t, string(body), "Usage answer.")
	require.Contains(t, string(body), "event: done")

	runs, err := runRepo.ListAnalysisRuns(context.Background(), store.AnalysisRunsQuery{ChartID: created.ID})
	require.NoError(t, err)
	require.Len(t, runs, 1)
	usageEvents, err := runRepo.ListLLMUsageEvents(context.Background(), store.LLMUsageEventsQuery{RunID: runs[0].ID})
	require.NoError(t, err)
	require.Len(t, usageEvents, 1)
	require.Equal(t, 150, usageEvents[0].TotalTokens)
	require.Equal(t, 900, usageEvents[0].RateLimitRemaining)
}

func TestAnalyzeQuestionFlushesBaselineBeforeAgentCompletes(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	release := make(chan struct{})
	fake := &fakeAnalyzer{
		wait:   release,
		events: []analysis.Event{{Type: analysis.EventDelta, Text: "Career answer."}},
	}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	url := ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&topic=career&year=2026&question=How%20is%20career%20in%202026"
	responses := make(chan *http.Response, 1)
	errors := make(chan error, 1)
	go func() {
		res, err := http.Get(url)
		if err != nil {
			errors <- err
			return
		}
		responses <- res
	}()

	var res *http.Response
	select {
	case res = <-responses:
	case err := <-errors:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("question analysis did not flush baseline SSE before analyzer completed")
	}
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Contains(t, res.Header.Get("Content-Type"), "text/event-stream")

	close(release)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "event: state")
	require.Contains(t, text, "event: memory_update")
}

func TestAnalysisRunReplaysAfterOriginalConnectionIsGone(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{{Type: analysis.EventDelta, Text: "Replay answer."}}}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	body := bytes.NewReader([]byte(`{"scope":"reading","entity":"chart","question":"Replay test","topic":"general"}`))
	res, err := http.Post(ts.URL+"/v1/charts/"+created.ID+"/analysis-runs", "application/json", body)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var createdRun analysisRunResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&createdRun))
	require.NotEmpty(t, createdRun.Run.ID)

	require.Eventually(t, func() bool {
		runRes, err := http.Get(ts.URL + "/v1/analysis-runs/" + createdRun.Run.ID)
		if err != nil {
			return false
		}
		defer runRes.Body.Close()
		var payload analysisRunResponse
		if json.NewDecoder(runRes.Body).Decode(&payload) != nil {
			return false
		}
		return payload.Run.Status == store.AnalysisRunDone
	}, 2*time.Second, 25*time.Millisecond)

	stream, err := http.Get(ts.URL + "/v1/analysis-runs/" + createdRun.Run.ID + "/stream?after=0")
	require.NoError(t, err)
	defer stream.Body.Close()
	require.Equal(t, http.StatusOK, stream.StatusCode)
	streamBody, err := io.ReadAll(stream.Body)
	require.NoError(t, err)
	text := string(streamBody)
	require.Contains(t, text, "id: ")
	require.Contains(t, text, `"seq"`)
	require.Contains(t, text, "Replay answer.")
	require.Contains(t, text, "event: done")

	replayed, err := http.Get(ts.URL + "/v1/analysis-runs/" + createdRun.Run.ID + "/stream?after=47")
	require.NoError(t, err)
	defer replayed.Body.Close()
	replayedBody, err := io.ReadAll(replayed.Body)
	require.NoError(t, err)
	require.NotContains(t, string(replayedBody), `"seq":1`)
}

func TestAnalysisRunWorkerCapacityStartsAtMostThreeRuns(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	runRepo := store.NewMemoryAnalysisRunRepository()
	fake := newBlockingCapacityAnalyzer()
	srv := NewServerWithAnalysisRuns(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, runRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	for i := 0; i < 5; i++ {
		body := bytes.NewReader([]byte(`{"scope":"reading","entity":"chart","question":"Capacity test ` + string(rune('A'+i)) + `","topic":"general"}`))
		res, err := http.Post(ts.URL+"/v1/charts/"+created.ID+"/analysis-runs", "application/json", body)
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, res.StatusCode)
		_ = res.Body.Close()
	}

	require.Eventually(t, func() bool {
		return fake.calls.Load() == 3
	}, 2*time.Second, 25*time.Millisecond)
	time.Sleep(150 * time.Millisecond)
	require.Equal(t, int64(3), fake.calls.Load())
	require.LessOrEqual(t, fake.peak.Load(), int64(3))

	depth, err := runRepo.AnalysisRunQueueDepth(context.Background())
	require.NoError(t, err)
	require.Equal(t, 2, depth.Queued)
	require.Equal(t, 3, depth.Running)

	close(fake.release)
	require.Eventually(t, func() bool {
		runs, err := runRepo.ListAnalysisRuns(context.Background(), store.AnalysisRunsQuery{ChartID: created.ID})
		if err != nil {
			return false
		}
		done := 0
		for _, run := range runs {
			if run.Status == store.AnalysisRunDone {
				done++
			}
		}
		return done == 5
	}, 3*time.Second, 25*time.Millisecond)
	require.LessOrEqual(t, fake.peak.Load(), int64(3))
}

func TestAnalyzeQuestionReusesExpiredRunningRunAfterRestart(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	runRepo := store.NewMemoryAnalysisRunRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{{Type: analysis.EventDelta, Text: "Recovered answer."}}}
	srv := NewServerWithAnalysisRuns(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, runRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	record, ok, err := repo.GetChart(context.Background(), created.ID, "")
	require.NoError(t, err)
	require.True(t, ok)
	question := "Restart recovery"
	questionHash := sha256.Sum256([]byte(question))
	requestKey := store.AnalysisSignature(store.AnalysisSignatureInput{
		ChartID:       record.ID,
		EntityAddr:    "chart",
		Scope:         "reading",
		Locale:        "vi",
		ConventionRev: string(record.Convention),
		EngineVersion: "m4",
		PromptVersion: analysis.SystemPromptVersion,
		GraphHash:     record.BuildHash,
		Extra:         map[string]string{"question": hex.EncodeToString(questionHash[:8])},
	})
	stale, err := runRepo.CreateAnalysisRun(context.Background(), store.AnalysisRunInput{
		ID:         "stale-run",
		ChartID:    created.ID,
		EntityAddr: "chart",
		Scope:      "reading",
		Question:   question,
		Topic:      "general",
		RequestKey: requestKey,
		Status:     store.AnalysisRunQueued,
	})
	require.NoError(t, err)
	_, err = runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{
		ID:       stale.ID,
		Status:   store.AnalysisRunRunning,
		WorkerID: "dead-worker",
		LeaseFor: time.Minute,
		Now:      time.Now().UTC().Add(-2 * time.Minute),
	})
	require.NoError(t, err)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&topic=general&question=Restart%20recovery")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Contains(t, string(body), "Recovered answer.")
	require.Contains(t, string(body), "event: done")

	runs, err := runRepo.ListAnalysisRuns(context.Background(), store.AnalysisRunsQuery{ChartID: created.ID})
	require.NoError(t, err)
	require.Len(t, runs, 1)
	require.Equal(t, stale.ID, runs[0].ID)
	require.Equal(t, store.AnalysisRunDone, runs[0].Status)
	require.Equal(t, 2, runs[0].Attempts)
}

func TestAnalysisRunStreamRestartsStaleRunningRunWithoutLease(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	runRepo := store.NewMemoryAnalysisRunRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{{Type: analysis.EventDelta, Text: "Recovered stream answer."}}}
	srv := NewServerWithAnalysisRuns(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, runRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	stale, err := runRepo.CreateAnalysisRun(context.Background(), store.AnalysisRunInput{
		ID:         "stale-stream-run",
		ChartID:    created.ID,
		EntityAddr: "chart",
		Scope:      "reading",
		Question:   "lá này có hạn ly hôn ko?",
		Topic:      "general",
		RequestKey: "stale-stream-key",
		Status:     store.AnalysisRunQueued,
	})
	require.NoError(t, err)
	_, err = runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{
		ID:     stale.ID,
		Status: store.AnalysisRunRunning,
		Now:    time.Now().UTC().Add(-2 * time.Minute),
	})
	require.NoError(t, err)

	client := &http.Client{Timeout: 2 * time.Second}
	stream, err := client.Get(ts.URL + "/v1/analysis-runs/" + stale.ID + "/stream?after=0")
	require.NoError(t, err)
	defer stream.Body.Close()
	require.Equal(t, http.StatusOK, stream.StatusCode)
	body, err := io.ReadAll(stream.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "Recovered stream answer.")
	require.Contains(t, text, "event: done")

	run, ok, err := runRepo.GetAnalysisRun(context.Background(), stale.ID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, store.AnalysisRunDone, run.Status)
	require.Equal(t, 1, run.Attempts)
}

func TestCreateAnalysisRunLinksPendingAssistantMessageBeforeCompletion(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	runRepo := store.NewMemoryAnalysisRunRepository()
	conversationRepo := store.NewMemoryAnalysisConversationRepository()
	fake := newBlockingCapacityAnalyzer()
	t.Cleanup(func() { close(fake.release) })
	srv := NewServerWithConversationStore(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, runRepo, conversationRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	conversation, err := conversationRepo.CreateConversation(context.Background(), store.AnalysisConversationInput{
		ID:         "conv-private-reconnect",
		ChartID:    created.ID,
		EntityAddr: "chart",
		Target:     "chart",
		Title:      "lá này có hạn ly hôn ko?",
		Status:     store.AnalysisConversationActive,
	})
	require.NoError(t, err)
	_, err = conversationRepo.CreateMessage(context.Background(), store.AnalysisMessageInput{
		ID:             "msg-user-private-reconnect",
		ConversationID: conversation.ID,
		Role:           store.AnalysisMessageRoleUser,
		Title:          "Bạn hỏi",
		Markdown:       "lá này có hạn ly hôn ko?",
		Status:         store.AnalysisMessageFinal,
	})
	require.NoError(t, err)
	assistant, err := conversationRepo.CreateMessage(context.Background(), store.AnalysisMessageInput{
		ID:             "msg-assistant-private-reconnect",
		ConversationID: conversation.ID,
		Role:           store.AnalysisMessageRoleAssistant,
		Title:          "lá này có hạn ly hôn ko?",
		Status:         store.AnalysisMessagePending,
	})
	require.NoError(t, err)

	res, err := http.Post(ts.URL+"/v1/charts/"+created.ID+"/analysis-runs", "application/json", strings.NewReader(`{
		"scope":"reading",
		"entity":"chart",
		"question":"lá này có hạn ly hôn ko?",
		"topic":"custom",
		"conversation_id":"conv-private-reconnect",
		"assistant_message_id":"msg-assistant-private-reconnect"
	}`))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var createdRun struct {
		Run store.AnalysisRun `json:"run"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&createdRun))
	require.NotEmpty(t, createdRun.Run.ID)

	messages, err := conversationRepo.ListMessages(context.Background(), store.AnalysisMessagesQuery{ConversationID: conversation.ID, Limit: 10})
	require.NoError(t, err)
	var persistedAssistant store.AnalysisMessage
	for _, message := range messages {
		if message.ID == assistant.ID {
			persistedAssistant = message
			break
		}
	}
	require.Equal(t, assistant.ID, persistedAssistant.ID)
	require.Equal(t, store.AnalysisMessagePending, persistedAssistant.Status)
	require.Equal(t, createdRun.Run.ID, persistedAssistant.RunID)
}

func TestAnalysisRunStreamRestartsStalledRunningRunWithUnexpiredLease(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	runRepo := store.NewMemoryAnalysisRunRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{{Type: analysis.EventDelta, Text: "Recovered leased stream answer."}}}
	srv := NewServerWithAnalysisRuns(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, runRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	stalled, err := runRepo.CreateAnalysisRun(context.Background(), store.AnalysisRunInput{
		ID:         "stalled-stream-run",
		ChartID:    created.ID,
		EntityAddr: "chart",
		Scope:      "reading",
		Question:   "lá này có hạn ly hôn ko?",
		Topic:      "general",
		RequestKey: "stalled-stream-key",
		Status:     store.AnalysisRunQueued,
	})
	require.NoError(t, err)
	_, err = runRepo.UpdateAnalysisRunStatus(context.Background(), store.AnalysisRunStatusInput{
		ID:       stalled.ID,
		Status:   store.AnalysisRunRunning,
		WorkerID: "api:stalled-stream-run",
		LeaseFor: 2 * time.Hour,
		Now:      time.Now().UTC().Add(-5 * time.Minute),
	})
	require.NoError(t, err)

	client := &http.Client{Timeout: 2 * time.Second}
	stream, err := client.Get(ts.URL + "/v1/analysis-runs/" + stalled.ID + "/stream?after=0")
	require.NoError(t, err)
	defer stream.Body.Close()
	require.Equal(t, http.StatusOK, stream.StatusCode)
	body, err := io.ReadAll(stream.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "Recovered leased stream answer.")
	require.Contains(t, text, "event: done")

	run, ok, err := runRepo.GetAnalysisRun(context.Background(), stalled.ID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, store.AnalysisRunDone, run.Status)
	require.Equal(t, 2, run.Attempts)
}

type blockingCapacityAnalyzer struct {
	calls   atomic.Int64
	active  atomic.Int64
	peak    atomic.Int64
	release chan struct{}
}

func newBlockingCapacityAnalyzer() *blockingCapacityAnalyzer {
	return &blockingCapacityAnalyzer{release: make(chan struct{})}
}

func (a *blockingCapacityAnalyzer) Analyze(ctx context.Context, req analysis.Request) (<-chan analysis.Event, error) {
	a.calls.Add(1)
	active := a.active.Add(1)
	for {
		peak := a.peak.Load()
		if active <= peak || a.peak.CompareAndSwap(peak, active) {
			break
		}
	}
	out := make(chan analysis.Event)
	go func() {
		defer close(out)
		defer a.active.Add(-1)
		select {
		case <-a.release:
			out <- analysis.Event{Type: analysis.EventDelta, Text: "Capacity answer."}
		case <-ctx.Done():
			out <- analysis.Event{Type: analysis.EventError, Text: ctx.Err().Error()}
		}
	}()
	return out, nil
}
