package analysis

import "encoding/json"

type opencodeStreamEvent struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Properties json.RawMessage `json:"properties"`
}

type opencodeEventProperties struct {
	SessionID string               `json:"sessionID"`
	MessageID string               `json:"messageID"`
	PartID    string               `json:"partID"`
	Field     string               `json:"field"`
	Delta     string               `json:"delta"`
	CallID    string               `json:"callID"`
	Tool      string               `json:"tool"`
	Input     json.RawMessage      `json:"input"`
	Error     json.RawMessage      `json:"error"`
	Info      *opencodeMessageInfo `json:"info"`
	Part      *opencodePartEvent   `json:"part"`
}

type opencodeMessageInfo struct {
	ID         string         `json:"id"`
	Role       string         `json:"role"`
	ModelID    string         `json:"modelID"`
	ProviderID string         `json:"providerID"`
	Usage      map[string]any `json:"usage"`
	RateLimit  map[string]any `json:"rateLimit"`
}

type opencodePartEvent struct {
	ID        string          `json:"id"`
	MessageID string          `json:"messageID"`
	Type      string          `json:"type"`
	CallID    string          `json:"callID"`
	Tool      string          `json:"tool"`
	State     json.RawMessage `json:"state"`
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
	case "message.updated":
		if props.Info == nil || props.Info.Role != "assistant" {
			return nil
		}
		usage := usageEventFromMessageInfo(props.Info)
		if usage == nil {
			return nil
		}
		return []Event{{Type: EventUsage, Usage: usage}}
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
	case "session.error":
		return []Event{{Type: EventError, Text: formatOpencodeAgentError(props.Error)}}
	}
	return nil
}

func usageEventFromMessageInfo(info *opencodeMessageInfo) *UsageEvent {
	if info == nil || len(info.Usage) == 0 {
		return nil
	}
	promptTokens := usageInt(info.Usage, "input", "inputTokens", "promptTokens")
	completionTokens := usageInt(info.Usage, "output", "outputTokens", "completionTokens")
	reasoningTokens := usageInt(info.Usage, "reasoning", "reasoningTokens")
	cachedInputTokens := usageInt(info.Usage, "cacheRead", "cachedInputTokens", "cachedInput")
	totalTokens := usageInt(info.Usage, "total", "totalTokens")
	if totalTokens == 0 {
		totalTokens = promptTokens + completionTokens + reasoningTokens + cachedInputTokens
	}
	return &UsageEvent{
		ProviderID:            info.ProviderID,
		ModelID:               info.ModelID,
		Status:                "ok",
		PromptTokens:          promptTokens,
		CompletionTokens:      completionTokens,
		ReasoningTokens:       reasoningTokens,
		CachedInputTokens:     cachedInputTokens,
		TotalTokens:           totalTokens,
		RateLimitRemaining:    usageInt(info.RateLimit, "remaining", "rateLimitRemaining"),
		RateLimitResetSeconds: usageInt(info.RateLimit, "resetSeconds", "rateLimitResetSeconds", "reset"),
		RawUsage:              rawJSON(info.Usage),
		RawRateLimit:          rawJSON(info.RateLimit),
	}
}

func usageInt(values map[string]any, keys ...string) int {
	for _, key := range keys {
		value, ok := values[key]
		if !ok {
			continue
		}
		switch typed := value.(type) {
		case float64:
			if typed > 0 {
				return int(typed)
			}
		case int:
			if typed > 0 {
				return typed
			}
		case json.Number:
			parsed, err := typed.Int64()
			if err == nil && parsed > 0 {
				return int(parsed)
			}
		}
	}
	return 0
}

func rawJSON(value any) json.RawMessage {
	if value == nil {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return data
}

func opencodeAgentActivity(raw opencodeStreamEvent, sessionID string, assistantMessages map[string]bool) bool {
	var props opencodeEventProperties
	if err := json.Unmarshal(raw.Properties, &props); err != nil || props.SessionID != sessionID {
		return false
	}
	if raw.Type == "message.updated" && props.Info != nil && props.Info.Role == "assistant" {
		if props.Info.ID != "" {
			assistantMessages[props.Info.ID] = true
		}
		return true
	}
	if raw.Type == "message.part.updated" && props.Part != nil {
		if assistantMessages[props.Part.MessageID] {
			return true
		}
		return props.Part.Type == "reasoning" || props.Part.Type == "tool" || props.Part.Type == "step-start" || props.Part.Type == "step-finish"
	}
	if raw.Type == "message.part.delta" && assistantMessages[props.MessageID] {
		return true
	}
	return false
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
