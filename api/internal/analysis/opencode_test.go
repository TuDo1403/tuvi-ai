package analysis

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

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
	require.Equal(t, []EventType{EventDelta, EventDone}, eventTypes(collected))
	require.Equal(t, "Cung Mệnh có điểm nhấn.", collected[0].Text)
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
	require.Equal(t, []EventType{EventToolCall, EventToolResult, EventDelta, EventDone}, eventTypes(collected))
	require.Equal(t, "tuvi_chart_overview_get", collected[0].Tool.Name)
	require.Equal(t, "running", collected[0].Tool.State)
	require.JSONEq(t, `{"chart_id":"chart-a"}`, string(collected[0].Tool.Input))
	require.Equal(t, "tuvi_chart_overview_get", collected[1].Tool.Name)
	require.Equal(t, "completed", collected[1].Tool.State)
	require.Equal(t, "Live answer.", collected[2].Text)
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
