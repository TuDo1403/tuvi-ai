package agent

import (
	"context"
	"errors"
	"fmt"
	"tuvi/internal/config"
	"tuvi/internal/util"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
	"golang.org/x/time/rate"
)

// KnowledgeAgent handles knowledge-based queries using vector store search
type KnowledgeAgent struct {
	*BaseAgent
	rateLimiter *rate.Limiter
	semaphore   chan struct{}            // For controlling concurrent requests
	ctxLogger   *config.ContextualLogger // Enhanced logger with function context
}

// NewKnowledgeAgent creates a new TuVi knowledge agent
func NewKnowledgeAgent(ctx context.Context, client *openai.Client, tool ToolInterface, config *AgentConfig, globalConfig *config.Config) (*KnowledgeAgent, error) {
	// Set default values if not provided
	if config.MaxReturnOutput == 0 {
		config.MaxReturnOutput = 20 // Default value
	}

	if config.VectorStoreID == "" {
		return nil, fmt.Errorf("vector store ID is required for knowledge agent")
	}

	// Set default values specific to knowledge agent
	if config.Type == "" {
		config.Type = AgentTypeKnowledge
	}

	baseAgent := NewBaseAgent(ctx, client, tool, config, globalConfig)

	// Initialize rate limiter using golang.org/x/time/rate
	// Create rate limiter with requests per second and burst capacity
	rateLimiter := rate.NewLimiter(
		rate.Limit(globalConfig.KnowledgeAgentRateLimit), // requests per second
		globalConfig.KnowledgeAgentBurstLimit,            // burst capacity
	)

	// Create semaphore for concurrent request limiting
	semaphore := make(chan struct{}, globalConfig.KnowledgeAgentMaxConcurrent)

	// Create contextual logger for enhanced logging
	ctxLogger := globalConfig.GetContextualLoggerForComponent("KnowledgeAgent")

	ctxLogger.Info("Knowledge agent rate limiter initialized",
		"rateLimit", globalConfig.KnowledgeAgentRateLimit,
		"burstLimit", globalConfig.KnowledgeAgentBurstLimit,
		"maxConcurrent", globalConfig.KnowledgeAgentMaxConcurrent,
		"queueTimeout", globalConfig.KnowledgeAgentQueueTimeout)

	return &KnowledgeAgent{
		BaseAgent:   baseAgent,
		rateLimiter: rateLimiter,
		semaphore:   semaphore,
		ctxLogger:   ctxLogger,
	}, nil
}

// ProccessQuery processes a user query using vector store search and optional synthesis
func (ka *KnowledgeAgent) ProccessQuery(query string) (string, error) {
	if query == "" {
		return "", fmt.Errorf("query cannot be empty")
	}

	ka.ctxLogger.Debug("Processing user query", "query", query)
	ka.sendDebug(fmt.Sprintf("Processing query: %s", query))

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ka.ctx, ka.config.Timeout)
	defer cancel()

	// Acquire semaphore (concurrent request limit)
	ka.sendStream("⏳ Waiting for concurrent request slot...")
	select {
	case ka.semaphore <- struct{}{}:
		// Successfully acquired semaphore
		defer func() { <-ka.semaphore }() // Release on exit
	case <-ctx.Done():
		return "", fmt.Errorf("timeout waiting for concurrent request slot: %w", ctx.Err())
	}

	// Wait for rate limiter permit
	ka.sendStream("⏳ Waiting for rate limit permit...")
	if err := ka.rateLimiter.Wait(ctx); err != nil {
		ka.ctxLogger.Error("Failed to acquire rate limiter permit", "error", err)
		return "", fmt.Errorf("rate limiter wait: %w", err)
	}

	ka.sendStream("🔓 Rate limit permit acquired, processing request...")
	tokens := ka.rateLimiter.Tokens()
	concurrentAvailable := len(ka.semaphore)
	ka.ctxLogger.Debug("Rate limiter stats", "availableTokens", tokens, "concurrentSlots", concurrentAvailable)

	// Search vector store
	content, err := ka.searchVectorStore(ctx, query)
	if err != nil {
		ka.ctxLogger.Error("Vector store search failed", "error", err)
		return "", fmt.Errorf("vector store search failed: %w", err)
	}

	// Return content directly if no synthesis is required
	if !ka.config.ShouldSynthesize {
		ka.ctxLogger.Debug("No synthesis required, returning content directly")
		ka.sendDebug("Returning content without synthesis")
		return content, nil
	}

	// Synthesize response
	synthesizedResponse, err := ka.synthesizeResponse(ctx, query, content)
	if err != nil {
		ka.ctxLogger.Error("Response synthesis failed", "error", err)
		return "", fmt.Errorf("response synthesis failed: %w", err)
	}

	ka.ctxLogger.Debug("Successfully synthesized response")
	ka.sendDebug("Response synthesized successfully")

	return synthesizedResponse, nil
}

