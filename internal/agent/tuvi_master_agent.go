package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"tuvi/internal/config"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
)

const (
	// DefaultMaxIterations is the default maximum number of iterations for master agent processing
	DefaultMaxIterations = 10 // This will be moved to config
	// DefaultReasoningEffort defines the default reasoning effort level
	DefaultReasoningEffort = openai.ReasoningEffortMedium
)

// TuviMasterAgent handles complex queries with tool calling and reasoning capabilities
type TuviMasterAgent struct {
	*BaseAgent
	instructions    string
	maxIterations   int
	reasoningEffort openai.ReasoningEffort
}

// NewTuviMasterAgent creates a new TuVi master agent
func NewTuviMasterAgent(ctx context.Context, client *openai.Client, tool ToolInterface, config *AgentConfig, globalConfig *config.Config) (*TuviMasterAgent, error) {
	if config.Type == "" {
		config.Type = AgentTypeMaster
	}

	baseAgent := NewBaseAgent(ctx, client, tool, config, globalConfig)

	// Load instruction file from global config
	instruction, err := loadInstructionFile(globalConfig.InstructionFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load instruction file: %w", err)
	}

	return &TuviMasterAgent{
		BaseAgent:       baseAgent,
		instructions:    instruction,
		maxIterations:   globalConfig.MaxIterations,
		reasoningEffort: DefaultReasoningEffort,
	}, nil
}

// SetMaxIterations sets the maximum number of iterations for tool calls
func (ma *TuviMasterAgent) SetMaxIterations(max int) {
	if max > 0 {
		ma.maxIterations = max
		ma.logDebug("Updated max iterations", "maxIterations", max)
	}
}

// SetReasoningEffort sets the reasoning effort level
func (ma *TuviMasterAgent) SetReasoningEffort(effort openai.ReasoningEffort) {
	ma.reasoningEffort = effort
	ma.logDebug("Updated reasoning effort", "effort", effort)
}

// ProcessUserQuery processes a user query with tool calling and reasoning
func (ma *TuviMasterAgent) ProcessUserQuery(query string) (string, error) {
	if query == "" {
		return "", fmt.Errorf("query cannot be empty")
	}

	ma.logDebug("Processing user query", "query", query)
	ma.sendDebug(fmt.Sprintf("Processing query: %s", query))

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ma.ctx, ma.config.Timeout)
	defer cancel()

	// Build initial parameters
	params, err := ma.buildInitialParams(query)
	if err != nil {
		ma.logError("Failed to build initial parameters", "error", err)
		return "", fmt.Errorf("failed to build initial parameters: %w", err)
	}

	// Execute iterative processing
	result, err := ma.executeIterativeProcessing(ctx, params)
	if err != nil {
		ma.logError("Iterative processing failed", "error", err)
		return "", fmt.Errorf("processing failed: %w", err)
	}

	return result, nil
}

// buildInitialParams builds the initial parameters for the OpenAI request
func (ma *TuviMasterAgent) buildInitialParams(query string) (*responses.ResponseNewParams, error) {
	params := &responses.ResponseNewParams{
		Store:        openai.Bool(true),
		Instructions: openai.String(ma.instructions),
		Model:        ma.config.Model,
		Tools:        ma.tool.GetTools(),
		ToolChoice: responses.ResponseNewParamsToolChoiceUnion{
			OfToolChoiceMode: openai.Opt(responses.ToolChoiceOptionsAuto),
		},
		Reasoning: openai.ReasoningParam{
			Effort:  ma.reasoningEffort,
			Summary: openai.ReasoningSummaryAuto, // Enable reasoning summaries
		},
		MaxOutputTokens: ma.GetMaxOutputTokens(),
	}

	// Add initial user message
	userMessage := responses.EasyInputMessageParam{
		Role:    "user",
		Content: responses.EasyInputMessageContentUnionParam{OfString: openai.String(query)},
	}
	params.Input.OfInputItemList = append(params.Input.OfInputItemList,
		responses.ResponseInputItemUnionParam{OfMessage: &userMessage})

	// Add previous response ID if available
	if ma.lastResponseID != "" {
		params.PreviousResponseID = openai.String(ma.lastResponseID)
		ma.logTrace("Using previous response ID", "responseID", ma.lastResponseID)
	}

	ma.logTrace("Built initial parameters",
		"model", ma.config.Model,
		"toolCount", len(params.Tools))

	return params, nil
}

