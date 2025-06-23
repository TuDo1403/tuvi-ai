package agent

import (
	"fmt"
)

// AgentError represents errors specific to agent operations
type AgentError struct {
	AgentName string
	AgentType AgentType
	Operation string
	Err       error
}

func (ae *AgentError) Error() string {
	return fmt.Sprintf("agent error [%s:%s] during %s: %v", ae.AgentName, ae.AgentType, ae.Operation, ae.Err)
}

func (ae *AgentError) Unwrap() error {
	return ae.Err
}

// NewAgentError creates a new agent error
func NewAgentError(agentName string, agentType AgentType, operation string, err error) *AgentError {
	return &AgentError{
		AgentName: agentName,
		AgentType: agentType,
		Operation: operation,
		Err:       err,
	}
}

// ConfigurationError represents configuration-related errors
type ConfigurationError struct {
	Field string
	Value interface{}
	Err   error
}

func (ce *ConfigurationError) Error() string {
	return fmt.Sprintf("configuration error for field '%s' with value '%v': %v", ce.Field, ce.Value, ce.Err)
}

func (ce *ConfigurationError) Unwrap() error {
	return ce.Err
}

// NewConfigurationError creates a new configuration error
func NewConfigurationError(field string, value interface{}, err error) *ConfigurationError {
	return &ConfigurationError{
		Field: field,
		Value: value,
		Err:   err,
	}
}

// ValidationError represents validation errors
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

func (ve *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s' with value '%v': %s", ve.Field, ve.Value, ve.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(field string, value interface{}, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Value:   value,
		Message: message,
	}
}

// TimeoutError represents timeout errors
type TimeoutError struct {
	Operation string
	Duration  string
}

func (te *TimeoutError) Error() string {
	return fmt.Sprintf("timeout error: operation '%s' exceeded duration '%s'", te.Operation, te.Duration)
}

// NewTimeoutError creates a new timeout error
func NewTimeoutError(operation, duration string) *TimeoutError {
	return &TimeoutError{
		Operation: operation,
		Duration:  duration,
	}
}

// APIError represents API-related errors
type APIError struct {
	Provider  string
	Operation string
	Code      string
	Message   string
	Err       error
}

func (ae *APIError) Error() string {
	if ae.Code != "" {
		return fmt.Sprintf("API error [%s] %s during %s: %s (%v)", ae.Provider, ae.Code, ae.Operation, ae.Message, ae.Err)
	}
	return fmt.Sprintf("API error [%s] during %s: %s (%v)", ae.Provider, ae.Operation, ae.Message, ae.Err)
}

func (ae *APIError) Unwrap() error {
	return ae.Err
}

// NewAPIError creates a new API error
func NewAPIError(provider, operation, code, message string, err error) *APIError {
	return &APIError{
		Provider:  provider,
		Operation: operation,
		Code:      code,
		Message:   message,
		Err:       err,
	}
}

// ToolError represents tool-related errors
type ToolError struct {
	ToolName  string
	Operation string
	Err       error
}

func (te *ToolError) Error() string {
	return fmt.Sprintf("tool error [%s] during %s: %v", te.ToolName, te.Operation, te.Err)
}

func (te *ToolError) Unwrap() error {
	return te.Err
}

// NewToolError creates a new tool error
func NewToolError(toolName, operation string, err error) *ToolError {
	return &ToolError{
		ToolName:  toolName,
		Operation: operation,
		Err:       err,
	}
}
