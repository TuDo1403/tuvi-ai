package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"slices"

	"github.com/ethereum/go-ethereum/log"
	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// YamlConfig represents the structure of the YAML configuration file
type YamlConfig struct {
	API struct {
		VectorStoreID string `yaml:"vector_store_id"`
	} `yaml:"api"`

	Models struct {
		KnowledgeModel string `yaml:"knowledge_model"`
		PlannerModel   string `yaml:"planner_model"`
		BaseModel      string `yaml:"base_model"`
	} `yaml:"models"`

	Tokens struct {
		MaxOutputTokens    int `yaml:"max_output_tokens"`
		KnowledgeMaxTokens int `yaml:"knowledge_max_tokens"`
		PlannerMaxTokens   int `yaml:"planner_max_tokens"`
	} `yaml:"tokens"`

	Timeouts struct {
		DefaultTimeout   string `yaml:"default_timeout"`
		KnowledgeTimeout string `yaml:"knowledge_timeout"`
		PlannerTimeout   string `yaml:"planner_timeout"`
	} `yaml:"timeouts"`

	Server struct {
		Production        bool   `yaml:"production"`
		Port              string `yaml:"port"`
		ReadTimeout       string `yaml:"read_timeout"`
		WriteTimeout      string `yaml:"write_timeout"`
		ReadHeaderTimeout string `yaml:"read_header_timeout"`
		IdleTimeout       string `yaml:"idle_timeout"`
	} `yaml:"server"`

	Files struct {
		InstructionFilePath string `yaml:"instruction_file_path"`
	} `yaml:"files"`

	Buffers struct {
		StreamBufferSize int `yaml:"stream_buffer_size"`
		DebugBufferSize  int `yaml:"debug_buffer_size"`
	} `yaml:"buffers"`

	Agents struct {
		MaxIterations   int    `yaml:"max_iterations"`
		ReasoningEffort string `yaml:"reasoning_effort"`
	} `yaml:"agents"`

	RateLimiting struct {
		KnowledgeAgentMaxConcurrent int    `yaml:"knowledge_agent_max_concurrent"`
		KnowledgeAgentRateLimit     int    `yaml:"knowledge_agent_rate_limit"`
		KnowledgeAgentBurstLimit    int    `yaml:"knowledge_agent_burst_limit"`
		KnowledgeAgentQueueTimeout  string `yaml:"knowledge_agent_queue_timeout"`
	} `yaml:"rate_limiting"`

	ToolExecution struct {
		MaxParallelToolCalls int    `yaml:"max_parallel_tool_calls"`
		ToolCallTimeout      string `yaml:"tool_call_timeout"`
	} `yaml:"tool_execution"`

	Logging struct {
		LogLevel          string `yaml:"log_level"`
		LogFormat         string `yaml:"log_format"`
		LogToFile         bool   `yaml:"log_to_file"`
		LogFilePath       string `yaml:"log_file_path"`
		EnableColorOutput bool   `yaml:"enable_color_output"`
	} `yaml:"logging"`
}

// Config holds all application configuration
type Config struct {
	// API Configuration (sensitive keys from env, others from YAML)
	OpenAIAPIKey         string
	SemanticSearchAPIKey string
	VectorStoreID        string

	// Model Configuration
	KnowledgeModel string
	PlannerModel   string
	BaseModel      string

	// Token Limits
	MaxOutputTokens    int
	KnowledgeMaxTokens int
	PlannerMaxTokens   int

	// Timeout Configuration
	DefaultTimeout   time.Duration
	KnowledgeTimeout time.Duration
	PlannerTimeout   time.Duration

	// Server Configuration
	Production        bool
	Port              string
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration

	// File Paths
	InstructionFilePath string

	// Buffer Sizes
	StreamBufferSize int
	DebugBufferSize  int

	// Agent Configuration
	MaxIterations   int
	ReasoningEffort string

	// Rate Limiting Configuration
	KnowledgeAgentMaxConcurrent int
	KnowledgeAgentRateLimit     int           // requests per second
	KnowledgeAgentBurstLimit    int           // burst capacity
	KnowledgeAgentQueueTimeout  time.Duration // max time to wait for rate limit

	// Parallel Tool Execution Configuration
	MaxParallelToolCalls int           // maximum concurrent tool calls
	ToolCallTimeout      time.Duration // timeout for individual tool calls

	// Logging Configuration
	LogLevel          string
	LogFormat         string
	LogToFile         bool
	LogFilePath       string
	EnableColorOutput bool
}

