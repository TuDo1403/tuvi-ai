package analysis

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

type EventType string

const (
	EventState        EventType = "state"
	EventThinking     EventType = "thinking"
	EventToolCall     EventType = "tool_call"
	EventToolResult   EventType = "tool_result"
	EventMemoryUpdate EventType = "memory_update"
	EventValidation   EventType = "validation"
	EventDelta        EventType = "delta"
	EventSection      EventType = "section"
	EventDone         EventType = "done"
	EventError        EventType = "error"
)

// Analyzer streams normalized analysis events for one chart/entity request.
type Analyzer interface {
	Analyze(context.Context, Request) (<-chan Event, error)
}

// Request describes one analysis request.
type Request struct {
	ChartID       string
	EntityAddr    string
	Scope         string
	Time          project.TimeCoord
	Prompt        string
	Question      string
	Topic         string
	MethodProfile string
	Model         Model
}

// Model identifies the opencode provider/model pair.
type Model struct {
	ProviderID string `json:"providerID"`
	ModelID    string `json:"modelID"`
}

// Event is the backend-normalized stream shape for opencode output.
type Event struct {
	Type         EventType            `json:"type"`
	Text         string               `json:"text,omitempty"`
	Tool         *ToolEvent           `json:"tool,omitempty"`
	Section      *store.AnalysisInput `json:"section,omitempty"`
	State        *StateEvent          `json:"state,omitempty"`
	MemoryUpdate *MemoryUpdateEvent   `json:"memory_update,omitempty"`
	Validation   *ValidationEvent     `json:"validation,omitempty"`
}

// ToolEvent records one opencode tool call or result.
type ToolEvent struct {
	Name   string          `json:"name"`
	State  string          `json:"state,omitempty"`
	Input  json.RawMessage `json:"input,omitempty"`
	Output json.RawMessage `json:"output,omitempty"`
}

// StateEvent records one analysis state-machine transition.
type StateEvent struct {
	State string `json:"state"`
	Label string `json:"label"`
}

// MemoryUpdateEvent records one durable analysis section write/reuse.
type MemoryUpdateEvent struct {
	Scope      string `json:"scope"`
	EntityAddr string `json:"entity_addr"`
	Status     string `json:"status"`
}

// ValidationEvent records the pre-return validation status.
type ValidationEvent struct {
	Status string   `json:"status"`
	Issues []string `json:"issues,omitempty"`
}

// OpencodePart is the subset of opencode message parts this backend normalizes.
type OpencodePart struct {
	Type   string          `json:"type"`
	Text   string          `json:"text,omitempty"`
	Tool   string          `json:"tool,omitempty"`
	State  string          `json:"state,omitempty"`
	Input  json.RawMessage `json:"input,omitempty"`
	Output json.RawMessage `json:"output,omitempty"`
}

// NormalizeOpencodeParts maps opencode message parts into backend events.
func NormalizeOpencodeParts(parts []OpencodePart) []Event {
	events := make([]Event, 0, len(parts))
	for _, part := range parts {
		switch part.Type {
		case "reasoning":
			// Do not expose raw model reasoning. The UI renders safe progress from
			// state/tool/memory events instead.
		case "tool":
			eventType := EventToolCall
			if part.State == "result" || len(part.Output) > 0 {
				eventType = EventToolResult
			}
			events = append(events, Event{
				Type: eventType,
				Tool: &ToolEvent{
					Name:   part.Tool,
					State:  part.State,
					Input:  part.Input,
					Output: part.Output,
				},
			})
		case "text":
			if strings.TrimSpace(part.Text) != "" {
				events = append(events, Event{Type: EventDelta, Text: part.Text})
			}
		}
	}
	return events
}

// OpencodeConfig configures the opencode HTTP analyzer client.
type OpencodeConfig struct {
	BaseURL  string
	Model    Model
	Username string
	Password string
	Client   *http.Client
}

// OpencodeAnalyzer drives an opencode serve instance over HTTP.
type OpencodeAnalyzer struct {
	baseURL  string
	model    Model
	username string
	password string
	client   *http.Client
}

// NewOpencodeAnalyzer creates an analyzer backed by opencode serve.
func NewOpencodeAnalyzer(cfg OpencodeConfig) *OpencodeAnalyzer {
	client := cfg.Client
	if client == nil {
		client = http.DefaultClient
	}
	return &OpencodeAnalyzer{
		baseURL:  strings.TrimRight(cfg.BaseURL, "/"),
		model:    cfg.Model,
		username: cfg.Username,
		password: cfg.Password,
		client:   client,
	}
}

// Analyze creates one opencode session, sends the prompt, and streams normalized events.
func (a *OpencodeAnalyzer) Analyze(ctx context.Context, req Request) (<-chan Event, error) {
	if a == nil || a.baseURL == "" {
		return nil, fmt.Errorf("analysis: opencode base URL is required")
	}
	out := make(chan Event)
	go func() {
		defer close(out)
		sessionID, err := a.createSession(ctx, titleFor(req))
		if err != nil {
			out <- Event{Type: EventError, Text: err.Error()}
			return
		}
		a.streamPrompt(ctx, sessionID, req, out)
	}()
	return out, nil
}

