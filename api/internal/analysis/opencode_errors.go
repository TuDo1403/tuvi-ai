package analysis

import (
	"encoding/json"
	"fmt"
	"strings"
)

type opencodeAgentErrorPayload struct {
	Name       string                  `json:"name"`
	Message    string                  `json:"message"`
	StatusCode int                     `json:"statusCode"`
	Data       opencodeAgentErrorData  `json:"data"`
	Error      *opencodeAgentErrorData `json:"error"`
}

type opencodeAgentErrorData struct {
	Type         string                  `json:"type"`
	Message      string                  `json:"message"`
	StatusCode   int                     `json:"statusCode"`
	ResponseBody string                  `json:"responseBody"`
	Error        *opencodeAgentErrorData `json:"error"`
}

func formatOpencodeAgentError(raw json.RawMessage) string {
	var payload opencodeAgentErrorPayload
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &payload)
	}
	message := firstNonEmpty(payload.Message, payload.Data.Message, nestedOpencodeErrorMessage(payload.Error), responseBodyErrorMessage(payload.Data.ResponseBody))
	statusCode := firstPositive(payload.StatusCode, payload.Data.StatusCode, nestedOpencodeErrorStatus(payload.Error))
	if message == "" {
		message = "OpenCode agent returned an error"
	}
	if statusCode > 0 {
		return fmt.Sprintf("OpenCode agent error: %s (HTTP %d).", message, statusCode)
	}
	return fmt.Sprintf("OpenCode agent error: %s.", message)
}

func nestedOpencodeErrorMessage(data *opencodeAgentErrorData) string {
	if data == nil {
		return ""
	}
	return firstNonEmpty(data.Message, nestedOpencodeErrorMessage(data.Error), responseBodyErrorMessage(data.ResponseBody))
}

func nestedOpencodeErrorStatus(data *opencodeAgentErrorData) int {
	if data == nil {
		return 0
	}
	return firstPositive(data.StatusCode, nestedOpencodeErrorStatus(data.Error))
}

func responseBodyErrorMessage(responseBody string) string {
	if strings.TrimSpace(responseBody) == "" {
		return ""
	}
	var body struct {
		Error *opencodeAgentErrorData `json:"error"`
	}
	if err := json.Unmarshal([]byte(responseBody), &body); err != nil || body.Error == nil {
		return ""
	}
	return nestedOpencodeErrorMessage(body.Error)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func firstPositive(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}