// DefaultConfig returns a configuration with default values
func DefaultConfig() *Config {
	return &Config{
		// API Configuration
		OpenAIAPIKey:         "",
		SemanticSearchAPIKey: "",
		VectorStoreID:        "vs_6803b810c2ec8191a0f2ae8d5477657f",

		// Model Configuration
		KnowledgeModel: "gpt-4.1-nano",
		PlannerModel:   "o4-mini",
		BaseModel:      "gpt-4o-mini",

		// Token Limits
		MaxOutputTokens:    50000,
		KnowledgeMaxTokens: 50000,
		PlannerMaxTokens:   50000,

		// Timeout Configuration
		DefaultTimeout:   30 * time.Second,
		KnowledgeTimeout: 15 * time.Minute,
		PlannerTimeout:   15 * time.Minute,

		// Server Configuration
		Production:        false,
		Port:              "8081",
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,

		// File Paths
		InstructionFilePath: "prompts/planner_instruction.txt",

		// Buffer Sizes
		StreamBufferSize: 100,
		DebugBufferSize:  100,

		// Agent Configuration
		MaxIterations:   100,
		ReasoningEffort: "medium",

		// Rate Limiting Configuration
		KnowledgeAgentMaxConcurrent: 3,                // Max 3 concurrent requests
		KnowledgeAgentRateLimit:     10,               // 10 requests per second
		KnowledgeAgentBurstLimit:    5,                // Allow bursts of 5
		KnowledgeAgentQueueTimeout:  30 * time.Second, // Wait up to 30s for rate limit

		// Parallel Tool Execution Configuration
		MaxParallelToolCalls: 5,               // Max 5 concurrent tool calls
		ToolCallTimeout:      2 * time.Minute, // 2 minute timeout per tool call

		// Logging Configuration
		LogLevel:          "info",
		LogFormat:         "terminal",
		LogToFile:         false,
		LogFilePath:       "tuvi.log",
		EnableColorOutput: true,
	}
}

// LoadYamlConfig loads configuration from a YAML file
func LoadYamlConfig(filename string) (*YamlConfig, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read YAML config file %s: %w", filename, err)
	}

	var yamlConfig YamlConfig
	if err := yaml.Unmarshal(data, &yamlConfig); err != nil {
		return nil, fmt.Errorf("failed to parse YAML config: %w", err)
	}

	return &yamlConfig, nil
}

// LoadConfig loads configuration from YAML file and environment variables
func LoadConfig() (*Config, error) {
	return LoadConfigWithPath("config.yaml")
}

// LoadConfigWithPath loads configuration from the specified YAML file and environment variables
func LoadConfigWithPath(yamlPath string) (*Config, error) {
	// Try to load .env file (ignore errors if file doesn't exist)
	_ = godotenv.Load()

	// Start with default configuration
	config := DefaultConfig()

	// Try to load YAML configuration
	yamlConfig, err := LoadYamlConfig(yamlPath)
	if err != nil {
		// If YAML file doesn't exist, log a warning but continue with defaults
		if os.IsNotExist(err) {
			log.Warn("YAML config file not found, using defaults", "file", yamlPath)
		} else {
			return nil, fmt.Errorf("failed to load YAML config: %w", err)
		}
	} else {
		// Apply YAML configuration
		if err := applyYamlConfig(config, yamlConfig); err != nil {
			return nil, fmt.Errorf("failed to apply YAML config: %w", err)
		}
	}

	// Override with environment variables (for sensitive data and overrides)
	applyEnvironmentOverrides(config)

	return config, nil
}

