package agent

import (
	"context"
	"fmt"
	"tuvi/internal/tool"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/param"
)

type Agent struct {
	Name            string
	role            string
	tool            *tool.Tool
	streamCh        chan string
	debugCh         chan string
	shouldStream    bool
	model           string
	vectorStoreId   string
	lastResponseId  string
	maxOutputTokens param.Opt[int64]

	client *openai.Client
	ctx    context.Context
}

func NewAgent(ctx context.Context, client *openai.Client, tool *tool.Tool, role string, streamCh chan string, shouldStream bool, model string, vectorStoreId string) *Agent {
	return &Agent{
		role:          role,
		streamCh:      streamCh,
		shouldStream:  shouldStream,
		model:         model,
		vectorStoreId: vectorStoreId,
		client:        client,
		ctx:           ctx,
		tool:          tool,
	}
}

func (a *Agent) ReceiveOnlyCh() chan<- string {
	return a.streamCh
}

func (a *Agent) String() string {
	return a.Name
}

func (a *Agent) ProcessUserQuery(query string) (string, error) {
	// Base agent implementation - should be overridden by specific agent types
	return fmt.Sprintf("Base agent processed query: %s", query), nil
}
