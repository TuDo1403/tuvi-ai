package tools

import (
	"encoding/json"
	"fmt"
)

func jsonResult(v any) (CallResult, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return CallResult{}, err
	}
	return CallResult{Content: []Content{{Type: "text", Text: string(data)}}}, nil
}

func decodeResultPayload(result CallResult, out any) error {
	if result.IsError {
		if len(result.Content) > 0 {
			return fmt.Errorf("%s", result.Content[0].Text)
		}
		return fmt.Errorf("tool returned an error")
	}
	if len(result.Content) == 0 {
		return fmt.Errorf("tool returned no content")
	}
	return json.Unmarshal([]byte(result.Content[0].Text), out)
}

func errorResult(err error) CallResult {
	return CallResult{IsError: true, Content: []Content{{Type: "text", Text: err.Error()}}}
}

func cloneArgs(src map[string]any) map[string]any {
	clone := make(map[string]any, len(src))
	for k, v := range src {
		clone[k] = v
	}
	return clone
}
