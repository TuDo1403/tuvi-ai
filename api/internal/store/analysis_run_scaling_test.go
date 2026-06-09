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

func TestAnalysisRunStepsUpsertAndResumeIncompleteSections(t *testing.T) {
	repo := store.NewMemoryAnalysisRunRepository()
	ctx := context.Background()
	_, err := repo.CreateAnalysisRun(ctx, store.AnalysisRunInput{
		ID:         "run-a",
		ChartID:    "chart-a",
		EntityAddr: "chart",
		Scope:      "reading",
		RequestKey: "key-a",
		Status:     store.AnalysisRunQueued,
	})
	require.NoError(t, err)

	_, err = repo.UpsertAnalysisRunStep(ctx, store.AnalysisRunStepInput{
		RunID:    "run-a",
		StepKey:  "root_cycles",
		Status:   store.AnalysisRunStepDone,
		Scope:    "section_checkpoint.root_cycles",
		CacheKey: "chart:v1:root",
	})
	require.NoError(t, err)
	_, err = repo.UpsertAnalysisRunStep(ctx, store.AnalysisRunStepInput{
		RunID:    "run-a",
		StepKey:  "palaces",
		Status:   store.AnalysisRunStepQueued,
		Scope:    "section_checkpoint.palaces",
		CacheKey: "chart:v1:palaces",
	})
	require.NoError(t, err)

	steps, err := repo.ListAnalysisRunSteps(ctx, store.AnalysisRunStepsQuery{RunID: "run-a"})
	require.NoError(t, err)
	require.Len(t, steps, 2)
	require.Equal(t, store.AnalysisRunStepDone, steps[0].Status)
	require.Equal(t, store.AnalysisRunStepQueued, steps[1].Status)
}

func TestAnalysisUsageEventsPersistTokenAndRateLimitData(t *testing.T) {
	repo := store.NewMemoryAnalysisRunRepository()
	ctx := context.Background()
	_, err := repo.CreateAnalysisRun(ctx, store.AnalysisRunInput{
		ID:         "run-a",
		ChartID:    "chart-a",
		EntityAddr: "chart",
		Scope:      "reading",
		RequestKey: "key-a",
		Status:     store.AnalysisRunRunning,
	})
	require.NoError(t, err)

	_, err = repo.AppendLLMUsageEvent(ctx, store.LLMUsageEventInput{
		RunID:                 "run-a",
		ProviderID:            "openai",
		ModelID:               "gpt-5.5",
		Status:                "ok",
		PromptTokens:          100,
		CompletionTokens:      40,
		ReasoningTokens:       10,
		TotalTokens:           150,
		Estimated:             false,
		RateLimitRemaining:    900,
		RateLimitResetSeconds: 60,
	})
	require.NoError(t, err)

	events, err := repo.ListLLMUsageEvents(ctx, store.LLMUsageEventsQuery{RunID: "run-a"})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, 150, events[0].TotalTokens)
	require.Equal(t, 900, events[0].RateLimitRemaining)
}