// Close closes the knowledge agent and cleans up resources
func (ka *KnowledgeAgent) Close() error {
	ka.ctxLogger.Debug("Closing knowledge agent")

	// Close base agent
	return ka.BaseAgent.Close()
}

// GetRateLimiterStats returns current rate limiter statistics
func (ka *KnowledgeAgent) GetRateLimiterStats() (int, int) {
	return int(ka.rateLimiter.Tokens()), len(ka.semaphore)
}

// searchVectorStore performs the vector store search
func (ka *KnowledgeAgent) searchVectorStore(ctx context.Context, query string) (string, error) {
	ka.sendStream("Searching knowledge base...")

	searchParams := openai.VectorStoreSearchParams{
		Query: openai.VectorStoreSearchParamsQueryUnion{
			OfString: openai.String(query),
		},
		MaxNumResults: openai.Int(int64(ka.config.MaxReturnOutput)),
		RewriteQuery:  openai.Bool(true),
	}

	ka.ctxLogger.Trace("Executing vector store search",
		"vectorStoreID", ka.config.VectorStoreID,
		"maxResults", ka.config.MaxReturnOutput)

	response, err := ka.client.VectorStores.Search(ctx, ka.config.VectorStoreID, searchParams)
	if err != nil {
		// Handle OpenAI API errors specifically
		var apiErr *openai.Error
		if errors.As(err, &apiErr) {
			ka.ctxLogger.Error("OpenAI API error during vector search",
				"error", string(apiErr.DumpRequest(true)))
			return "", fmt.Errorf("OpenAI API error: %w", err)
		}
		ka.ctxLogger.Error("Vector store search request failed", "error", err)
		return "", fmt.Errorf("vector store search request failed: %w", err)
	}

	if response == nil {
		ka.ctxLogger.Error("Vector store search returned nil response")
		return "", fmt.Errorf("vector store search returned nil response")
	}

	// Format the response using the utility function
	content, err := util.FormatVectorSearchResponse(response)
	if err != nil {
		ka.ctxLogger.Error("Failed to format vector search response", "error", err)
		return "", fmt.Errorf("failed to format vector search response: %w", err)
	}

	ka.ctxLogger.Debug("Vector search completed successfully",
		"contentLength", len(content))
	ka.sendStream("Knowledge base search completed")
	return content, nil
}

// synthesizeResponse synthesizes the vector search results into a coherent response
func (ka *KnowledgeAgent) synthesizeResponse(ctx context.Context, query, content string) (string, error) {
	ka.sendStream("Synthesizing response...")

	instruction := fmt.Sprintf(
		"User query: %s\nProduce a concise answer to the query based on the provided sources. "+
			"Don't ever guess. Use the provided knowledge ONLY.",
		query,
	)

	params := responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String(content),
		},
		Instructions:    openai.String(instruction),
		Model:           ka.config.Model,
		MaxOutputTokens: ka.GetMaxOutputTokens(),
	}

	ka.ctxLogger.Trace("Executing synthesis request",
		"model", ka.config.Model,
		"contentLength", len(content))

	response, err := ka.client.Responses.New(ctx, params)
	if err != nil {
		ka.ctxLogger.Error("Synthesis request failed", "error", err)
		return "", fmt.Errorf("synthesis request failed: %w", err)
	}

	if response == nil {
		ka.ctxLogger.Error("Synthesis returned nil response")
		return "", fmt.Errorf("synthesis returned nil response")
	}

	outputText := response.OutputText()
	if outputText == "" {
		ka.ctxLogger.Warn("Synthesis returned empty response")
		return "", fmt.Errorf("synthesis returned empty response")
	}

	ka.ctxLogger.Debug("Synthesis completed successfully",
		"responseLength", len(outputText))
	ka.sendStream("Response synthesis completed")
	return outputText, nil
}
