package agent

import (
	"fmt"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

// OpenAIClients holds both default and semantic search OpenAI clients
type OpenAIClients struct {
	Default  openai.Client
	Semantic openai.Client
}

// CreateOpenAIClients creates both default and semantic search OpenAI clients
func CreateOpenAIClients(apiKey, semanticAPIKey string) (*OpenAIClients, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("OpenAI API key is required")
	}
	if semanticAPIKey == "" {
		return nil, fmt.Errorf("Semantic Search API key is required")
	}

	defaultClient := openai.NewClient(option.WithAPIKey(apiKey))
	semanticClient := openai.NewClient(option.WithAPIKey(semanticAPIKey))

	return &OpenAIClients{
		Default:  defaultClient,
		Semantic: semanticClient,
	}, nil
}
