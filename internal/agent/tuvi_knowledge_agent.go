package agent

import (
	"context"
	"errors"
	"fmt"
	"tuvi/internal/config"
	"tuvi/internal/util"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
)

// TuviKnowledgeAgent handles knowledge-based queries using vector store search
type TuviKnowledgeAgent struct {
	*BaseAgent
	rateLimiter *RateLimiter
}

// NewTuviKnowledgeAgent creates a new TuVi knowledge agent
func NewTuviKnowledgeAgent(ctx context.Context, client *openai.Client, tool ToolInterface, config *AgentConfig, globalConfig *config.Config) (*TuviKnowledgeAgent, error) {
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

	// Initialize rate limiter
	rateLimiter := NewRateLimiter(
		globalConfig.KnowledgeAgentMaxConcurrent,
		globalConfig.KnowledgeAgentRateLimit,
		globalConfig.KnowledgeAgentBurstLimit,
		globalConfig.KnowledgeAgentQueueTimeout,
		globalConfig.GetLoggerForComponent("KnowledgeAgentRateLimiter"),
	)

	return &TuviKnowledgeAgent{
		BaseAgent:   baseAgent,
		rateLimiter: rateLimiter,
	}, nil
}

// ProcessUserQuery processes a user query using vector store search and optional synthesis
func (ka *TuviKnowledgeAgent) ProcessUserQuery(query string) (string, error) {
	if query == "" {
		return "", fmt.Errorf("query cannot be empty")
	}

	ka.logDebug("Processing user query", "query", query)
	ka.sendDebug(fmt.Sprintf("Processing query: %s", query))

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ka.ctx, ka.config.Timeout)
	defer cancel()

	// Acquire rate limiter permit
	ka.sendStream("⏳ Waiting for rate limit permit...")
	if err := ka.rateLimiter.Acquire(ctx); err != nil {
		ka.logError("Failed to acquire rate limiter permit", "error", err)
		return "", fmt.Errorf("rate limiter: %w", err)
	}
	defer ka.rateLimiter.Release()

	ka.sendStream("🔓 Rate limit permit acquired, processing request...")
	concurrent, tokens := ka.rateLimiter.GetStats()
	ka.logDebug("Rate limiter stats", "concurrentSlots", concurrent, "tokenCount", tokens)

	// Search vector store
	content, err := ka.searchVectorStore(ctx, query)
	if err != nil {
		ka.logError("Vector store search failed", "error", err)
		return "", fmt.Errorf("vector store search failed: %w", err)
	}

	// Return content directly if no synthesis is required
	if !ka.config.ShouldSynthesize {
		ka.logDebug("No synthesis required, returning content directly")
		ka.sendDebug("Returning content without synthesis")
		return content, nil
	}

	// Synthesize response
	synthesizedResponse, err := ka.synthesizeResponse(ctx, query, content)
	if err != nil {
		ka.logError("Response synthesis failed", "error", err)
		return "", fmt.Errorf("response synthesis failed: %w", err)
	}

	ka.logDebug("Successfully synthesized response")
	ka.sendDebug("Response synthesized successfully")

	return synthesizedResponse, nil
}

// Close closes the knowledge agent and cleans up resources
func (ka *TuviKnowledgeAgent) Close() error {
	ka.logDebug("Closing knowledge agent")

	// Close rate limiter
	if ka.rateLimiter != nil {
		if err := ka.rateLimiter.Close(); err != nil {
			ka.logError("Failed to close rate limiter", "error", err)
		}
	}

	// Close base agent
	return ka.BaseAgent.Close()
}

// GetRateLimiterStats returns current rate limiter statistics
func (ka *TuviKnowledgeAgent) GetRateLimiterStats() (int, int) {
	if ka.rateLimiter != nil {
		return ka.rateLimiter.GetStats()
	}
	return 0, 0
}

// searchVectorStore performs the vector store search
func (ka *TuviKnowledgeAgent) searchVectorStore(ctx context.Context, query string) (string, error) {
	ka.sendStream("Searching knowledge base...")

	searchParams := openai.VectorStoreSearchParams{
		Query: openai.VectorStoreSearchParamsQueryUnion{
			OfString: openai.String(query),
		},
		MaxNumResults: openai.Int(int64(ka.config.MaxReturnOutput)),
		RewriteQuery:  openai.Bool(true),
	}

	ka.logTrace("Executing vector store search",
		"vectorStoreID", ka.config.VectorStoreID,
		"maxResults", ka.config.MaxReturnOutput)

	response, err := ka.client.VectorStores.Search(ctx, ka.config.VectorStoreID, searchParams)
	if err != nil {
		// Handle OpenAI API errors specifically
		var apiErr *openai.Error
		if errors.As(err, &apiErr) {
			ka.logError("OpenAI API error during vector search",
				"error", string(apiErr.DumpRequest(true)))
			return "", fmt.Errorf("OpenAI API error: %w", err)
		}
		ka.logError("Vector store search request failed", "error", err)
		return "", fmt.Errorf("vector store search request failed: %w", err)
	}

	if response == nil {
		ka.logError("Vector store search returned nil response")
		return "", fmt.Errorf("vector store search returned nil response")
	}

	// Format the response using the utility function
	content, err := util.FormatVectorSearchResponse(response)
	if err != nil {
		ka.logError("Failed to format vector search response", "error", err)
		return "", fmt.Errorf("failed to format vector search response: %w", err)
	}

	ka.logDebug("Vector search completed successfully",
		"contentLength", len(content))
	ka.sendStream("Knowledge base search completed")
	return content, nil
}

// synthesizeResponse synthesizes the vector search results into a coherent response
func (ka *TuviKnowledgeAgent) synthesizeResponse(ctx context.Context, query, content string) (string, error) {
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

	ka.logTrace("Executing synthesis request",
		"model", ka.config.Model,
		"contentLength", len(content))

	response, err := ka.client.Responses.New(ctx, params)
	if err != nil {
		ka.logError("Synthesis request failed", "error", err)
		return "", fmt.Errorf("synthesis request failed: %w", err)
	}

	if response == nil {
		ka.logError("Synthesis returned nil response")
		return "", fmt.Errorf("synthesis returned nil response")
	}

	outputText := response.OutputText()
	if outputText == "" {
		ka.logWarn("Synthesis returned empty response")
		return "", fmt.Errorf("synthesis returned empty response")
	}

	ka.logDebug("Synthesis completed successfully",
		"responseLength", len(outputText))
	ka.sendStream("Response synthesis completed")
	return outputText, nil
}
