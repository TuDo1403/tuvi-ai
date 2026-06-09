package retry

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDoRetriesUntilSuccess(t *testing.T) {
	attempts := 0
	err := Do(context.Background(), Config{
		InitialInterval: time.Nanosecond,
		MaxInterval:     time.Nanosecond,
		MaxElapsedTime:  time.Second,
		MaxTries:        3,
	}, func() error {
		attempts++
		if attempts < 2 {
			return errors.New("not ready")
		}
		return nil
	}, nil)

	require.NoError(t, err)
	require.Equal(t, 2, attempts)
}

func TestDoReturnsLastError(t *testing.T) {
	attempts := 0
	err := Do(context.Background(), Config{
		InitialInterval: time.Nanosecond,
		MaxInterval:     time.Nanosecond,
		MaxElapsedTime:  time.Second,
		MaxTries:        2,
	}, func() error {
		attempts++
		return errors.New("still failing")
	}, nil)

	require.Error(t, err)
	require.Equal(t, 2, attempts)
}
