package analysis

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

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
