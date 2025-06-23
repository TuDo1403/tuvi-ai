package tool

import (
	"errors"
	"tuvi/internal/config"

	"github.com/ethereum/go-ethereum/log"
	"github.com/openai/openai-go/responses"
)

var (
	ErrAgentNotFound       = errors.New("agent not found")
	ErrUnknownFunctionCall = errors.New("unknown function call")
)

// Tool manages agents and provides tool functionality
type Tool struct {
	agents map[string]AgentInterface
	logger log.Logger
	config *config.Config
}

// NewTool creates a new Tool instance
func NewTool(cfg *config.Config) *Tool {
	return &Tool{
		agents: make(map[string]AgentInterface),
		logger: cfg.GetLoggerForComponent("Tool"),
		config: cfg,
	}
}

// RegisterAgent registers an agent with the given name
func (t *Tool) RegisterAgent(name string, agent AgentInterface) {
	if t.agents == nil {
		t.agents = make(map[string]AgentInterface)
	}
	t.agents[name] = agent
}

// GetAgent retrieves an agent by name
func (t *Tool) GetAgent(name string) (AgentInterface, error) {
	agent, exists := t.agents[name]
	if !exists {
		return nil, ErrAgentNotFound
	}
	return agent, nil
}

// GetTools returns the available tool definitions
func (t *Tool) GetTools() []responses.ToolUnionParam {
	return GetTools()
}
