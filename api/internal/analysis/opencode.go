package analysis

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// OpencodeConfig configures the opencode HTTP analyzer client.
type OpencodeConfig struct {
	BaseURL           string
	Model             Model
	Username          string
	Password          string
	Client            *http.Client
	AgentErrorTimeout time.Duration
	AgentIdleTimeout  time.Duration
	AgentTaskTimeout  time.Duration
}

// OpencodeAnalyzer drives an opencode serve instance over HTTP.
type OpencodeAnalyzer struct {
	baseURL           string
	model             Model
	username          string
	password          string
	client            *http.Client
	agentErrorTimeout time.Duration
	agentIdleTimeout  time.Duration
	agentTaskTimeout  time.Duration
}

const (
	defaultOpencodeAgentErrorTimeout = 20 * time.Second
	defaultOpencodeAgentIdleTimeout  = 3 * time.Minute
	defaultOpencodeAgentTaskTimeout  = 12 * time.Minute
)

// NewOpencodeAnalyzer creates an analyzer backed by opencode serve.
func NewOpencodeAnalyzer(cfg OpencodeConfig) *OpencodeAnalyzer {
	client := cfg.Client
	if client == nil {
		client = http.DefaultClient
	}
	return &OpencodeAnalyzer{
		baseURL:           strings.TrimRight(cfg.BaseURL, "/"),
		model:             cfg.Model,
		username:          cfg.Username,
		password:          cfg.Password,
		client:            client,
		agentErrorTimeout: opencodeAgentErrorTimeout(cfg.AgentErrorTimeout),
		agentIdleTimeout:  opencodeAgentIdleTimeout(cfg.AgentIdleTimeout),
		agentTaskTimeout:  opencodeAgentTaskTimeout(cfg.AgentTaskTimeout),
	}
}

func opencodeAgentErrorTimeout(value time.Duration) time.Duration {
	if value > 0 {
		return value
	}
	return defaultOpencodeAgentErrorTimeout
}

func opencodeAgentIdleTimeout(value time.Duration) time.Duration {
	if value > 0 {
		return value
	}
	return defaultOpencodeAgentIdleTimeout
}