type promptResult struct {
	parts []OpencodePart
	err   error
}

func (a *OpencodeAnalyzer) streamPrompt(ctx context.Context, sessionID string, req Request, out chan<- Event) {
	eventCtx, cancelEvents := context.WithCancel(ctx)
	defer cancelEvents()
	eventCh, err := a.subscribeEvents(eventCtx)
	if err != nil {
		parts, err := a.promptSession(ctx, sessionID, req)
		if err != nil {
			out <- Event{Type: EventError, Text: err.Error()}
			return
		}
		for _, event := range NormalizeOpencodeParts(parts) {
			out <- event
		}
		out <- Event{Type: EventDone}
		return
	}

	resultCh := make(chan promptResult, 1)
	go func() {
		parts, err := a.promptSession(ctx, sessionID, req)
		resultCh <- promptResult{parts: parts, err: err}
	}()

	toolNames := map[string]string{}
	partTypes := map[string]string{}
	sawLiveText := false
	sawLiveThinking := false
	sawLiveTool := false
	emitRaw := func(raw opencodeStreamEvent) {
		for _, event := range normalizeOpencodeEvent(raw, sessionID, toolNames, partTypes) {
			switch event.Type {
			case EventDelta:
				sawLiveText = true
			case EventThinking:
				sawLiveThinking = true
			case EventToolCall, EventToolResult:
				sawLiveTool = true
			}
			out <- event
		}
	}
	for {
		select {
		case raw, ok := <-eventCh:
			if !ok {
				eventCh = nil
				continue
			}
			emitRaw(raw)
		case result := <-resultCh:
			drainTimer := time.NewTimer(100 * time.Millisecond)
			draining := true
			for draining && eventCh != nil {
				select {
				case raw, ok := <-eventCh:
					if !ok {
						eventCh = nil
						continue
					}
					emitRaw(raw)
				case <-drainTimer.C:
					draining = false
				}
			}
			if !drainTimer.Stop() {
				select {
				case <-drainTimer.C:
				default:
				}
			}
			cancelEvents()
			if result.err != nil {
				out <- Event{Type: EventError, Text: result.err.Error()}
				return
			}
			for _, event := range NormalizeOpencodeParts(result.parts) {
				if event.Type == EventDelta && sawLiveText {
					continue
				}
				if event.Type == EventThinking && sawLiveThinking {
					continue
				}
				if (event.Type == EventToolCall || event.Type == EventToolResult) && sawLiveTool {
					continue
				}
				out <- event
			}
			out <- Event{Type: EventDone}
			return
		case <-ctx.Done():
			out <- Event{Type: EventError, Text: ctx.Err().Error()}
			return
		}
	}
}

type opencodeStreamEvent struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Properties json.RawMessage `json:"properties"`
}

type opencodeEventProperties struct {
	SessionID string             `json:"sessionID"`
	MessageID string             `json:"messageID"`
	PartID    string             `json:"partID"`
	Field     string             `json:"field"`
	Delta     string             `json:"delta"`
	CallID    string             `json:"callID"`
	Tool      string             `json:"tool"`
	Input     json.RawMessage    `json:"input"`
	Error     json.RawMessage    `json:"error"`
	Part      *opencodePartEvent `json:"part"`
}

type opencodePartEvent struct {
	ID     string          `json:"id"`
	Type   string          `json:"type"`
	CallID string          `json:"callID"`
	Tool   string          `json:"tool"`
	State  json.RawMessage `json:"state"`
}

type opencodeToolStateEvent struct {
	Status string          `json:"status"`
	Input  json.RawMessage `json:"input"`
	Error  json.RawMessage `json:"error"`
}

func normalizeOpencodeEvent(raw opencodeStreamEvent, sessionID string, toolNames map[string]string, partTypes map[string]string) []Event {
	var props opencodeEventProperties
	if err := json.Unmarshal(raw.Properties, &props); err != nil || props.SessionID != sessionID {
		return nil
	}
	switch raw.Type {
	case "message.part.updated":
		return normalizeOpencodePartUpdated(props, toolNames, partTypes)
	case "message.part.delta":
		if props.Field != "text" || props.Delta == "" {
			return nil
		}
		if partTypes[props.PartID] == "reasoning" {
			return nil
		}
		return []Event{{Type: EventDelta, Text: props.Delta}}
	case "session.next.text.delta":
		if props.Delta == "" {
			return nil
		}
		return []Event{{Type: EventDelta, Text: props.Delta}}
	case "session.next.reasoning.delta":
		return nil
	case "session.next.tool.called":
		if props.CallID != "" && props.Tool != "" {
			toolNames[props.CallID] = props.Tool
		}
		return []Event{{Type: EventToolCall, Tool: &ToolEvent{Name: props.Tool, State: "running", Input: props.Input}}}
	case "session.next.tool.success":
		return []Event{{Type: EventToolResult, Tool: &ToolEvent{Name: toolNameForCall(props.CallID, toolNames), State: "completed"}}}
	case "session.next.tool.failed":
		return []Event{{Type: EventToolResult, Tool: &ToolEvent{Name: toolNameForCall(props.CallID, toolNames), State: "error", Output: props.Error}}}
	}
	return nil
}

