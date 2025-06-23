package chart_test

import (
	"tuvi/internal/config"
)

// getTestConfig creates a test configuration for chart tests
func getTestConfig() *config.Config {
	return &config.Config{
		LogLevel:          "trace",
		LogFormat:         "terminal",
		EnableColorOutput: true,
	}
}
