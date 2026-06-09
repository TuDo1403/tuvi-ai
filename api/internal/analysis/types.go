package analysis

import (
	"context"
	"encoding/json"
	"strings"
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