func normalizeOpencodePartUpdated(props opencodeEventProperties, toolNames map[string]string, partTypes map[string]string) []Event {
	if props.Part == nil {
		return nil
	}
	switch props.Part.Type {
	case "text", "reasoning":
		if props.Part.ID != "" {
			partTypes[props.Part.ID] = props.Part.Type
		}
	case "tool":
		var state opencodeToolStateEvent
		if err := json.Unmarshal(props.Part.State, &state); err != nil {
			return nil
		}
		if props.Part.CallID != "" && props.Part.Tool != "" {
			toolNames[props.Part.CallID] = props.Part.Tool
		}
		switch state.Status {
		case "pending", "running":
			return []Event{{Type: EventToolCall, Tool: &ToolEvent{Name: props.Part.Tool, State: state.Status, Input: state.Input}}}
		case "completed":
			return []Event{{Type: EventToolResult, Tool: &ToolEvent{Name: toolNameForCall(props.Part.CallID, toolNames), State: state.Status}}}
		case "error":
			return []Event{{Type: EventToolResult, Tool: &ToolEvent{Name: toolNameForCall(props.Part.CallID, toolNames), State: state.Status, Output: state.Error}}}
		}
	}
	return nil
}

func toolNameForCall(callID string, toolNames map[string]string) string {
	if name := toolNames[callID]; name != "" {
		return name
	}
	return callID
}

func (a *OpencodeAnalyzer) createSession(ctx context.Context, title string) (string, error) {
	var payload struct {
		Title string `json:"title"`
	}
	payload.Title = title
	var res struct {
		ID string `json:"id"`
	}
	if err := a.postJSON(ctx, "/session", payload, &res); err != nil {
		return "", err
	}
	if res.ID == "" {
		return "", fmt.Errorf("analysis: opencode session response missing id")
	}
	return res.ID, nil
}

func (a *OpencodeAnalyzer) promptSession(ctx context.Context, sessionID string, req Request) ([]OpencodePart, error) {
	prompt := req.Prompt
	if strings.TrimSpace(prompt) == "" {
		prompt = fmt.Sprintf("Analyze %s for chart %s in scope %s.", req.EntityAddr, req.ChartID, req.Scope)
	}
	model := req.Model
	if model.ProviderID == "" && model.ModelID == "" {
		model = a.model
	}
	body := map[string]any{
		"system": AnalyzerSystemPrompt,
		"parts": []map[string]string{
			{"type": "text", "text": prompt},
		},
	}
	if model.ProviderID != "" || model.ModelID != "" {
		body["model"] = model
	}
	var res struct {
		Parts []OpencodePart `json:"parts"`
	}
	if err := a.postJSON(ctx, "/session/"+sessionID+"/message", body, &res); err != nil {
		return nil, err
	}
	return res.Parts, nil
}

func (a *OpencodeAnalyzer) subscribeEvents(ctx context.Context) (<-chan opencodeStreamEvent, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/event", nil)
	if err != nil {
		return nil, err
	}
	if a.password != "" {
		username := a.username
		if username == "" {
			username = "opencode"
		}
		req.SetBasicAuth(username, a.password)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = res.Status
		}
		return nil, fmt.Errorf("analysis: opencode /event returned %s: %s", res.Status, message)
	}

	out := make(chan opencodeStreamEvent, 128)
	go func() {
		defer close(out)
		defer res.Body.Close()
		scanOpencodeEvents(ctx, res.Body, out)
	}()
	return out, nil
}

func scanOpencodeEvents(ctx context.Context, body io.Reader, out chan<- opencodeStreamEvent) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var data strings.Builder
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return
		default:
		}
		line := scanner.Text()
		if line == "" {
			if data.Len() > 0 {
				var event opencodeStreamEvent
				if err := json.Unmarshal([]byte(data.String()), &event); err == nil {
					select {
					case out <- event:
					case <-ctx.Done():
						return
					}
				}
				data.Reset()
			}
			continue
		}
		if value, ok := strings.CutPrefix(line, "data:"); ok {
			if data.Len() > 0 {
				data.WriteByte('\n')
			}
			data.WriteString(strings.TrimPrefix(value, " "))
		}
	}
}

func (a *OpencodeAnalyzer) postJSON(ctx context.Context, path string, body any, out any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+path, strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.password != "" {
		username := a.username
		if username == "" {
			username = "opencode"
		}
		req.SetBasicAuth(username, a.password)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		body, _ := io.ReadAll(res.Body)
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = res.Status
		}
		return fmt.Errorf("analysis: opencode %s returned %s: %s", path, res.Status, message)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func titleFor(req Request) string {
	entity := strings.TrimSpace(req.EntityAddr)
	if entity == "" {
		entity = "chart"
	}
	return "TuVi " + entity
}
