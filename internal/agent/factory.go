package agent

import (
	"context"
	"fmt"
	"tuvi/internal/config"

	"github.com/ethereum/go-ethereum/log"
	"github.com/openai/openai-go"
)

// AgentFactory handles the creation of different agent types
type AgentFactory struct {
	defaultClient  *openai.Client
	semanticClient *openai.Client
	tool           ToolInterface
	ctx            context.Context
	globalConfig   *config.Config
	logger         log.Logger
}

// NewAgentFactory creates a new agent factory with a default client
func NewAgentFactory(ctx context.Context, defaultClient *openai.Client, tool ToolInterface, globalConfig *config.Config) *AgentFactory {
	logger := globalConfig.GetLoggerForComponent("AgentFactory")

	return &AgentFactory{
		defaultClient: defaultClient,
		tool:          tool,
		ctx:           ctx,
		globalConfig:  globalConfig,
		logger:        logger,
	}
}

// NewAgentFactoryWithClients creates a new agent factory with both default and semantic clients
func NewAgentFactoryWithClients(ctx context.Context, defaultClient, semanticClient *openai.Client, tool ToolInterface, globalConfig *config.Config) *AgentFactory {
	logger := globalConfig.GetLoggerForComponent("AgentFactory")

	return &AgentFactory{
		defaultClient:  defaultClient,
		semanticClient: semanticClient,
		tool:           tool,
		ctx:            ctx,
		globalConfig:   globalConfig,
		logger:         logger,
	}
}

// SetSemanticClient sets the semantic search client for knowledge agents
func (af *AgentFactory) SetSemanticClient(client *openai.Client) {
	af.semanticClient = client
	af.logger.Debug("Semantic client set for knowledge agents")
}

