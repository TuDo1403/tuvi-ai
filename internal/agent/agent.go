package agent

import (
	"context"
	"fmt"
	"time"
	"tuvi/internal/config"
	"tuvi/internal/tool"

	"github.com/ethereum/go-ethereum/log"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/responses"
)

// Agent represents the interface all agents must implement
type Agent interface {
	ProcessUserQuery(query string) (string, error)
	GetName() string
	GetType() AgentType
	Close() error
}

// AgentType represents the type of agent
type AgentType string

const (
	AgentTypeBase      AgentType = "base"
	AgentTypeKnowledge AgentType = "knowledge"
	AgentTypeMaster    AgentType = "master"
)

// AgentConfig holds configuration for all agent types
type AgentConfig struct {
	Name             string
	Type             AgentType
	Model            string
	VectorStoreID    string
	MaxOutputTokens  int64
	ShouldStream     bool
	ShouldSynthesize bool
	MaxReturnOutput  int

	Timeout time.Duration
}

// ToolInterface defines what tools need to provide to agents
type ToolInterface interface {
	RegisterAgent(name string, agent tool.AgentInterface)
	GetAgent(name string) (tool.AgentInterface, error)
	GetTools() []responses.ToolUnionParam
	HandleToolCalls(calls []responses.ResponseOutputItemUnion) ([]responses.ResponseFunctionToolCall, []responses.ResponseInputItemFunctionCallOutputParam, error)
}

// BaseAgent provides common functionality for all agents
type BaseAgent struct {
	config    *AgentConfig
	globalCfg *config.Config
	tool      ToolInterface
	client    *openai.Client
	ctx       context.Context
	streamCh  chan string
	debugCh   chan string
	logger    log.Logger

	lastResponseID string
}

// NewBaseAgent creates a new base agent with the provided configuration
func NewBaseAgent(ctx context.Context, client *openai.Client, tool ToolInterface, agentConfig *AgentConfig, globalConfig *config.Config) *BaseAgent {
	// Set default timeout if not provided
	if agentConfig.Timeout == 0 {
		agentConfig.Timeout = globalConfig.DefaultTimeout
	}

	logger := globalConfig.GetLoggerForComponent(agentConfig.Name)

	return &BaseAgent{
		ctx:       ctx,
		client:    client,
		tool:      tool,
		config:    agentConfig,
		globalCfg: globalConfig,
		logger:    logger,
		streamCh:  make(chan string, globalConfig.StreamBufferSize),
		debugCh:   make(chan string, globalConfig.DebugBufferSize),
	}
}

// GetName returns the agent's name
func (ba *BaseAgent) GetName() string {
	return ba.config.Name
}

// GetType returns the agent's type
func (ba *BaseAgent) GetType() AgentType {
	return ba.config.Type
}

// String returns a string representation of the agent
func (ba *BaseAgent) String() string {
	return fmt.Sprintf("%s (%s)", ba.config.Name, ba.config.Type)
}

// GetStreamChannel returns the receive-only stream channel
func (ba *BaseAgent) GetStreamChannel() <-chan string {
	return ba.streamCh
}

// GetDebugChannel returns the receive-only debug channel
func (ba *BaseAgent) GetDebugChannel() <-chan string {
	return ba.debugCh
}

// GetLogger returns the agent's logger
func (ba *BaseAgent) GetLogger() log.Logger {
	return ba.logger
}

// Close closes the agent and cleans up resources
func (ba *BaseAgent) Close() error {
	ba.logger.Debug("Closing base agent", "name", ba.config.Name)

	// Close channels
	close(ba.streamCh)
	close(ba.debugCh)

	ba.logger.Info("Base agent closed successfully", "name", ba.config.Name)
	return nil
}

// ProcessUserQuery provides a default implementation that should be overridden
func (ba *BaseAgent) ProcessUserQuery(query string) (string, error) {
	ba.logger.Debug("Processing query", "query", query)
	return fmt.Sprintf("Base agent (%s) processed query: %s", ba.config.Name, query), nil
}

// GetMaxOutputTokens returns the max output tokens as OpenAI parameter
func (ba *BaseAgent) GetMaxOutputTokens() param.Opt[int64] {
	if ba.config.MaxOutputTokens > 0 {
		return openai.Int(ba.config.MaxOutputTokens)
	}
	return param.Opt[int64]{}
}

// WithTimeout creates a context with timeout for operations
func (ba *BaseAgent) WithTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(ba.ctx, ba.config.Timeout)
}

// logTrace logs a trace message if trace level is enabled
func (ba *BaseAgent) logTrace(msg string, keyvals ...interface{}) {
	if ba.globalCfg.IsLogLevelEnabled("trace") {
		ba.logger.Trace(msg, keyvals...)
	}
}

// logDebug logs a debug message if debug level is enabled
func (ba *BaseAgent) logDebug(msg string, keyvals ...interface{}) {
	if ba.globalCfg.IsLogLevelEnabled("debug") {
		ba.logger.Debug(msg, keyvals...)
	}
}

// logInfo logs an info message if info level is enabled
func (ba *BaseAgent) logInfo(msg string, keyvals ...interface{}) {
	if ba.globalCfg.IsLogLevelEnabled("info") {
		ba.logger.Info(msg, keyvals...)
	}
}

// logWarn logs a warning message if warn level is enabled
func (ba *BaseAgent) logWarn(msg string, keyvals ...interface{}) {
	if ba.globalCfg.IsLogLevelEnabled("warn") {
		ba.logger.Warn(msg, keyvals...)
	}
}

// logError logs an error message if error level is enabled
func (ba *BaseAgent) logError(msg string, keyvals ...interface{}) {
	if ba.globalCfg.IsLogLevelEnabled("error") {
		ba.logger.Error(msg, keyvals...)
	}
}

// logCrit logs a critical message if crit level is enabled
func (ba *BaseAgent) logCrit(msg string, keyvals ...interface{}) {
	if ba.globalCfg.IsLogLevelEnabled("crit") {
		ba.logger.Crit(msg, keyvals...)
	}
}

// sendDebug sends a debug message if debug channel is available
func (ba *BaseAgent) sendDebug(message string) {
	// Also log it using structured logger
	ba.logDebug("Debug message", "message", message)

	select {
	case ba.debugCh <- message:
	default:
		// Don't block if debug channel is full
	}
}

// sendStream sends a stream message if stream channel is available
func (ba *BaseAgent) sendStream(message string) {
	select {
	case ba.streamCh <- message:
	default:
		// Don't block if stream channel is full
	}
}
