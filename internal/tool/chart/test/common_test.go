package chart_test

import (
	"log/slog"
	"os"
	"tuvi/internal/config"

	"github.com/ethereum/go-ethereum/log"
)

// getTestConfig creates a test configuration for chart tests
func getTestConfig(logLevel slog.Level) *config.Config {
	handler := log.NewTerminalHandlerWithLevel(os.Stdout, logLevel, true)
	logger := log.NewLogger(handler)
	log.SetDefault(logger)

	return &config.Config{
		LogLevel:          "trace",
		LogFormat:         "terminal",
		EnableColorOutput: true,
	}
}
