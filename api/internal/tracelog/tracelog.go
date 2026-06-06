package tracelog

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	maxTextRunes  = 512
	maxJSONBytes  = 4096
	maxArrayItems = 40
)

var (
	writeMu sync.Mutex
	outOnce sync.Once
	out     io.Writer = os.Stderr
)

// Enabled returns true when trace logs should be emitted.
func Enabled() bool {
	return envEnabled("TUVI_TRACE_LOGS") || envEnabled("TUVI_ANALYSIS_TRACE_LOGS")
}

// JSON emits one Docker-friendly structured trace line.
func JSON(component string, event string, fields map[string]any) {
	if !Enabled() {
		return
	}
	record := make(map[string]any, len(fields)+3)
	record["ts"] = time.Now().UTC().Format(time.RFC3339Nano)
	record["component"] = component
	record["event"] = event
	for key, value := range fields {
		if key == "" || key == "ts" || key == "component" || key == "event" {
			continue
		}
		record[key] = SafeValue(value)
	}
	data, err := json.Marshal(record)
	if err != nil {
		data, _ = json.Marshal(map[string]any{
			"ts":        record["ts"],
			"component": component,
			"event":     event,
			"error":     "trace_encode_failed",
		})
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	_, _ = fmt.Fprintln(output(), "tuvi_trace "+string(data))
}

// TruncateText removes NUL bytes and caps long human text for logs.
func TruncateText(value string) string {
	value = strings.ReplaceAll(value, "\x00", "")
	runes := []rune(value)
	if len(runes) <= maxTextRunes {
		return value
	}
	return string(runes[:maxTextRunes]) + "..."
}

// SafeRaw returns a small, JSON-safe preview of raw JSON bytes.
func SafeRaw(raw json.RawMessage) any {
	cleaned := []byte(strings.TrimSpace(strings.ReplaceAll(string(raw), "\x00", "")))
	if len(cleaned) == 0 {
		return nil
	}
	var value any
	if err := json.Unmarshal(cleaned, &value); err != nil {
		return TruncateText(string(cleaned))
	}
	safe := SafeValue(value)
	encoded, err := json.Marshal(safe)
	if err != nil {
		return TruncateText(string(cleaned))
	}
	if len(encoded) > maxJSONBytes {
		return TruncateText(string(encoded)) + "...[truncated]"
	}
	return safe
}

// SafeValue recursively caps strings, arrays, and maps before JSON logging.
func SafeValue(value any) any {
	switch typed := value.(type) {
	case nil:
		return nil
	case string:
		return TruncateText(typed)
	case json.RawMessage:
		return SafeRaw(typed)
	case []byte:
		return TruncateText(string(typed))
	case []any:
		out := typed
		if len(out) > maxArrayItems {
			out = out[:maxArrayItems]
		}
		clone := make([]any, len(out))
		for i := range out {
			clone[i] = SafeValue(out[i])
		}
		return clone
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[TruncateText(strings.ReplaceAll(key, "\x00", ""))] = SafeValue(item)
		}
		return out
	default:
		return typed
	}
}

func output() io.Writer {
	outOnce.Do(func() {
		target := strings.ToLower(strings.TrimSpace(os.Getenv("TUVI_TRACE_LOG_TARGET")))
		if target != "docker" && target != "container" {
			return
		}
		file, err := os.OpenFile("/proc/1/fd/2", os.O_WRONLY|os.O_APPEND, 0)
		if err == nil {
			out = file
		}
	})
	return out
}

func envEnabled(name string) bool {
	value := strings.TrimSpace(os.Getenv(name))
	return value == "1" || strings.EqualFold(value, "true") || strings.EqualFold(value, "yes") || strings.EqualFold(value, "on")
}
