package analysisworker_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"tuvi/internal/analysisworker"
)

func TestHeartbeatExclusiveSkipsOverlappingTicks(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	var calls atomic.Int64

	go analysisworker.RunHeartbeat(ctx, analysisworker.HeartbeatOptions{
		Name:      "test-heartbeat",
		Interval:  5 * time.Millisecond,
		Jitter:    0,
		Exclusive: true,
	}, func(ctx context.Context) error {
		calls.Add(1)
		started <- struct{}{}
		<-release
		return nil
	})

	<-started
	time.Sleep(25 * time.Millisecond)
	require.Equal(t, int64(1), calls.Load())
	close(release)
	require.Eventually(t, func() bool { return calls.Load() >= 2 }, time.Second, 5*time.Millisecond)
}
