package routes

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"tuvi/internal/analysis"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
	"tuvi/internal/tracelog"
)

type analysisTraceBuilder struct {
	source     string
	promptVer  string
	scope      string
	entityAddr string
	topic      string
	time       project.TimeCoord
	events     []analysisTraceEvent
	dropped    int
	deltaChars int
}

type analysisTrace struct {
	Source           string               `json:"source"`
	PromptVersion    string               `json:"prompt_version"`
	Scope            string               `json:"scope"`
	EntityAddr       string               `json:"entity_addr"`
	Topic            string               `json:"topic,omitempty"`
	Time             project.TimeCoord    `json:"time"`
	Events           []analysisTraceEvent `json:"events"`
	DroppedEvents    int                  `json:"dropped_events,omitempty"`
	StreamDeltaChars int                  `json:"stream_delta_chars,omitempty"`
	OutputChars      int                  `json:"output_chars,omitempty"`
}

type analysisTraceEvent struct {
	Type       string          `json:"type"`
	State      string          `json:"state,omitempty"`
	Label      string          `json:"label,omitempty"`
	Tool       string          `json:"tool,omitempty"`
	ToolState  string          `json:"tool_state,omitempty"`
	Input      json.RawMessage `json:"input,omitempty"`
	Output     json.RawMessage `json:"output,omitempty"`
	Scope      string          `json:"scope,omitempty"`
	EntityAddr string          `json:"entity_addr,omitempty"`
	Status     string          `json:"status,omitempty"`
	Title      string          `json:"title,omitempty"`
	Error      string          `json:"error,omitempty"`
	IssueCount int             `json:"issue_count,omitempty"`
	Issues     []string        `json:"issues,omitempty"`
}

func newAnalysisTraceBuilder(source string, req analyzeQuery) *analysisTraceBuilder {
	return &analysisTraceBuilder{
		source:     source,
		promptVer:  analysis.SystemPromptVersion,
		scope:      req.Scope,
		entityAddr: req.Entity,
		topic:      req.Topic,
		time:       req.Time,
		events:     []analysisTraceEvent{},
	}
}

func (b *analysisTraceBuilder) record(event analysis.Event) {
	if b == nil {
		return
	}
	traceEvent := analysisTraceEvent{Type: string(event.Type)}
	switch event.Type {
	case analysis.EventState:
		if event.State == nil {
			return
		}
		traceEvent.State = truncateTraceText(event.State.State)
		traceEvent.Label = truncateTraceText(event.State.Label)
	case analysis.EventToolCall, analysis.EventToolResult:
		if event.Tool == nil {
			return
		}
		traceEvent.Tool = truncateTraceText(event.Tool.Name)
		traceEvent.ToolState = truncateTraceText(event.Tool.State)
		traceEvent.Input = safeAnalysisTraceRaw(event.Tool.Input)
		traceEvent.Output = safeAnalysisTraceRaw(event.Tool.Output)
	case analysis.EventMemoryUpdate:
		if event.MemoryUpdate == nil {
			return
		}
		traceEvent.Scope = truncateTraceText(event.MemoryUpdate.Scope)
		traceEvent.EntityAddr = truncateTraceText(event.MemoryUpdate.EntityAddr)
		traceEvent.Status = truncateTraceText(event.MemoryUpdate.Status)
	case analysis.EventValidation:
		if event.Validation == nil {
			return
		}
		traceEvent.Status = truncateTraceText(event.Validation.Status)
		traceEvent.IssueCount = len(event.Validation.Issues)
		for i, issue := range event.Validation.Issues {
			if i >= 8 {
				break
			}
			traceEvent.Issues = append(traceEvent.Issues, truncateTraceText(issue))
		}
	case analysis.EventSection:
		if event.Section == nil {
			return
		}
		traceEvent.Scope = truncateTraceText(event.Section.Scope)
		traceEvent.EntityAddr = truncateTraceText(event.Section.EntityAddr)
		traceEvent.Status = truncateTraceText(event.Section.Status)
		traceEvent.Title = truncateTraceText(event.Section.Title)
	case analysis.EventError:
		traceEvent.Error = truncateTraceText(event.Text)
	case analysis.EventDelta:
		b.deltaChars += len([]rune(event.Text))
		return
	case analysis.EventThinking:
		// Keep only the event marker. Raw thinking text can contain model reasoning.
	default:
		return
	}
	b.append(traceEvent)
}

func (b *analysisTraceBuilder) append(event analysisTraceEvent) {
	if len(b.events) >= maxAnalysisTraceEvents {
		b.dropped++
		return
	}
	b.events = append(b.events, event)
}

func (b *analysisTraceBuilder) raw(finalMarkdown string) json.RawMessage {
	if b == nil {
		return json.RawMessage(`{}`)
	}
	trace := analysisTrace{
		Source:           b.source,
		PromptVersion:    b.promptVer,
		Scope:            b.scope,
		EntityAddr:       b.entityAddr,
		Topic:            b.topic,
		Time:             b.time,
		Events:           append([]analysisTraceEvent(nil), b.events...),
		DroppedEvents:    b.dropped,
		StreamDeltaChars: b.deltaChars,
	}
	if finalMarkdown != "" {
		trace.OutputChars = len([]rune(finalMarkdown))
	}
	data, err := json.Marshal(trace)
	if err != nil {
		return json.RawMessage(fmt.Sprintf(`{"source":%q,"prompt_version":%q}`, b.source, b.promptVer))
	}
	return data
}