// executeIterativeProcessing handles the iterative tool calling process
func (ma *TuviMasterAgent) executeIterativeProcessing(ctx context.Context, params *responses.ResponseNewParams) (string, error) {
	for iteration := 1; iteration <= ma.maxIterations; iteration++ {
		ma.logDebug("Starting iteration", "iteration", iteration)
		ma.sendDebug(fmt.Sprintf("Processing iteration %d", iteration))
		ma.sendStream(fmt.Sprintf("🔄 Processing... (iteration %d)", iteration))

		// Make API call
		response, err := ma.client.Responses.New(ctx, *params)
		if err != nil {
			ma.logError("API call failed", "iteration", iteration, "error", err)
			return "", fmt.Errorf("API call failed on iteration %d: %w", iteration, err)
		}

		if response == nil {
			ma.logError("Received nil response", "iteration", iteration)
			return "", fmt.Errorf("received nil response on iteration %d", iteration)
		}

		// Stream reasoning content (model's thoughts)
		ma.streamReasoningContent(response)

		// Handle tool calls and stream their plans
		shouldContinue, err := ma.handleToolCalls(params, response)
		if err != nil {
			ma.logError("Tool call handling failed", "iteration", iteration, "error", err)
			return "", fmt.Errorf("tool call handling failed on iteration %d: %w", iteration, err)
		}

		// If no tool calls were made, we're done
		if !shouldContinue {
			ma.lastResponseID = response.ID
			result := response.OutputText()
			ma.logInfo("Processing completed successfully",
				"iteration", iteration,
				"resultLength", len(result))
			ma.sendStream("✅ Processing completed")
			return result, nil
		}

		// Log the current state for debugging
		ma.logDebugInfo(params, iteration)
	}

	ma.logWarn("Exceeded maximum iterations", "maxIterations", ma.maxIterations)
	return "", fmt.Errorf("exceeded maximum iterations (%d) without completion", ma.maxIterations)
}

// streamReasoningContent extracts and streams the model's reasoning/thoughts
func (ma *TuviMasterAgent) streamReasoningContent(response *responses.Response) {
	reasoningCount := 0
	totalOutputItems := len(response.Output)

	ma.logDebug("Checking response for reasoning content",
		"totalOutputItems", totalOutputItems)

	for i, outputItem := range response.Output {
		ma.logDebug("Processing output item",
			"index", i,
			"type", outputItem.Type)

		if outputItem.Type == "reasoning" {
			reasoningItem := outputItem.AsReasoning()
			reasoningCount++

			ma.logDebug("Found reasoning item",
				"id", reasoningItem.ID,
				"status", reasoningItem.Status,
				"summaryCount", len(reasoningItem.Summary))

			// Stream the reasoning summary if available
			hasReasoningContent := false
			if len(reasoningItem.Summary) > 0 {
				ma.sendStream("💭 Model's thought process:")
				for j, summary := range reasoningItem.Summary {
					ma.logDebug("Processing reasoning summary",
						"index", j,
						"type", summary.Type,
						"textLength", len(summary.Text))

					if summary.Type == "summary_text" && summary.Text != "" {
						// Stream reasoning summary text
						ma.sendStream(fmt.Sprintf("   %s", summary.Text))
						ma.logDebug("Streamed reasoning summary", "text", summary.Text)
						hasReasoningContent = true
					}
				}
			}

			// If no detailed reasoning is available, provide a helpful message
			if !hasReasoningContent {
				ma.logDebug("Reasoning item has no accessible summary content")
				ma.sendStream("💭 Model is analyzing the request and planning response...")
				ma.sendStream("   (Detailed reasoning content not available in current API response)")
			}
		}
	}

	if reasoningCount > 0 {
		ma.logTrace("Streamed reasoning content", "reasoningItemCount", reasoningCount)
	} else {
		ma.logDebug("No reasoning content found in response")
	}
}

// handleToolCalls processes tool calls from the response and streams tool call plans
func (ma *TuviMasterAgent) handleToolCalls(params *responses.ResponseNewParams, response *responses.Response) (bool, error) {
	// Handle tool calls
	toolInputs, toolOutputs, err := ma.tool.HandleToolCalls(response.Output)
	if err != nil {
		ma.logError("Tool handling failed", "error", err)
		return false, fmt.Errorf("tool handling failed: %w", err)
	}

	// If no tool calls were made, processing is complete
	if len(toolOutputs) == 0 {
		ma.logTrace("No tool calls found, processing complete")
		return false, nil
	}

	// Stream tool call plan
	ma.streamToolCallPlan(toolInputs)

	// Add reasoning items to the input list
	ma.addReasoningItems(params, response)

	// Stream parallel execution status
	if len(toolInputs) > 1 {
		ma.sendStream("⚡ Executing tools in parallel...")
	}

	// Add function calls and their outputs to the input list
	for i, output := range toolOutputs {
		if i >= len(toolInputs) {
			ma.logError("Mismatch between tool inputs and outputs",
				"inputCount", len(toolInputs),
				"outputCount", len(toolOutputs))
			return false, fmt.Errorf("mismatch between tool inputs and outputs")
		}

		input := toolInputs[i]

		ma.logTrace("Processing function call", "functionCallID", input.ID, "callID", input.CallID)

		// Stream tool execution result
		ma.streamToolCallResult(input.Name, output)

		// Add function call parameter
		functionCallParam := responses.ResponseFunctionToolCallParam{
			Name:      input.Name,
			CallID:    input.CallID,
			Arguments: input.Arguments,
			ID:        openai.String(input.ID),
			Status:    input.Status,
			Type:      input.Type,
		}

		params.Input.OfInputItemList = append(params.Input.OfInputItemList,
			responses.ResponseInputItemUnionParam{OfFunctionCall: &functionCallParam})
		params.Input.OfInputItemList = append(params.Input.OfInputItemList,
			responses.ResponseInputItemUnionParam{OfFunctionCallOutput: &output})

		ma.logTrace("Added tool call to input list",
			"toolName", input.Name,
			"callID", input.CallID)
	}

	// Stream completion status for parallel execution
	if len(toolInputs) > 1 {
		ma.sendStream("🎯 All parallel tool executions completed")
	}

	return true, nil
}

