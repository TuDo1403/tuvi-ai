package analysisworker_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"tuvi/internal/analysisworker"
)

func TestLeaderDoesNotClaimWhenNoWorkersCanReceive(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var fetches atomic.Int64
	pool := analysisworker.NewPool[int](analysisworker.PoolConfig{
		Name:          "test-pool",
		ChannelBuffer: 1,
		CanReceive: func(ctx context.Context, workerID int) bool {
			return false
		},
	}, []analysisworker.ProcessFunc[int]{
		func(ctx context.Context, job int) {},
	})
	leader := analysisworker.NewLeader[int](analysisworker.LeaderConfig{
		Name:     "test-leader",
		Interval: 5 * time.Millisecond,
	}, func(ctx context.Context) ([]int, error) {
		fetches.Add(1)
		return []int{1}, nil
	}, pool)

	go leader.Run(ctx)
	time.Sleep(25 * time.Millisecond)
	require.Equal(t, int64(0), fetches.Load())
}