// CreateAgent creates an agent based on the provided configuration
func (af *AgentFactory) CreateAgent(config *AgentConfig) (Agent, error) {
	if config == nil {
		af.logger.Error("Agent configuration cannot be nil")
		return nil, fmt.Errorf("agent configuration cannot be nil")
	}

	if err := af.validateConfig(config); err != nil {
		af.logger.Error("Invalid configuration", "error", err)
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	af.logger.Debug("Creating agent",
		"type", config.Type,
		"name", config.Name,
		"model", config.Model)

	switch config.Type {
	case AgentTypeKnowledge:
		return af.createKnowledgeAgent(config)
	case AgentTypePlanner:
		return af.createPlannerAgent(config)
	case AgentTypeBase:
		agent := af.createBaseAgent(config)
		af.logger.Info("Base agent created successfully", "name", config.Name)
		return agent, nil
	default:
		af.logger.Error("Unknown agent type", "type", config.Type)
		return nil, fmt.Errorf("unknown agent type: %s", config.Type)
	}
}

// CreateKnowledgeAgent creates a knowledge agent with simplified parameters
func (af *AgentFactory) CreateKnowledgeAgent(name, model, vectorStoreID string, maxReturnOutput int, shouldSynthesize bool) (Agent, error) {
	// Get global configuration for defaults
	globalConfig := af.globalConfig

	config := &AgentConfig{
		Name:             name,
		Type:             AgentTypeKnowledge,
		Model:            model,
		VectorStoreID:    vectorStoreID,
		MaxOutputTokens:  int64(globalConfig.MaxOutputTokens),
		MaxReturnOutput:  maxReturnOutput,
		ShouldSynthesize: shouldSynthesize,
		Timeout:          globalConfig.KnowledgeTimeout,
	}

	af.logger.Debug("Creating knowledge agent with simplified parameters",
		"name", name,
		"model", model,
		"vectorStoreID", vectorStoreID,
		"maxReturnOutput", maxReturnOutput,
		"shouldSynthesize", shouldSynthesize)

	return af.CreateAgent(config)
}

// CreatePlannerAgent creates a planner agent with simplified parameters
func (af *AgentFactory) CreatePlannerAgent(name, model string, maxOutputTokens int64) (Agent, error) {
	// Get global configuration for defaults
	globalConfig := af.globalConfig

	config := &AgentConfig{
		Name:            name,
		Type:            AgentTypePlanner,
		Model:           model,
		MaxOutputTokens: maxOutputTokens,
		Timeout:         globalConfig.PlannerTimeout,
	}

	af.logger.Debug("Creating planner agent with simplified parameters",
		"name", name,
		"model", model,
		"maxOutputTokens", maxOutputTokens)

	return af.CreateAgent(config)
}

// CreateBaseAgent creates a base agent with simplified parameters
func (af *AgentFactory) CreateBaseAgent(name, model string) Agent {
	// Get global configuration for defaults
	globalConfig := af.globalConfig

	config := &AgentConfig{
		Name:    name,
		Type:    AgentTypeBase,
		Model:   model,
		Timeout: globalConfig.DefaultTimeout,
	}

	af.logger.Debug("Creating base agent with simplified parameters",
		"name", name,
		"model", model)

	return af.createBaseAgent(config)
}

// createKnowledgeAgent creates a knowledge agent using the semantic client
func (af *AgentFactory) createKnowledgeAgent(config *AgentConfig) (Agent, error) {
	// Use semantic client for knowledge agents if available, otherwise use default
	client := af.semanticClient
	if client == nil {
		client = af.defaultClient
		af.logger.Warn("Semantic client not set, using default client for knowledge agent",
			"name", config.Name)
	}

	agent, err := NewKnowledgeAgent(af.ctx, client, af.tool, config, af.globalConfig)
	if err != nil {
		af.logger.Error("Failed to create knowledge agent",
			"name", config.Name,
			"error", err)
		return nil, err
	}

	af.logger.Info("Knowledge agent created successfully",
		"name", config.Name,
		"vectorStoreID", config.VectorStoreID,
		"clientType", func() string {
			if af.semanticClient != nil {
				return "semantic"
			}
			return "default"
		}())
	return agent, nil
}

// createPlannerAgent creates a planner agent using the default client
func (af *AgentFactory) createPlannerAgent(config *AgentConfig) (Agent, error) {
	agent, err := NewPlannerAgent(af.ctx, af.defaultClient, af.tool, config, af.globalConfig)
	if err != nil {
		af.logger.Error("Failed to create planner agent",
			"name", config.Name,
			"error", err)
		return nil, err
	}

	af.logger.Info("Planner agent created successfully",
		"name", config.Name)
	return agent, nil
}

// createBaseAgent creates a base agent using the default client
func (af *AgentFactory) createBaseAgent(config *AgentConfig) *BaseAgent {
	return NewBaseAgent(af.ctx, af.defaultClient, af.tool, config, af.globalConfig)
}

// validateConfig validates agent configuration
func (af *AgentFactory) validateConfig(config *AgentConfig) error {
	if config.Name == "" {
		return fmt.Errorf("agent name cannot be empty")
	}

	if config.Type == "" {
		return fmt.Errorf("agent type cannot be empty")
	}

	if config.Model == "" {
		return fmt.Errorf("agent model cannot be empty")
	}

	// Get global configuration for defaults
	globalConfig := af.globalConfig

	// Type-specific validations
	switch config.Type {
	case AgentTypeKnowledge:
		if config.VectorStoreID == "" {
			config.VectorStoreID = globalConfig.VectorStoreID
		}
		if config.MaxOutputTokens == 0 {
			config.MaxOutputTokens = int64(globalConfig.KnowledgeMaxTokens)
		}
		if config.Timeout == 0 {
			config.Timeout = globalConfig.KnowledgeTimeout
		}

	case AgentTypePlanner:
		if config.MaxOutputTokens == 0 {
			config.MaxOutputTokens = int64(globalConfig.PlannerMaxTokens)
		}
		if config.Timeout == 0 {
			config.Timeout = globalConfig.PlannerTimeout
		}

	case AgentTypeBase:
		if config.MaxOutputTokens == 0 {
			config.MaxOutputTokens = int64(globalConfig.MaxOutputTokens)
		}
		if config.Timeout == 0 {
			config.Timeout = globalConfig.DefaultTimeout
		}

	default:
		return fmt.Errorf("unknown agent type: %s", config.Type)
	}

	af.logger.Debug("Agent configuration validated",
		"name", config.Name,
		"type", config.Type,
		"model", config.Model,
		"timeout", config.Timeout)

	return nil
}

//──────────────────────────────────────────────────────────────────────────────
// Agent Manager
//──────────────────────────────────────────────────────────────────────────────

// AgentManager manages multiple agents and their lifecycle
type AgentManager struct {
	agents  map[string]Agent
	factory *AgentFactory
	logger  log.Logger
}

// NewAgentManager creates a new agent manager
func NewAgentManager(factory *AgentFactory) *AgentManager {
	logger := factory.globalConfig.GetLoggerForComponent("AgentManager")

	return &AgentManager{
		agents:  make(map[string]Agent),
		factory: factory,
		logger:  logger,
	}
}

// RegisterAgent registers an existing agent with the manager
func (am *AgentManager) RegisterAgent(name string, agent Agent) error {
	if name == "" {
		am.logger.Error("Agent name cannot be empty")
		return fmt.Errorf("agent name cannot be empty")
	}

	if agent == nil {
		am.logger.Error("Agent cannot be nil", "name", name)
		return fmt.Errorf("agent cannot be nil")
	}

	am.agents[name] = agent
	am.logger.Info("Agent registered successfully", "name", name, "type", agent.GetName())
	return nil
}

// GetAgent retrieves an agent by name
func (am *AgentManager) GetAgent(name string) (Agent, bool) {
	agent, exists := am.agents[name]
	if !exists {
		am.logger.Debug("Agent not found", "name", name)
	}
	return agent, exists
}

// CreateAndRegisterAgent creates and registers a new agent
func (am *AgentManager) CreateAndRegisterAgent(name string, config *AgentConfig) error {
	agent, err := am.factory.CreateAgent(config)
	if err != nil {
		am.logger.Error("Failed to create agent", "name", name, "error", err)
		return fmt.Errorf("failed to create agent %s: %w", name, err)
	}

	err = am.RegisterAgent(name, agent)
	if err != nil {
		am.logger.Error("Failed to register agent", "name", name, "error", err)
		return fmt.Errorf("failed to register agent %s: %w", name, err)
	}

	am.logger.Info("Agent created and registered successfully", "name", name)
	return nil
}

// ListAgents returns a list of all registered agent names
func (am *AgentManager) ListAgents() []string {
	names := make([]string, 0, len(am.agents))
	for name := range am.agents {
		names = append(names, name)
	}
	return names
}

// CloseAll closes all registered agents and clears the registry
func (am *AgentManager) CloseAll() error {
	var errors []error

	for name, agent := range am.agents {
		if err := agent.Close(); err != nil {
			am.logger.Error("Failed to close agent", "name", name, "error", err)
			errors = append(errors, fmt.Errorf("failed to close agent %s: %w", name, err))
		} else {
			am.logger.Debug("Agent closed successfully", "name", name)
		}
	}

	// Clear the registry
	am.agents = make(map[string]Agent)
	am.logger.Info("All agents closed and registry cleared")

	if len(errors) > 0 {
		return fmt.Errorf("errors occurred while closing agents: %v", errors)
	}

	return nil
}