// streamToolCallPlan streams information about the tool calls the model plans to make
func (ma *TuviMasterAgent) streamToolCallPlan(toolInputs []responses.ResponseFunctionToolCall) {
	if len(toolInputs) == 0 {
		return
	}

	ma.sendStream("🔧 Model's tool execution plan:")

	if len(toolInputs) > 1 {
		ma.sendStream(fmt.Sprintf("⚡ Executing %d tools in parallel:", len(toolInputs)))
	}

	for i, input := range toolInputs {
		// Stream the tool call plan
		toolName := input.Name
		if len(toolInputs) > 1 {
			ma.sendStream(fmt.Sprintf("   %d. [Parallel] Calling tool: %s", i+1, toolName))
		} else {
			ma.sendStream(fmt.Sprintf("   %d. Calling tool: %s", i+1, toolName))
		}

		// Try to parse and display tool arguments in a readable format
		if input.Arguments != "" {
			// Try to format JSON arguments nicely
			var args map[string]interface{}
			if err := json.Unmarshal([]byte(input.Arguments), &args); err == nil {
				// Successfully parsed JSON, display key-value pairs
				ma.sendStream("      With parameters:")
				for key, value := range args {
					ma.sendStream(fmt.Sprintf("        %s: %v", key, value))
				}
			} else {
				// Not valid JSON or failed to parse, display as is
				ma.sendStream(fmt.Sprintf("      Arguments: %s", input.Arguments))
			}
		}

		ma.logDebug("Streamed tool call plan",
			"toolName", toolName,
			"callID", input.CallID,
			"arguments", input.Arguments)
	}

	if len(toolInputs) > 1 {
		ma.sendStream(fmt.Sprintf("📋 Total tools to execute in parallel: %d", len(toolInputs)))
	} else {
		ma.sendStream(fmt.Sprintf("📋 Total tools to execute: %d", len(toolInputs)))
	}
}

// streamToolCallResult streams the result of a tool call execution
func (ma *TuviMasterAgent) streamToolCallResult(toolName string, output responses.ResponseInputItemFunctionCallOutputParam) {
	ma.sendStream(fmt.Sprintf("✅ Tool '%s' executed successfully", toolName))

	// Stream a summary of the output if it's not too long
	if output.Output != "" {
		outputStr := output.Output
		// Truncate very long outputs for streaming
		const maxOutputLength = 200
		if len(outputStr) > maxOutputLength {
			outputStr = outputStr[:maxOutputLength] + "... [truncated]"
		}
		ma.sendStream(fmt.Sprintf("   Result: %s", outputStr))
	}

	ma.logDebug("Streamed tool call result", "toolName", toolName)
}

// addReasoningItems adds reasoning items from the response to the input list
func (ma *TuviMasterAgent) addReasoningItems(params *responses.ResponseNewParams, response *responses.Response) {
	reasoningCount := 0
	for _, outputItem := range response.Output {
		if outputItem.Type == "reasoning" {
			reasoningItem := outputItem.AsReasoning()
			reasoningParam := responses.ResponseReasoningItemParam{
				ID:      reasoningItem.ID,
				Status:  reasoningItem.Status,
				Type:    reasoningItem.Type,
				Summary: make([]responses.ResponseReasoningItemSummaryParam, 0),
			}
			params.Input.OfInputItemList = append(params.Input.OfInputItemList,
				responses.ResponseInputItemUnionParam{OfReasoning: &reasoningParam})
			reasoningCount++
		}
	}

	if reasoningCount > 0 {
		ma.logTrace("Added reasoning items to input list", "count", reasoningCount)
	}
}

// logDebugInfo logs debug information about the current processing state
func (ma *TuviMasterAgent) logDebugInfo(params *responses.ResponseNewParams, iteration int) {
	jsonData, err := json.MarshalIndent(params, "", "  ")
	if err == nil {
		ma.logTrace("Request payload",
			"iteration", iteration,
			"payload", string(jsonData))
	}
}

// loadInstructionFile loads the instruction file content
func loadInstructionFile(filePath string) (string, error) {
	if filePath == "" {
		return "", fmt.Errorf("instruction file path cannot be empty")
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read instruction file %s: %w", filePath, err)
	}

	if len(content) == 0 {
		return "", fmt.Errorf("instruction file %s is empty", filePath)
	}

	return string(content), nil
}
