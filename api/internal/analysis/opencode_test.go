package analysis

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/project"
)

func TestNormalizeOpencodePartsMapsTextAndToolEventsWithoutRawReasoning(t *testing.T) {
	events := NormalizeOpencodeParts([]OpencodePart{
		{Type: "reasoning", Text: "checking chart"},
		{Type: "tool", Tool: "graph.get", State: "call", Input: json.RawMessage(`{"chart_id":"chart-a"}`)},
		{Type: "tool", Tool: "graph.get", State: "result", Output: json.RawMessage(`{"ok":true}`)},
		{Type: "text", Text: "Mệnh nổi bật."},
	})

	require.Equal(t, []EventType{
		EventToolCall,
		EventToolResult,
		EventDelta,
	}, []EventType{events[0].Type, events[1].Type, events[2].Type})
	require.Equal(t, "graph.get", events[0].Tool.Name)
	require.JSONEq(t, `{"chart_id":"chart-a"}`, string(events[0].Tool.Input))
	require.JSONEq(t, `{"ok":true}`, string(events[1].Tool.Output))
	require.Equal(t, "Mệnh nổi bật.", events[2].Text)
}

func TestOpencodeAnalyzerCreatesSessionAndPrompts(t *testing.T) {
	var mu sync.Mutex
	seen := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()

		switch r.Method + " " + r.URL.Path {
		case "POST /session":
			writeJSON(t, w, map[string]any{"id": "sess-1"})
		case "POST /session/sess-1/message":
			var body map[string]any
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			require.Contains(t, body["system"], "Tử Vi Đẩu Số analysis agent")
			require.Contains(t, body["system"], "analysis.validate")
			parts := body["parts"].([]any)
			require.Contains(t, parts[0].(map[string]any)["text"], "palace:self")
			require.Contains(t, parts[0].(map[string]any)["text"], "Analyze palace:self")
			writeJSON(t, w, map[string]any{
				"parts": []map[string]any{
					{"type": "reasoning", "text": "checking graph"},
					{"type": "text", "text": "Cung Mệnh có điểm nhấn."},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	analyzer := NewOpencodeAnalyzer(OpencodeConfig{
		BaseURL: server.URL,
		Model:   Model{ProviderID: "openai", ModelID: "gpt-5"},
		Client:  server.Client(),
	})
	events, err := analyzer.Analyze(context.Background(), Request{
		ChartID:    "chart-a",
		EntityAddr: "palace:self",
		Scope:      "palace",
		Time:       project.TimeCoord{Year: 2026},
		Prompt:     "Analyze palace:self",
	})
	require.NoError(t, err)

	collected := collectEvents(t, events)
	require.Equal(t, []EventType{EventDelta, EventUsage, EventDone}, eventTypes(collected))
	require.Equal(t, "Cung Mệnh có điểm nhấn.", collected[0].Text)
	require.True(t, collected[1].Usage.Estimated)
	require.Equal(t, "openai", collected[1].Usage.ProviderID)
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, []string{"POST /session", "GET /event", "POST /session/sess-1/message"}, seen)
}

func TestOpencodeAnalyzerStreamsEventToolProgress(t *testing.T) {
	eventReady := make(chan struct{})
	promptStarted := make(chan struct{})
	eventsSent := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /session":
			writeJSON(t, w, map[string]any{"id": "sess-1"})
		case "GET /event":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			fmt.Fprint(w, "data: {\"id\":\"evt-ready\",\"type\":\"server.connected\",\"properties\":{}}\n\n")
			flusher.Flush()
			close(eventReady)
			<-promptStarted
			writeOpenCodeEvent(t, w, "message.part.updated", map[string]any{
				"sessionID": "sess-1",
				"time":      1,
				"part": map[string]any{
					"id":        "prt-tool",
					"sessionID": "sess-1",
					"messageID": "msg-1",
					"type":      "tool",
					"callID":    "call-1",
					"tool":      "tuvi_chart_overview_get",
					"state": map[string]any{
						"status": "running",
						"input":  map[string]any{"chart_id": "chart-a"},
						"time":   map[string]any{"start": 1},
					},
				},
			})
			writeOpenCodeEvent(t, w, "message.part.updated", map[string]any{
				"sessionID": "sess-1",
				"time":      2,
				"part": map[string]any{
					"id":        "prt-tool",
					"sessionID": "sess-1",
					"messageID": "msg-1",
					"type":      "tool",
					"callID":    "call-1",
					"tool":      "tuvi_chart_overview_get",
					"state": map[string]any{
						"status":   "completed",
						"input":    map[string]any{"chart_id": "chart-a"},
						"output":   "{}",
						"title":    "overview.get",
						"metadata": map[string]any{},
						"time":     map[string]any{"start": 1, "end": 2},
					},
				},
			})
			writeOpenCodeEvent(t, w, "message.part.updated", map[string]any{
				"sessionID": "sess-1",
				"time":      3,
				"part": map[string]any{
					"id":        "prt-text",
					"sessionID": "sess-1",
					"messageID": "msg-1",
					"type":      "text",
					"text":      "",
				},
			})
			writeOpenCodeEvent(t, w, "message.part.delta", map[string]any{
				"sessionID": "sess-1",
				"messageID": "msg-1",
				"partID":    "prt-text",
				"field":     "text",
				"delta":     "Live answer.",
			})
			flusher.Flush()
			close(eventsSent)
		case "POST /session/sess-1/message":
			<-eventReady
			close(promptStarted)
			<-eventsSent
			writeJSON(t, w, map[string]any{
				"parts": []map[string]any{{"type": "text", "text": "Duplicate final answer."}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	analyzer := NewOpencodeAnalyzer(OpencodeConfig{BaseURL: server.URL, Client: server.Client()})
	events, err := analyzer.Analyze(context.Background(), Request{ChartID: "chart-a", EntityAddr: "chart", Prompt: "Analyze chart"})
	require.NoError(t, err)

	collected := collectEvents(t, events)
	require.Equal(t, []EventType{EventToolCall, EventToolResult, EventDelta, EventUsage, EventDone}, eventTypes(collected))
	require.Equal(t, "tuvi_chart_overview_get", collected[0].Tool.Name)
	require.Equal(t, "running", collected[0].Tool.State)
	require.JSONEq(t, `{"chart_id":"chart-a"}`, string(collected[0].Tool.Input))
	require.Equal(t, "tuvi_chart_overview_get", collected[1].Tool.Name)
	require.Equal(t, "completed", collected[1].Tool.State)
	require.Equal(t, "Live answer.", collected[2].Text)
	require.True(t, collected[3].Usage.Estimated)
}

func TestOpencodeAnalyzerReturnsSessionErrorWhilePromptRequestIsOpen(t *testing.T) {
	eventReady := make(chan struct{})
	promptStarted := make(chan struct{})
	releasePrompt := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /session":
			writeJSON(t, w, map[string]any{"id": "sess-1"})
		case "GET /event":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			fmt.Fprint(w, "data: {\"id\":\"evt-ready\",\"type\":\"server.connected\",\"properties\":{}}\n\n")
			flusher.Flush()
			close(eventReady)
			<-promptStarted
			writeOpenCodeEvent(t, w, "session.error", map[string]any{
				"sessionID": "sess-1",
				"error": map[string]any{
					"name": "APIError",
					"data": map[string]any{
						"message":    "The usage limit has been reached",
						"statusCode": 429,
					},
				},
			})
			flusher.Flush()
		case "POST /session/sess-1/message":
			<-eventReady
			close(promptStarted)
			select {
			case <-r.Context().Done():
			case <-releasePrompt:
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(func() {
		close(releasePrompt)
		server.Close()
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	analyzer := NewOpencodeAnalyzer(OpencodeConfig{BaseURL: server.URL, Client: server.Client()})
	events, err := analyzer.Analyze(ctx, Request{ChartID: "chart-a", EntityAddr: "chart", Prompt: "Analyze chart"})
	require.NoError(t, err)

	started := time.Now()
	collected := collectEvents(t, events)
	require.Less(t, time.Since(started), 500*time.Millisecond)
	require.Equal(t, []EventType{EventError}, eventTypes(collected))
	require.Contains(t, collected[0].Text, "usage limit")
	require.Contains(t, collected[0].Text, "429")
}

func TestOpencodeAnalyzerReturnsErrorWhenPromptProducesNoEvents(t *testing.T) {
	eventReady := make(chan struct{})
	releasePrompt := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /session":
			writeJSON(t, w, map[string]any{"id": "sess-1"})
		case "GET /event":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			fmt.Fprint(w, "data: {\"id\":\"evt-ready\",\"type\":\"server.connected\",\"properties\":{}}\n\n")
			flusher.Flush()
			close(eventReady)
			<-releasePrompt
		case "POST /session/sess-1/message":
			<-eventReady
			<-releasePrompt
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(func() {
		close(releasePrompt)
		server.Close()
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	analyzer := NewOpencodeAnalyzer(OpencodeConfig{
		BaseURL:           server.URL,
		Client:            server.Client(),
		AgentErrorTimeout: 50 * time.Millisecond,
	})
	events, err := analyzer.Analyze(ctx, Request{ChartID: "chart-a", EntityAddr: "chart", Prompt: "Analyze chart"})
	require.NoError(t, err)

	started := time.Now()
	collected := collectEvents(t, events)
	require.Less(t, time.Since(started), 500*time.Millisecond)
	require.Equal(t, []EventType{EventError}, eventTypes(collected))
	require.Contains(t, collected[0].Text, "OpenCode agent did not return")
}

func TestOpencodeAnalyzerDoesNotTimeoutAfterAssistantProgressEvent(t *testing.T) {
	eventReady := make(chan struct{})
	promptStarted := make(chan struct{})
	assistantProgressSent := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /session":
			writeJSON(t, w, map[string]any{"id": "sess-1"})
		case "GET /event":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			fmt.Fprint(w, "data: {\"id\":\"evt-ready\",\"type\":\"server.connected\",\"properties\":{}}\n\n")
			flusher.Flush()
			close(eventReady)
			<-promptStarted
			writeOpenCodeEvent(t, w, "message.updated", map[string]any{
				"sessionID": "sess-1",
				"info": map[string]any{
					"id":        "msg-assistant",
					"role":      "assistant",
					"sessionID": "sess-1",
				},
			})
			writeOpenCodeEvent(t, w, "message.part.updated", map[string]any{
				"sessionID": "sess-1",
				"part": map[string]any{
					"id":        "prt-reasoning",
					"messageID": "msg-assistant",
					"sessionID": "sess-1",
					"type":      "reasoning",
					"text":      "",
				},
			})
			flusher.Flush()
			close(assistantProgressSent)
		case "POST /session/sess-1/message":
			<-eventReady
			close(promptStarted)
			<-assistantProgressSent
			time.Sleep(100 * time.Millisecond)
			writeJSON(t, w, map[string]any{
				"parts": []map[string]any{{"type": "text", "text": "Final answer after progress."}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	analyzer := NewOpencodeAnalyzer(OpencodeConfig{
		BaseURL:           server.URL,
		Client:            server.Client(),
		AgentErrorTimeout: 50 * time.Millisecond,
	})
	events, err := analyzer.Analyze(ctx, Request{ChartID: "chart-a", EntityAddr: "chart", Prompt: "Analyze chart"})
	require.NoError(t, err)

	collected := collectEvents(t, events)
	require.Equal(t, []EventType{EventDelta, EventUsage, EventDone}, eventTypes(collected))
	require.Equal(t, "Final answer after progress.", collected[0].Text)
	require.True(t, collected[1].Usage.Estimated)
}

func TestOpencodeAnalyzerTimesOutWhenAgentStallsAfterProgress(t *testing.T) {
	eventReady := make(chan struct{})
	promptStarted := make(chan struct{})
	progressSent := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /session":
			writeJSON(t, w, map[string]any{"id": "sess-1"})
		case "GET /event":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			fmt.Fprint(w, "data: {\"id\":\"evt-ready\",\"type\":\"server.connected\",\"properties\":{}}\n\n")
			flusher.Flush()
			close(eventReady)
			<-promptStarted
			writeOpenCodeEvent(t, w, "message.part.updated", map[string]any{
				"sessionID": "sess-1",
				"time":      1,
				"part": map[string]any{
					"id":        "prt-tool",
					"sessionID": "sess-1",
					"messageID": "msg-1",
					"type":      "tool",
					"callID":    "call-1",
					"tool":      "tuvi_chart_analysis_get",
					"state": map[string]any{
						"status": "running",
						"input":  map[string]any{"chart_id": "chart-a"},
						"time":   map[string]any{"start": 1},
					},
				},
			})
			flusher.Flush()
			close(progressSent)
			<-release
		case "POST /session/sess-1/message":
			<-eventReady
			close(promptStarted)
			<-progressSent
			<-release
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(func() {
		close(release)
		server.Close()
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	analyzer := NewOpencodeAnalyzer(OpencodeConfig{
		BaseURL:          server.URL,
		Client:           server.Client(),
		AgentIdleTimeout: 50 * time.Millisecond,
	})
	events, err := analyzer.Analyze(ctx, Request{ChartID: "chart-a", EntityAddr: "chart", Prompt: "Analyze chart"})
	require.NoError(t, err)

	started := time.Now()
	collected := collectEvents(t, events)
	require.Less(t, time.Since(started), 500*time.Millisecond)
	require.Equal(t, []EventType{EventToolCall, EventError}, eventTypes(collected))
	require.Equal(t, "tuvi_chart_analysis_get", collected[0].Tool.Name)
	require.Contains(t, collected[1].Text, "OpenCode agent made no progress")
}

func TestOpencodeAnalyzerAllowsLongRunningTaskTool(t *testing.T) {
	eventReady := make(chan struct{})
	promptStarted := make(chan struct{})
	progressSent := make(chan struct{})
	promptDone := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /session":
			writeJSON(t, w, map[string]any{"id": "sess-1"})
		case "GET /event":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			fmt.Fprint(w, "data: {\"id\":\"evt-ready\",\"type\":\"server.connected\",\"properties\":{}}\n\n")
			flusher.Flush()
			close(eventReady)
			<-promptStarted
			writeOpenCodeEvent(t, w, "message.part.updated", map[string]any{
				"sessionID": "sess-1",
				"time":      1,
				"part": map[string]any{
					"id":        "prt-tool",
					"sessionID": "sess-1",
					"messageID": "msg-1",
					"type":      "tool",
					"callID":    "call-1",
					"tool":      "task",
					"state": map[string]any{
						"status": "running",
						"input":  map[string]any{"description": "Extract context"},
						"time":   map[string]any{"start": 1},
					},
				},
			})
			flusher.Flush()
			close(progressSent)
			<-promptDone
		case "POST /session/sess-1/message":
			<-eventReady
			close(promptStarted)
			<-progressSent
			time.Sleep(120 * time.Millisecond)
			writeJSON(t, w, map[string]any{
				"parts": []map[string]any{{"type": "text", "text": "Final after task."}},
			})
			close(promptDone)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	analyzer := NewOpencodeAnalyzer(OpencodeConfig{
		BaseURL:          server.URL,
		Client:           server.Client(),
		AgentIdleTimeout: 30 * time.Millisecond,
		AgentTaskTimeout: 500 * time.Millisecond,
	})
	events, err := analyzer.Analyze(ctx, Request{ChartID: "chart-a", EntityAddr: "chart", Prompt: "Analyze chart"})
	require.NoError(t, err)

	collected := collectEvents(t, events)
	require.Equal(t, []EventType{EventToolCall, EventDelta, EventUsage, EventDone}, eventTypes(collected))
	require.Equal(t, "task", collected[0].Tool.Name)
	require.Equal(t, "Final after task.", collected[1].Text)
}

func TestNormalizeOpencodeEventPreservesWhitespaceTextDeltas(t *testing.T) {
	events := normalizeOpencodeEvent(opencodeStreamEvent{
		Type: "session.next.text.delta",
		Properties: json.RawMessage(`{
			"sessionID":"sess-1",
			"delta":"\n\n| Cột | Giá trị |\n"
		}`),
	}, "sess-1", map[string]string{}, map[string]string{})

	require.Len(t, events, 1)
	require.Equal(t, EventDelta, events[0].Type)
	require.Equal(t, "\n\n| Cột | Giá trị |\n", events[0].Text)
}

func TestNormalizeOpencodeUsageEvent(t *testing.T) {
	raw := opencodeStreamEvent{
		Type: "message.updated",
		Properties: mustJSON(t, map[string]any{
			"sessionID": "sess-1",
			"info": map[string]any{
				"id":         "msg-a",
				"role":       "assistant",
				"modelID":    "gpt-5.5",
				"providerID": "openai",
				"usage": map[string]any{
					"input":     100,
					"output":    40,
					"reasoning": 10,
					"cacheRead": 5,
				},
			},
		}),
	}

	events := normalizeOpencodeEvent(raw, "sess-1", map[string]string{}, map[string]string{})
	require.Len(t, events, 1)
	require.Equal(t, EventUsage, events[0].Type)
	require.Equal(t, 155, events[0].Usage.TotalTokens)
	require.Equal(t, "openai", events[0].Usage.ProviderID)
}

func TestNormalizeOpencodeEventMapsSessionError(t *testing.T) {
	events := normalizeOpencodeEvent(opencodeStreamEvent{
		Type: "session.error",
		Properties: json.RawMessage(`{
			"sessionID":"sess-1",
			"error":{
				"name":"APIError",
				"data":{
					"message":"The usage limit has been reached",
					"statusCode":429,
					"responseBody":"{\"error\":{\"type\":\"usage_limit_reached\",\"message\":\"The usage limit has been reached\"}}"
				}
			}
		}`),
	}, "sess-1", map[string]string{}, map[string]string{})

	require.Len(t, events, 1)
	require.Equal(t, EventError, events[0].Type)
	require.Contains(t, events[0].Text, "usage limit")
	require.Contains(t, events[0].Text, "429")
}

func collectEvents(t *testing.T, events <-chan Event) []Event {
	t.Helper()
	out := []Event{}
	for event := range events {
		out = append(out, event)
	}
	return out
}

func eventTypes(events []Event) []EventType {
	out := make([]EventType, 0, len(events))
	for _, event := range events {
		out = append(out, event.Type)
	}
	return out
}

func writeJSON(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	require.NoError(t, json.NewEncoder(w).Encode(v))
}

func writeOpenCodeEvent(t *testing.T, w http.ResponseWriter, eventType string, properties map[string]any) {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"id":         "evt-" + eventType,
		"type":       eventType,
		"properties": properties,
	})
	require.NoError(t, err)
	_, err = fmt.Fprintf(w, "data: %s\n\n", data)
	require.NoError(t, err)
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(v)
	require.NoError(t, err)
	return data
}