func safeAnalysisTraceRaw(raw json.RawMessage) json.RawMessage {
	cleaned := bytes.TrimSpace(bytes.ReplaceAll(raw, []byte{0}, nil))
	if len(cleaned) == 0 {
		return nil
	}
	var value any
	if err := json.Unmarshal(cleaned, &value); err != nil {
		return jsonStringRaw(truncateTraceText(string(cleaned)))
	}
	encoded, err := json.Marshal(safeAnalysisTraceValue(value))
	if err != nil {
		return jsonStringRaw(truncateTraceText(string(cleaned)))
	}
	if len(encoded) > maxAnalysisTraceJSONBytes {
		return jsonStringRaw(truncateTraceText(string(encoded)) + "...[truncated]")
	}
	return encoded
}

func safeAnalysisTraceValue(value any) any {
	switch typed := value.(type) {
	case string:
		return truncateTraceText(strings.ReplaceAll(typed, "\x00", ""))
	case []any:
		out := typed
		if len(out) > 40 {
			out = out[:40]
		}
		for i := range out {
			out[i] = safeAnalysisTraceValue(out[i])
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[truncateTraceText(strings.ReplaceAll(key, "\x00", ""))] = safeAnalysisTraceValue(item)
		}
		return out
	default:
		return typed
	}
}

func jsonStringRaw(value string) json.RawMessage {
	data, _ := json.Marshal(value)
	return data
}

func truncateTraceText(value string) string {
	value = strings.ReplaceAll(value, "\x00", "")
	runes := []rune(value)
	if len(runes) <= maxAnalysisTraceTextRunes {
		return value
	}
	return string(runes[:maxAnalysisTraceTextRunes]) + "..."
}

func logAnalysisRunTrace(event string, runID string, record store.ChartRecord, req analyzeQuery, extra map[string]any) {
	fields := analysisTraceLogFields(runID, record, req)
	for key, value := range extra {
		fields[key] = value
	}
	tracelog.JSON("api.analysis", event, fields)
}

func logAnalysisEventTrace(runID string, record store.ChartRecord, req analyzeQuery, event analysis.Event) {
	fields := analysisTraceLogFields(runID, record, req)
	fields["event_type"] = string(event.Type)
	switch event.Type {
	case analysis.EventState:
		if event.State == nil {
			return
		}
		fields["state"] = event.State.State
		fields["label"] = event.State.Label
	case analysis.EventToolCall, analysis.EventToolResult:
		if event.Tool == nil {
			return
		}
		fields["tool"] = event.Tool.Name
		fields["tool_state"] = event.Tool.State
		if len(event.Tool.Input) > 0 {
			fields["input"] = tracelog.SafeRaw(event.Tool.Input)
		}
		if len(event.Tool.Output) > 0 {
			fields["output"] = tracelog.SafeRaw(event.Tool.Output)
		}
	case analysis.EventMemoryUpdate:
		if event.MemoryUpdate == nil {
			return
		}
		fields["scope"] = event.MemoryUpdate.Scope
		fields["entity_addr"] = event.MemoryUpdate.EntityAddr
		fields["status"] = event.MemoryUpdate.Status
	case analysis.EventValidation:
		if event.Validation == nil {
			return
		}
		fields["status"] = event.Validation.Status
		fields["issue_count"] = len(event.Validation.Issues)
		fields["issues"] = event.Validation.Issues
	case analysis.EventSection:
		if event.Section == nil {
			return
		}
		fields["scope"] = event.Section.Scope
		fields["entity_addr"] = event.Section.EntityAddr
		fields["status"] = event.Section.Status
		fields["title"] = event.Section.Title
	case analysis.EventError:
		fields["error"] = event.Text
	case analysis.EventDelta:
		if !traceLogDeltas() || event.Text == "" {
			return
		}
		fields["chars"] = len([]rune(event.Text))
		fields["text_preview"] = event.Text
	case analysis.EventThinking:
		fields["redacted"] = true
		fields["label"] = "model reasoning text is not logged"
	default:
		return
	}
	tracelog.JSON("api.analysis", "analysis_event", fields)
}

func analysisTraceLogFields(runID string, record store.ChartRecord, req analyzeQuery) map[string]any {
	fields := map[string]any{
		"chart_id":       record.ID,
		"build_hash":     record.BuildHash,
		"scope":          req.Scope,
		"entity_addr":    req.Entity,
		"topic":          req.Topic,
		"mode":           analysisMode(req),
		"prompt_version": analysis.SystemPromptVersion,
		"time": map[string]int{
			"year":  req.Time.Year,
			"month": int(req.Time.Month),
			"day":   int(req.Time.Day),
			"hour":  int(req.Time.Hour),
		},
		"has_question": req.HasQuestion,
	}
	if runID != "" {
		fields["run_id"] = runID
	}
	if strings.TrimSpace(record.UserID) != "" {
		fields["user_id"] = record.UserID
	}
	question := strings.TrimSpace(req.Question)
	if question != "" {
		fields["question"] = question
		fields["question_hash"] = analysisQuestionHash(question)
	}
	return fields
}

func analysisQuestionHash(question string) string {
	hash := sha256.Sum256([]byte(strings.TrimSpace(question)))
	return hex.EncodeToString(hash[:8])
}

func traceLogDeltas() bool {
	value := strings.TrimSpace(os.Getenv("TUVI_TRACE_LOG_DELTAS"))
	return value == "1" || strings.EqualFold(value, "true") || strings.EqualFold(value, "yes") || strings.EqualFold(value, "on")
}