func opencodeAgentTaskTimeout(value time.Duration) time.Duration {
	if value > 0 {
		return value
	}
	return defaultOpencodeAgentTaskTimeout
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
	started := time.Now()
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
		out <- Event{Type: EventUsage, Usage: estimatedUsageEvent(req, a.model, completionTextFromParts(parts), started, "ok", "")}
		out <- Event{Type: EventDone}
		return
	}

	promptCtx, cancelPrompt := context.WithCancel(ctx)
	defer cancelPrompt()
	resultCh := make(chan promptResult, 1)
	go func() {
		parts, err := a.promptSession(promptCtx, sessionID, req)
		resultCh <- promptResult{parts: parts, err: err}
	}()

	toolNames := map[string]string{}
	partTypes := map[string]string{}
	assistantMessages := map[string]bool{}
	sawLiveText := false
	sawLiveThinking := false
	sawLiveTool := false
	usageEmitted := false
	var completion strings.Builder
	agentEventTimer := time.NewTimer(opencodeAgentErrorTimeout(a.agentErrorTimeout))
	defer agentEventTimer.Stop()
	agentEventTimeout := agentEventTimer.C
	agentIdleTimer := time.NewTimer(opencodeAgentIdleTimeout(a.agentIdleTimeout))
	if !agentIdleTimer.Stop() {
		select {
		case <-agentIdleTimer.C:
		default:
		}
	}
	defer agentIdleTimer.Stop()
	var agentIdleTimeout <-chan time.Time
	resetAgentIdleTimeout := func(timeout time.Duration) {
		if !agentIdleTimer.Stop() {
			select {
			case <-agentIdleTimer.C:
			default:
			}
		}
		agentIdleTimer.Reset(timeout)
		agentIdleTimeout = agentIdleTimer.C
	}
	emitRaw := func(raw opencodeStreamEvent) bool {
		if agentEventTimeout != nil && opencodeAgentActivity(raw, sessionID, assistantMessages) {
			if !agentEventTimer.Stop() {
				select {
				case <-agentEventTimer.C:
				default:
				}
			}
			agentEventTimeout = nil
			resetAgentIdleTimeout(opencodeAgentIdleTimeout(a.agentIdleTimeout))
		}
		for _, event := range normalizeOpencodeEvent(raw, sessionID, toolNames, partTypes) {
			if agentEventTimeout != nil && event.Type != EventError {
				if !agentEventTimer.Stop() {
					select {
					case <-agentEventTimer.C:
					default:
					}
				}
				agentEventTimeout = nil
			}
			if event.Type != EventError {
				if isOpenCodeTaskToolCall(event) {
					resetAgentIdleTimeout(opencodeAgentTaskTimeout(a.agentTaskTimeout))
				} else {
					resetAgentIdleTimeout(opencodeAgentIdleTimeout(a.agentIdleTimeout))
				}
			}
			switch event.Type {
			case EventDelta:
				sawLiveText = true
				completion.WriteString(event.Text)
			case EventThinking:
				sawLiveThinking = true
			case EventToolCall, EventToolResult:
				sawLiveTool = true
			case EventUsage:
				usageEmitted = true
			}
			out <- event
			if event.Type == EventError {
				cancelPrompt()
				return true
			}
		}
		return false
	}
	for {
		select {
		case raw, ok := <-eventCh:
			if !ok {
				eventCh = nil
				continue
			}
			if emitRaw(raw) {
				return
			}
		case <-agentEventTimeout:
			cancelPrompt()
			out <- Event{Type: EventError, Text: fmt.Sprintf("OpenCode agent did not return any events within %s; check OpenCode provider logs.", opencodeAgentErrorTimeout(a.agentErrorTimeout))}
			return
		case <-agentIdleTimeout:
			cancelPrompt()
			out <- Event{Type: EventError, Text: fmt.Sprintf("OpenCode agent made no progress for %s after starting; check OpenCode provider logs.", opencodeAgentIdleTimeout(a.agentIdleTimeout))}
			return
		case result := <-resultCh:
			drainTimer := time.NewTimer(100 * time.Millisecond)
			draining := true
			terminalEvent := false
			for draining && eventCh != nil {
				select {
				case raw, ok := <-eventCh:
					if !ok {
						eventCh = nil
						continue
					}
					if emitRaw(raw) {
						terminalEvent = true
						draining = false
					}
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
			if terminalEvent {
				return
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
				if event.Type == EventDelta {
					completion.WriteString(event.Text)
				}
				out <- event
			}
			if !usageEmitted {
				out <- Event{Type: EventUsage, Usage: estimatedUsageEvent(req, a.model, completion.String(), started, "ok", "")}
			}
			out <- Event{Type: EventDone}
			return
		case <-ctx.Done():
			out <- Event{Type: EventError, Text: ctx.Err().Error()}
			return
		}
	}
}

func isOpenCodeTaskToolCall(event Event) bool {
	if event.Type != EventToolCall || event.Tool == nil {
		return false
	}
	return event.Tool.Name == "task"
}

func titleFor(req Request) string {
	entity := strings.TrimSpace(req.EntityAddr)
	if entity == "" {
		entity = "chart"
	}
	return "TuVi " + entity
}

func estimatedUsageEvent(req Request, defaultModel Model, completion string, started time.Time, status, errorType string) *UsageEvent {
	model := req.Model
	if model.ProviderID == "" && model.ModelID == "" {
		model = defaultModel
	}
	return &UsageEvent{
		ProviderID:      model.ProviderID,
		ModelID:         model.ModelID,
		Status:          status,
		ErrorType:       errorType,
		Estimated:       true,
		PromptChars:     len([]rune(promptTextForUsage(req) + AnalyzerSystemPrompt)),
		CompletionChars: len([]rune(completion)),
		LatencyMS:       time.Since(started).Milliseconds(),
	}
}

func promptTextForUsage(req Request) string {
	prompt := req.Prompt
	if strings.TrimSpace(prompt) == "" {
		prompt = fmt.Sprintf("Analyze %s for chart %s in scope %s.", req.EntityAddr, req.ChartID, req.Scope)
	}
	return prompt
}

func completionTextFromParts(parts []OpencodePart) string {
	var out strings.Builder
	for _, part := range parts {
		if part.Type == "text" {
			out.WriteString(part.Text)
		}
	}
	return out.String()
}
