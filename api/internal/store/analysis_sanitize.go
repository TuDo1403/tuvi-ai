package store

import (
	"bytes"
	"encoding/json"
	"strings"
)

func sanitizeAnalysisString(value string) string {
	return strings.ReplaceAll(value, "\x00", "")
}

func sanitizeAnalysisTrace(raw json.RawMessage) json.RawMessage {
	cleaned := bytes.ReplaceAll(raw, []byte{0}, nil)
	if len(bytes.TrimSpace(cleaned)) == 0 {
		return json.RawMessage(`{}`)
	}
	var value any
	if err := json.Unmarshal(cleaned, &value); err != nil {
		return json.RawMessage(cleaned)
	}
	encoded, err := json.Marshal(sanitizeAnalysisJSON(value))
	if err != nil {
		return json.RawMessage(cleaned)
	}
	return encoded
}

func sanitizeAnalysisJSON(value any) any {
	switch typed := value.(type) {
	case string:
		return sanitizeAnalysisString(typed)
	case []any:
		for i := range typed {
			typed[i] = sanitizeAnalysisJSON(typed[i])
		}
		return typed
	case map[string]any:
		cleaned := make(map[string]any, len(typed))
		for key, item := range typed {
			cleaned[sanitizeAnalysisString(key)] = sanitizeAnalysisJSON(item)
		}
		return cleaned
	default:
		return typed
	}
}
