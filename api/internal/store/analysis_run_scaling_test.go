package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"tuvi/internal/store"
)

func TestMemoryAnalysisRunRepositoryClaimsOldestQueuedRunWithLease(t *testing.T) {
	repo := store.NewMemoryAnalysisRunRepository()
	ctx := context.Background()
	first, err := repo.CreateAnalysisRun(ctx, store.AnalysisRunInput{
		ID:         "run-a",
		ChartID:    "chart-a",
		EntityAddr: "chart",
		Scope:      "reading",
		RequestKey: "key-a",
		Status:     store.AnalysisRunQueued,
	})
	require.NoError(t, err)
	_, err = repo.CreateAnalysisRun(ctx, store.AnalysisRunInput{
		ID:         "run-b",
		ChartID:    "chart-b",
		EntityAddr: "chart",
		Scope:      "reading",
		RequestKey: "key-b",
		Status:     store.AnalysisRunQueued,
	})
	require.NoError(t, err)

	claimed, ok, err := repo.ClaimQueuedAnalysisRun(ctx, store.AnalysisRunClaimInput{
		WorkerID: "worker-1",
		LeaseFor: time.Minute,
	})
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, first.ID, claimed.ID)
	require.Equal(t, store.AnalysisRunRunning, claimed.Status)
	require.Equal(t, "worker-1", claimed.WorkerID)
	require.NotNil(t, claimed.LeaseUntil)

	again, ok, err := repo.ClaimQueuedAnalysisRun(ctx, store.AnalysisRunClaimInput{
		WorkerID: "worker-2",
		LeaseFor: time.Minute,
	})
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "run-b", again.ID)

	depth, err := repo.AnalysisRunQueueDepth(ctx)
	require.NoError(t, err)
	require.Equal(t, 0, depth.Queued)
	require.Equal(t, 2, depth.Running)
}
