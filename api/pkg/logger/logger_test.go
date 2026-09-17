package logger

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	"tuvi/pkg/config"
)

func TestNewHonorsLevelAndFormat(t *testing.T) {
	log, err := New(config.Logger{Level: "debug", Format: "json"})
	require.NoError(t, err)
	defer func() { _ = log.Sync() }()

	require.True(t, log.Core().Enabled(zapcore.DebugLevel))
}

func TestNewRejectsInvalidFormat(t *testing.T) {
	log, err := New(config.Logger{Level: "info", Format: "xml"})

	require.Nil(t, log)
	require.Error(t, err)
}
