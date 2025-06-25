package config

import (
	"runtime"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/log"
)

// ContextualLogger wraps the standard logger to add function context automatically
// Optimized version with function caching, memory pooling, and conditional context
type ContextualLogger struct {
	baseLogger log.Logger
	component  string
	config     *Config

	// Optimization: Function name cache
	funcCache sync.Map // map[uintptr]string

	// Optimization: Pre-allocated slice pool
	contextPool sync.Pool
}

// NewContextualLogger creates a new optimized contextual logger
func NewContextualLogger(component string, config *Config) *ContextualLogger {
	baseLogger := log.New("component", component)
	return &ContextualLogger{
		baseLogger: baseLogger,
		component:  component,
		config:     config,
		contextPool: sync.Pool{
			New: func() any {
				// Pre-allocate slice with capacity for context items + user args
				return make([]any, 0, 16)
			},
		},
	}
}

// getCachedFunctionName extracts and caches function name by program counter
func (cl *ContextualLogger) getCachedFunctionName(pc uintptr) string {
	if cached, ok := cl.funcCache.Load(pc); ok {
		return cached.(string)
	}

	// Extract and cache function name
	funcName := runtime.FuncForPC(pc).Name()

	// Extract just the function name without package path
	if lastSlash := strings.LastIndex(funcName, "/"); lastSlash >= 0 {
		funcName = funcName[lastSlash+1:]
	}
	if lastDot := strings.LastIndex(funcName, "."); lastDot >= 0 {
		funcName = funcName[lastDot+1:]
	}

	cl.funcCache.Store(pc, funcName)
	return funcName
}

// getFunctionContext extracts function name and file information from runtime with caching
func (cl *ContextualLogger) getFunctionContext(skip int) (string, string, int) {
	pc, file, line, ok := runtime.Caller(skip + 1) // +1 to skip this function itself
	if !ok {
		return "unknown", "unknown", 0
	}

	// Use cached function name
	funcName := cl.getCachedFunctionName(pc)

	// Extract just the filename without full path
	if lastSlash := strings.LastIndex(file, "/"); lastSlash >= 0 {
		file = file[lastSlash+1:]
	}

	return funcName, file, line
}

// getContextSlice gets a slice from the pool
func (cl *ContextualLogger) getContextSlice() []any {
	return cl.contextPool.Get().([]any)
}

// putContextSlice returns a slice to the pool
func (cl *ContextualLogger) putContextSlice(slice []any) {
	// Reset slice but keep capacity
	slice = slice[:0]
	cl.contextPool.Put(slice)
}

// addContext adds function context to the provided arguments with optimizations
func (cl *ContextualLogger) addContext(args []any) []any {
	funcName, fileName, lineNum := cl.getFunctionContext(2) // Skip addContext and the calling log method

	// Use pooled slice
	contextArgs := cl.getContextSlice()

	// Build context efficiently
	contextArgs = append(contextArgs,
		"func", funcName,
		"file", fileName,
		"line", lineNum,
	)
	contextArgs = append(contextArgs, args...)

	return contextArgs
}

// shouldAddContext determines if context should be added based on log level
func (cl *ContextualLogger) shouldAddContext(level string) bool {
	// Always add context for errors and critical logs
	if level == "error" || level == "crit" {
		return true
	}

	// For other levels, check if they're enabled
	return cl.config.IsLogLevelEnabled(level)
}

// Trace logs at trace level with conditional function context
func (cl *ContextualLogger) Trace(msg string, args ...any) {
	if cl.baseLogger != nil {
		if cl.shouldAddContext("trace") {
			contextArgs := cl.addContext(args)
			cl.baseLogger.Trace(msg, contextArgs...)
			cl.putContextSlice(contextArgs)
		} else {
			cl.baseLogger.Trace(msg, args...)
		}
	}
}

// Debug logs at debug level with conditional function context
func (cl *ContextualLogger) Debug(msg string, args ...any) {
	if cl.baseLogger != nil {
		if cl.shouldAddContext("debug") {
			contextArgs := cl.addContext(args)
			cl.baseLogger.Debug(msg, contextArgs...)
			cl.putContextSlice(contextArgs)
		} else {
			cl.baseLogger.Debug(msg, args...)
		}
	}
}

// Info logs at info level with conditional function context
func (cl *ContextualLogger) Info(msg string, args ...any) {
	if cl.baseLogger != nil {
		if cl.shouldAddContext("info") {
			contextArgs := cl.addContext(args)
			cl.baseLogger.Info(msg, contextArgs...)
			cl.putContextSlice(contextArgs)
		} else {
			cl.baseLogger.Info(msg, args...)
		}
	}
}

// Warn logs at warn level with conditional function context
func (cl *ContextualLogger) Warn(msg string, args ...any) {
	if cl.baseLogger != nil {
		if cl.shouldAddContext("warn") {
			contextArgs := cl.addContext(args)
			cl.baseLogger.Warn(msg, contextArgs...)
			cl.putContextSlice(contextArgs)
		} else {
			cl.baseLogger.Warn(msg, args...)
		}
	}
}

// Error logs at error level with function context (always enabled)
func (cl *ContextualLogger) Error(msg string, args ...any) {
	if cl.baseLogger != nil {
		contextArgs := cl.addContext(args)
		cl.baseLogger.Error(msg, contextArgs...)
		cl.putContextSlice(contextArgs)
	}
}

// Crit logs at critical level with function context (always enabled)
func (cl *ContextualLogger) Crit(msg string, args ...any) {
	if cl.baseLogger != nil {
		contextArgs := cl.addContext(args)
		cl.baseLogger.Crit(msg, contextArgs...)
		cl.putContextSlice(contextArgs)
	}
}

// With creates a new logger with additional context
func (cl *ContextualLogger) With(args ...any) *ContextualLogger {
	newLogger := cl.baseLogger.New(args...)
	return &ContextualLogger{
		baseLogger: newLogger,
		component:  cl.component,
		config:     cl.config,
		contextPool: sync.Pool{
			New: func() any {
				return make([]any, 0, 16)
			},
		},
	}
}

// GetBaseLogger returns the underlying base logger for compatibility
func (cl *ContextualLogger) GetBaseLogger() log.Logger {
	return cl.baseLogger
}

// LoggerInterface defines the interface for both contextual and standard loggers
type LoggerInterface interface {
	Trace(msg string, args ...any)
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	Crit(msg string, args ...any)
}

// Ensure ContextualLogger implements LoggerInterface
var _ LoggerInterface = (*ContextualLogger)(nil)

// GetContextualLoggerForComponent creates a contextual logger with component identification
func (c *Config) GetContextualLoggerForComponent(component string) *ContextualLogger {
	return NewContextualLogger(component, c)
}

// Alternative method that returns LoggerInterface for easier migration
func (c *Config) GetEnhancedLoggerForComponent(component string) LoggerInterface {
	return NewContextualLogger(component, c)
}