// applyYamlConfig applies YAML configuration to the config struct
func applyYamlConfig(config *Config, yamlConfig *YamlConfig) error {
	// API Configuration
	if yamlConfig.API.VectorStoreID != "" {
		config.VectorStoreID = yamlConfig.API.VectorStoreID
	}

	// Model Configuration
	if yamlConfig.Models.KnowledgeModel != "" {
		config.KnowledgeModel = yamlConfig.Models.KnowledgeModel
	}
	if yamlConfig.Models.PlannerModel != "" {
		config.PlannerModel = yamlConfig.Models.PlannerModel
	}
	if yamlConfig.Models.BaseModel != "" {
		config.BaseModel = yamlConfig.Models.BaseModel
	}

	// Token Limits
	if yamlConfig.Tokens.MaxOutputTokens > 0 {
		config.MaxOutputTokens = yamlConfig.Tokens.MaxOutputTokens
	}
	if yamlConfig.Tokens.KnowledgeMaxTokens > 0 {
		config.KnowledgeMaxTokens = yamlConfig.Tokens.KnowledgeMaxTokens
	}
	if yamlConfig.Tokens.PlannerMaxTokens > 0 {
		config.PlannerMaxTokens = yamlConfig.Tokens.PlannerMaxTokens
	}

	// Timeout Configuration
	if yamlConfig.Timeouts.DefaultTimeout != "" {
		if timeout, err := time.ParseDuration(yamlConfig.Timeouts.DefaultTimeout); err == nil {
			config.DefaultTimeout = timeout
		}
	}
	if yamlConfig.Timeouts.KnowledgeTimeout != "" {
		if timeout, err := time.ParseDuration(yamlConfig.Timeouts.KnowledgeTimeout); err == nil {
			config.KnowledgeTimeout = timeout
		}
	}
	if yamlConfig.Timeouts.PlannerTimeout != "" {
		if timeout, err := time.ParseDuration(yamlConfig.Timeouts.PlannerTimeout); err == nil {
			config.PlannerTimeout = timeout
		}
	}

	// Server Configuration
	config.Production = yamlConfig.Server.Production
	if yamlConfig.Server.Port != "" {
		config.Port = yamlConfig.Server.Port
	}
	if yamlConfig.Server.ReadTimeout != "" {
		if timeout, err := time.ParseDuration(yamlConfig.Server.ReadTimeout); err == nil {
			config.ReadTimeout = timeout
		}
	}
	if yamlConfig.Server.WriteTimeout != "" {
		if timeout, err := time.ParseDuration(yamlConfig.Server.WriteTimeout); err == nil {
			config.WriteTimeout = timeout
		}
	}
	if yamlConfig.Server.ReadHeaderTimeout != "" {
		if timeout, err := time.ParseDuration(yamlConfig.Server.ReadHeaderTimeout); err == nil {
			config.ReadHeaderTimeout = timeout
		}
	}
	if yamlConfig.Server.IdleTimeout != "" {
		if timeout, err := time.ParseDuration(yamlConfig.Server.IdleTimeout); err == nil {
			config.IdleTimeout = timeout
		}
	}

	// File Paths
	if yamlConfig.Files.InstructionFilePath != "" {
		config.InstructionFilePath = yamlConfig.Files.InstructionFilePath
	}

	// Buffer Sizes
	if yamlConfig.Buffers.StreamBufferSize > 0 {
		config.StreamBufferSize = yamlConfig.Buffers.StreamBufferSize
	}
	if yamlConfig.Buffers.DebugBufferSize > 0 {
		config.DebugBufferSize = yamlConfig.Buffers.DebugBufferSize
	}

	// Agent Configuration
	if yamlConfig.Agents.MaxIterations > 0 {
		config.MaxIterations = yamlConfig.Agents.MaxIterations
	}
	if yamlConfig.Agents.ReasoningEffort != "" {
		config.ReasoningEffort = yamlConfig.Agents.ReasoningEffort
	}

	// Rate Limiting Configuration
	if yamlConfig.RateLimiting.KnowledgeAgentMaxConcurrent > 0 {
		config.KnowledgeAgentMaxConcurrent = yamlConfig.RateLimiting.KnowledgeAgentMaxConcurrent
	}
	if yamlConfig.RateLimiting.KnowledgeAgentRateLimit > 0 {
		config.KnowledgeAgentRateLimit = yamlConfig.RateLimiting.KnowledgeAgentRateLimit
	}
	if yamlConfig.RateLimiting.KnowledgeAgentBurstLimit > 0 {
		config.KnowledgeAgentBurstLimit = yamlConfig.RateLimiting.KnowledgeAgentBurstLimit
	}
	if yamlConfig.RateLimiting.KnowledgeAgentQueueTimeout != "" {
		if timeout, err := time.ParseDuration(yamlConfig.RateLimiting.KnowledgeAgentQueueTimeout); err == nil {
			config.KnowledgeAgentQueueTimeout = timeout
		}
	}

	// Parallel Tool Execution Configuration
	if yamlConfig.ToolExecution.MaxParallelToolCalls > 0 {
		config.MaxParallelToolCalls = yamlConfig.ToolExecution.MaxParallelToolCalls
	}
	if yamlConfig.ToolExecution.ToolCallTimeout != "" {
		if timeout, err := time.ParseDuration(yamlConfig.ToolExecution.ToolCallTimeout); err == nil {
			config.ToolCallTimeout = timeout
		}
	}

	// Logging Configuration
	if yamlConfig.Logging.LogLevel != "" {
		config.LogLevel = strings.ToLower(yamlConfig.Logging.LogLevel)
	}
	if yamlConfig.Logging.LogFormat != "" {
		config.LogFormat = strings.ToLower(yamlConfig.Logging.LogFormat)
	}
	config.LogToFile = yamlConfig.Logging.LogToFile
	if yamlConfig.Logging.LogFilePath != "" {
		config.LogFilePath = yamlConfig.Logging.LogFilePath
	}
	config.EnableColorOutput = yamlConfig.Logging.EnableColorOutput

	return nil
}

