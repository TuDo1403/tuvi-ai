package agent

import (
	"context"
	"errors"
	"fmt"
	"tuvi/internal/tool"
	"tuvi/internal/util"

	"github.com/ethereum/go-ethereum/log"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
)

type TuviKnowledgeAgent struct {
	Agent
	shouldSynthesize bool
	maxReturnOutput  int
}

func NewTuviKnowledgeAgent(client *openai.Client, ctx context.Context, tool *tool.Tool, vectorStoreId string, model string, maxOutputTokens, maxReturnOutput int, shouldSynthesize bool) *TuviKnowledgeAgent {
	return &TuviKnowledgeAgent{
		Agent:            *NewAgent(ctx, client, tool, "tuvi_knowledge_agent", make(chan string), false, model, vectorStoreId),
		shouldSynthesize: shouldSynthesize,
		maxReturnOutput:  maxReturnOutput,
	}
}

func (tka *TuviKnowledgeAgent) ProcessUserQuery(query string) (string, error) {
	log.Debug("[TuviKnowledgeAgent] Processing user query:", "Query", query)

	res, err := tka.client.VectorStores.Search(tka.ctx, tka.vectorStoreId, openai.VectorStoreSearchParams{
		Query: openai.VectorStoreSearchParamsQueryUnion{
			OfString: openai.String(query),
		},
		MaxNumResults: openai.Int(int64(tka.maxReturnOutput)),
	})

	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			log.Error("OpenAI API error", "error", string(apierr.DumpRequest(true)))
			return "", err
		}
		log.Error("Vector store search failed", "error", err)
		return "", err
	}
	if res == nil {
		log.Error("Vector store search returned nil response")
		return "", fmt.Errorf("vector store search returned nil response")
	}

	content, err := util.FormatVectorSearchResponse(res)
	if err != nil {
		log.Error("Failed to format vector search response", "error", err)
		return "", err
	}

	if !tka.shouldSynthesize {
		log.Debug("[TuviKnowledgeAgent] No synthesis required, returning content directly:", "Content", content)
		return content, nil
	}

	// fmt.Println("Search results:", content)
	instruction := fmt.Sprintf("User query: %s\n Produce a concise answer to the query based on the provided sources. Don't ever guess. Use the provided knowledge ONLY.", query)

	param := responses.ResponseNewParams{
		Input:           responses.ResponseNewParamsInputUnion{OfString: openai.String(content)},
		Instructions:    openai.String(instruction),
		Model:           tka.model,
		MaxOutputTokens: tka.maxOutputTokens,
	}

	synthesizedResp, err := tka.client.Responses.New(tka.ctx, param)
	if err != nil {
		log.Error("Error synthesizing response:", "Error", err)
		return "", err
	}
	if synthesizedResp == nil {
		return "", err
	}

	log.Debug("[TuviKnowledgeAgent] Synthesized response:", "Response", synthesizedResp.OutputText())

	return synthesizedResp.OutputText(), nil
}
