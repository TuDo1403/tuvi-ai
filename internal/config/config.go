package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/log"
	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	// API Configuration
	OpenAIAPIKey         string
	SemanticSearchAPIKey string
	VectorStoreID        string

	// Model Configuration
	KnowledgeModel string
	MasterModel    string
	BaseModel      string

	// Token Limits
	MaxOutputTokens    int
	KnowledgeMaxTokens int
	MasterMaxTokens    int

	// Timeout Configuration
	DefaultTimeout   time.Duration
	KnowledgeTimeout time.Duration
	MasterTimeout    time.Duration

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
		MasterModel:    "o4-mini",
		BaseModel:      "gpt-4o-mini",

		// Token Limits
		MaxOutputTokens:    50000,
		KnowledgeMaxTokens: 50000,
		MasterMaxTokens:    50000,

		// Timeout Configuration
		DefaultTimeout:   30 * time.Second,
		KnowledgeTimeout: 15 * time.Minute,
		MasterTimeout:    15 * time.Minute,

		// Server Configuration
		Production:        false,
		Port:              "8081",
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,

		// File Paths
		InstructionFilePath: "prompts/tuvi_master_instruction.txt",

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

// LoadConfig loads configuration from environment variables and .env file
func LoadConfig() (*Config, error) {
	// Try to load .env file (ignore errors if file doesn't exist)
	_ = godotenv.Load()

	config := DefaultConfig()

	// Load from environment variables
	if val := os.Getenv("OPENAI_API_KEY"); val != "" {
		config.OpenAIAPIKey = val
	}
	if val := os.Getenv("SEMANTIC_SEARCH_API_KEY"); val != "" {
		config.SemanticSearchAPIKey = val
	}
	if val := os.Getenv("TUVI_VECTOR_STORE_ID"); val != "" {
		config.VectorStoreID = val
	}

	// Model Configuration
	if val := os.Getenv("TUVI_KNOWLEDGE_MODEL"); val != "" {
		config.KnowledgeModel = val
	}
	if val := os.Getenv("TUVI_MASTER_MODEL"); val != "" {
		config.MasterModel = val
	}
	if val := os.Getenv("TUVI_BASE_MODEL"); val != "" {
		config.BaseModel = val
	}

	// Token Limits
	if val := os.Getenv("TUVI_MAX_OUTPUT_TOKENS"); val != "" {
		if tokens, err := strconv.Atoi(val); err == nil {
			config.MaxOutputTokens = tokens
		}
	}
	if val := os.Getenv("TUVI_KNOWLEDGE_MAX_TOKENS"); val != "" {
		if tokens, err := strconv.Atoi(val); err == nil {
			config.KnowledgeMaxTokens = tokens
		}
	}
	if val := os.Getenv("TUVI_MASTER_MAX_TOKENS"); val != "" {
		if tokens, err := strconv.Atoi(val); err == nil {
			config.MasterMaxTokens = tokens
		}
	}

	// Timeout Configuration
	if val := os.Getenv("TUVI_DEFAULT_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.DefaultTimeout = timeout
		}
	}
	if val := os.Getenv("TUVI_KNOWLEDGE_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.KnowledgeTimeout = timeout
		}
	}
	if val := os.Getenv("TUVI_MASTER_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.MasterTimeout = timeout
		}
	}

	// Server Configuration
	if val := os.Getenv("TUVI_PRODUCTION"); val != "" {
		config.Production = strings.ToLower(val) == "true"
	}
	if val := os.Getenv("PORT"); val != "" {
		config.Port = val
	}
	if val := os.Getenv("TUVI_READ_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.ReadTimeout = timeout
		}
	}
	if val := os.Getenv("TUVI_WRITE_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.WriteTimeout = timeout
		}
	}
	if val := os.Getenv("TUVI_READ_HEADER_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.ReadHeaderTimeout = timeout
		}
	}
	if val := os.Getenv("TUVI_IDLE_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.IdleTimeout = timeout
		}
	}

	// File Paths
	if val := os.Getenv("TUVI_INSTRUCTION_FILE_PATH"); val != "" {
		config.InstructionFilePath = val
	}

	// Buffer Sizes
	if val := os.Getenv("TUVI_STREAM_BUFFER_SIZE"); val != "" {
		if size, err := strconv.Atoi(val); err == nil {
			config.StreamBufferSize = size
		}
	}
	if val := os.Getenv("TUVI_DEBUG_BUFFER_SIZE"); val != "" {
		if size, err := strconv.Atoi(val); err == nil {
			config.DebugBufferSize = size
		}
	}

	// Agent Configuration
	if val := os.Getenv("TUVI_MAX_ITERATIONS"); val != "" {
		if iterations, err := strconv.Atoi(val); err == nil {
			config.MaxIterations = iterations
		}
	}
	if val := os.Getenv("TUVI_REASONING_EFFORT"); val != "" {
		config.ReasoningEffort = val
	}

	// Rate Limiting Configuration
	if val := os.Getenv("TUVI_KNOWLEDGE_AGENT_MAX_CONCURRENT"); val != "" {
		if maxConcurrent, err := strconv.Atoi(val); err == nil {
			config.KnowledgeAgentMaxConcurrent = maxConcurrent
		}
	}
	if val := os.Getenv("TUVI_KNOWLEDGE_AGENT_RATE_LIMIT"); val != "" {
		if rateLimit, err := strconv.Atoi(val); err == nil {
			config.KnowledgeAgentRateLimit = rateLimit
		}
	}
	if val := os.Getenv("TUVI_KNOWLEDGE_AGENT_BURST_LIMIT"); val != "" {
		if burstLimit, err := strconv.Atoi(val); err == nil {
			config.KnowledgeAgentBurstLimit = burstLimit
		}
	}
	if val := os.Getenv("TUVI_KNOWLEDGE_AGENT_QUEUE_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.KnowledgeAgentQueueTimeout = timeout
		}
	}

	// Parallel Tool Execution Configuration
	if val := os.Getenv("TUVI_MAX_PARALLEL_TOOL_CALLS"); val != "" {
		if maxParallel, err := strconv.Atoi(val); err == nil {
			config.MaxParallelToolCalls = maxParallel
		}
	}
	if val := os.Getenv("TUVI_TOOL_CALL_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.ToolCallTimeout = timeout
		}
	}

	// Logging Configuration
	if val := os.Getenv("TUVI_LOG_LEVEL"); val != "" {
		config.LogLevel = strings.ToLower(val)
	}
	if val := os.Getenv("TUVI_LOG_FORMAT"); val != "" {
		config.LogFormat = strings.ToLower(val)
	}
	if val := os.Getenv("TUVI_LOG_TO_FILE"); val != "" {
		config.LogToFile = strings.ToLower(val) == "true"
	}
	if val := os.Getenv("TUVI_LOG_FILE_PATH"); val != "" {
		config.LogFilePath = val
	}
	if val := os.Getenv("TUVI_ENABLE_COLOR_OUTPUT"); val != "" {
		config.EnableColorOutput = strings.ToLower(val) == "true"
	}

	return config, nil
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
	levelValid := false
	for _, validLevel := range validLogLevels {
		if strings.ToLower(c.LogLevel) == validLevel {
			levelValid = true
			break
		}
	}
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