// applyEnvironmentOverrides applies environment variable overrides to the config
// Only allows overrides for sensitive data (API keys) and critical deployment settings
func applyEnvironmentOverrides(config *Config) {
	// Sensitive API keys (always from environment - required)
	if val := os.Getenv("OPENAI_API_KEY"); val != "" {
		config.OpenAIAPIKey = val
	}
	if val := os.Getenv("SEMANTIC_SEARCH_API_KEY"); val != "" {
		config.SemanticSearchAPIKey = val
	}

	// Critical deployment overrides (for production/deployment flexibility)
	if val := os.Getenv("TUVI_PRODUCTION"); val != "" {
		config.Production = strings.ToLower(val) == "true"
	}
	if val := os.Getenv("PORT"); val != "" {
		config.Port = val
	}

	// Logging overrides (for debugging/production)
	if val := os.Getenv("TUVI_LOG_LEVEL"); val != "" {
		config.LogLevel = strings.ToLower(val)
	}
	if val := os.Getenv("TUVI_LOG_FORMAT"); val != "" {
		config.LogFormat = strings.ToLower(val)
	}

	// Vector store ID override (sensitive/deployment specific)
	if val := os.Getenv("TUVI_VECTOR_STORE_ID"); val != "" {
		config.VectorStoreID = val
	}

	// All other configuration should be managed via config.yaml
	// This ensures consistent, version-controlled configuration
}

// InitializeLogger sets up the global logger based on configuration
func (c *Config) InitializeLogger() error {
	// Parse log level
	level := log.LevelInfo // default
	switch strings.ToLower(c.LogLevel) {
	case "trace":
		level = log.LevelTrace
	case "debug":
		level = log.LevelDebug
	case "info":
		level = log.LevelInfo
	case "warn":
		level = log.LevelWarn
	case "error":
		level = log.LevelError
	case "crit":
		level = log.LevelCrit
	}

	if c.LogToFile {
		// File logging
		file, err := os.OpenFile(c.LogFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return fmt.Errorf("failed to open log file: %w", err)
		}

		if c.LogFormat == "json" {
			handler := log.JSONHandlerWithLevel(file, level)
			logger := log.NewLogger(handler)
			log.SetDefault(logger)
		} else {
			handler := log.NewTerminalHandlerWithLevel(file, level, false) // No color for file
			logger := log.NewLogger(handler)
			log.SetDefault(logger)
		}
	} else {
		// Console logging
		if c.LogFormat == "json" {
			handler := log.JSONHandlerWithLevel(os.Stdout, level)
			logger := log.NewLogger(handler)
			log.SetDefault(logger)
		} else {
			handler := log.NewTerminalHandlerWithLevel(os.Stdout, level, c.EnableColorOutput)
			logger := log.NewLogger(handler)
			log.SetDefault(logger)
		}
	}

	return nil
}

// GetLoggerForComponent creates a logger with component identification
func (c *Config) GetLoggerForComponent(component string) log.Logger {
	return log.New("component", component)
}

// IsLogLevelEnabled checks if a log level is enabled
func (c *Config) IsLogLevelEnabled(level string) bool {
	currentLevel := strings.ToLower(c.LogLevel)
	checkLevel := strings.ToLower(level)

	levels := map[string]int{
		"trace": 0,
		"debug": 1,
		"info":  2,
		"warn":  3,
		"error": 4,
		"crit":  5,
	}

	currentLevelNum, currentExists := levels[currentLevel]
	checkLevelNum, checkExists := levels[checkLevel]

	if !currentExists || !checkExists {
		return true // Default to enabled if unknown level
	}

	return checkLevelNum >= currentLevelNum
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.OpenAIAPIKey == "" {
		return fmt.Errorf("OPENAI_API_KEY is required")
	}

	if c.SemanticSearchAPIKey == "" {
		return fmt.Errorf("SEMANTIC_SEARCH_API_KEY is required")
	}

	if c.VectorStoreID == "" {
		return fmt.Errorf("TUVI_VECTOR_STORE_ID is required")
	}

	// Validate log level
	validLogLevels := []string{"trace", "debug", "info", "warn", "error", "crit"}
	levelValid := slices.Contains(validLogLevels, strings.ToLower(c.LogLevel))
	if !levelValid {
		return fmt.Errorf("invalid log level: %s, must be one of: %s", c.LogLevel, strings.Join(validLogLevels, ", "))
	}

	// Validate log format
	if c.LogFormat != "terminal" && c.LogFormat != "json" {
		return fmt.Errorf("invalid log format: %s, must be 'terminal' or 'json'", c.LogFormat)
	}

	return nil
}

// ValidateFilePaths checks if the configured file paths exist and are accessible
func (c *Config) ValidateFilePaths() error {
	// Check if instruction file exists
	if _, err := os.Stat(c.InstructionFilePath); os.IsNotExist(err) {
		return fmt.Errorf("instruction file not found: %s", c.InstructionFilePath)
	} else if err != nil {
		return fmt.Errorf("cannot access instruction file: %s, error: %w", c.InstructionFilePath, err)
	}

	// Check if instruction file is readable
	file, err := os.Open(c.InstructionFilePath)
	if err != nil {
		return fmt.Errorf("instruction file is not readable: %s, error: %w", c.InstructionFilePath, err)
	}
	file.Close()

	return nil
}
