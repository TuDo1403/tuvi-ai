# Analysis Scalability Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make heavy full-chart analysis scalable by adding durable section jobs, queue leasing/backpressure, and provider usage accounting foundations.

**Architecture:** Keep chart calculation synchronous and deterministic, but move heavy agent work into durable, resumable run steps. Reuse the proven `rise-bridge` pattern conceptually: a jittered exclusive heartbeat drives a leader, the leader claims queued work only when a worker pool has capacity, and workers process claimed jobs while refreshing leases. The API keeps `analysis_runs` as the parent job, adds `analysis_run_steps` for section checkpoints, and records provider usage in `llm_usage_events` so a future load rebalancer can make routing decisions from real capacity data.

**Tech Stack:** Go, Postgres migrations, existing `store` repositories, existing `analysis` OpenCode client, existing Prometheus telemetry.

---

## File Structure

- Modify `api/internal/store/analysis_runs.go`: add run-step and usage-ledger types plus repository interface methods.
- Modify `api/internal/store/analysis_run_memory.go`: in-memory implementations for tests and local mode.
- Modify `api/internal/store/analysis_run_postgres.go`: Postgres queries for queued run leasing, run-step upsert/list, and usage-event insert/list.
- Modify `api/internal/store/analysis_normalize.go`: input validation for run steps and usage events.
- Create `api/internal/analysisworker/heartbeat.go`: local port of the `rise-bridge` heartbeat pattern with jitter, exclusive ticks, panic recovery, and error backoff.
- Create `api/internal/analysisworker/pool.go`: local generic worker pool pattern with `CanReceive` gating for model/provider health.
- Create `api/internal/analysisworker/leader.go`: local leader pattern that checks active worker capacity before claiming durable analysis runs.
- Add `api/db/migrations/0009_analysis_scalability.up.sql`: columns/indexes for leasing plus new step/usage tables.
- Add `api/db/migrations/0009_analysis_scalability.down.sql`: rollback.
- Modify `api/internal/analysis/types.go`: add `UsageEvent` normalized stream event shape.
- Modify `api/internal/analysis/opencode_events.go`: parse usage/rate-limit payloads when OpenCode emits them.
- Modify `api/internal/analysis/opencode.go`: emit usage event at terminal status with request/latency/error classification.
- Modify `api/internal/telemetry/metrics.go`: low-cardinality LLM request/token/rate-limit metrics.
- Modify `api/internal/apihttp/routes/analysis_runs.go`: append usage events to DB and emit queue-depth/backpressure metadata.
- Tests:
  - `api/internal/store/analysis_run_scaling_test.go`
  - `api/internal/analysisworker/heartbeat_test.go`
  - `api/internal/analysisworker/leader_test.go`
  - `api/internal/analysis/opencode_usage_test.go`
  - `api/internal/apihttp/analysis_runs_test.go`
  - `api/internal/telemetry/metrics_test.go`

---

### Task 1: Queue Lease, Heartbeat Leader, and Backpressure Metadata

**Files:**
- Modify: `api/internal/store/analysis_runs.go`
- Modify: `api/internal/store/analysis_run_memory.go`
- Modify: `api/internal/store/analysis_run_postgres.go`
- Modify: `api/internal/store/analysis_normalize.go`
- Create: `api/internal/analysisworker/heartbeat.go`
- Create: `api/internal/analysisworker/pool.go`
- Create: `api/internal/analysisworker/leader.go`
- Add: `api/db/migrations/0009_analysis_scalability.up.sql`
- Add: `api/db/migrations/0009_analysis_scalability.down.sql`
- Test: `api/internal/store/analysis_run_scaling_test.go`
- Test: `api/internal/analysisworker/heartbeat_test.go`
- Test: `api/internal/analysisworker/leader_test.go`

- [ ] **Step 1: Write the failing memory repository test**

```go
func TestMemoryAnalysisRunRepositoryClaimsOldestQueuedRunWithLease(t *testing.T) {
	repo := store.NewMemoryAnalysisRunRepository()
	ctx := context.Background()
	first, err := repo.CreateAnalysisRun(ctx, store.AnalysisRunInput{
		ID: "run-a", ChartID: "chart-a", EntityAddr: "chart", Scope: "reading",
		RequestKey: "key-a", Status: store.AnalysisRunQueued,
	})
	require.NoError(t, err)
	_, err = repo.CreateAnalysisRun(ctx, store.AnalysisRunInput{
		ID: "run-b", ChartID: "chart-b", EntityAddr: "chart", Scope: "reading",
		RequestKey: "key-b", Status: store.AnalysisRunQueued,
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
```

- [ ] **Step 2: Run test to verify RED**

Run: `rtk go test ./internal/store -run TestMemoryAnalysisRunRepositoryClaimsOldestQueuedRunWithLease -count=1`

Expected: compile failure because `ClaimQueuedAnalysisRun`, `AnalysisRunClaimInput`, and `AnalysisRunQueueDepth` do not exist.

- [ ] **Step 3: Add store types and interface methods**

Add to `api/internal/store/analysis_runs.go`:

```go
type AnalysisRunClaimInput struct {
	WorkerID string
	LeaseFor time.Duration
	Now      time.Time
}

type AnalysisRunQueueDepth struct {
	Queued  int `json:"queued"`
	Running int `json:"running"`
}

type AnalysisRunRepository interface {
	CreateAnalysisRun(context.Context, AnalysisRunInput) (AnalysisRun, error)
	GetAnalysisRun(context.Context, string) (AnalysisRun, bool, error)
	GetActiveAnalysisRun(context.Context, string, string) (AnalysisRun, bool, error)
	UpdateAnalysisRunStatus(context.Context, AnalysisRunStatusInput) (AnalysisRun, error)
	AppendAnalysisRunEvent(context.Context, AnalysisRunEventInput) (AnalysisRunEvent, error)
	ListAnalysisRunEvents(context.Context, AnalysisRunEventsQuery) ([]AnalysisRunEvent, error)
	ListAnalysisRuns(context.Context, AnalysisRunsQuery) ([]AnalysisRun, error)
	ClaimQueuedAnalysisRun(context.Context, AnalysisRunClaimInput) (AnalysisRun, bool, error)
	AnalysisRunQueueDepth(context.Context) (AnalysisRunQueueDepth, error)
}
```

Extend `AnalysisRun` with:

```go
WorkerID   string     `json:"worker_id"`
LeaseUntil *time.Time `json:"lease_until,omitempty"`
StartedAt  *time.Time `json:"started_at,omitempty"`
Attempts   int        `json:"attempts"`
```

- [ ] **Step 4: Implement memory repository lease logic**

In `api/internal/store/analysis_run_memory.go`, implement oldest queued claim and queue-depth counting. Use `input.Now` when set; otherwise `time.Now().UTC()`. Set `Status=running`, `WorkerID`, `StartedAt`, `LeaseUntil`, increment `Attempts`.

- [ ] **Step 5: Verify GREEN for memory test**

Run: `rtk go test ./internal/store -run TestMemoryAnalysisRunRepositoryClaimsOldestQueuedRunWithLease -count=1`

Expected: PASS.

- [ ] **Step 6: Add migration and Postgres tests**

Migration `0009_analysis_scalability.up.sql`:

```sql
ALTER TABLE analysis_runs
    ADD COLUMN IF NOT EXISTS worker_id TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS lease_until TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS attempts INT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS analysis_runs_queue_claim_idx
ON analysis_runs (status, created_at)
WHERE status = 'queued';

CREATE INDEX IF NOT EXISTS analysis_runs_running_lease_idx
ON analysis_runs (status, lease_until)
WHERE status = 'running';
```

Rollback drops those indexes and columns.

Add a migration test asserting those strings exist in `api/internal/store/postgres_test.go`.

- [ ] **Step 7: Implement Postgres claim/query methods**

Use `FOR UPDATE SKIP LOCKED`:

```sql
WITH picked AS (
    SELECT id
    FROM analysis_runs
    WHERE status = 'queued'
    ORDER BY created_at ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE analysis_runs
SET status = 'running',
    worker_id = $1,
    started_at = COALESCE(started_at, now()),
    lease_until = now() + $2::interval,
    attempts = attempts + 1,
    updated_at = now()
FROM picked
WHERE analysis_runs.id = picked.id
RETURNING ...
```

- [ ] **Step 8: Run store tests and commit**

Run: `rtk go test ./internal/store -count=1`

Commit:

```bash
git add api/internal/store api/db/migrations
git commit -m "feat(api): add analysis run queue leasing"
```

---

### Task 1b: Port the Rise Bridge Heartbeat Leader Pattern

**Files:**
- Create: `api/internal/analysisworker/heartbeat.go`
- Create: `api/internal/analysisworker/pool.go`
- Create: `api/internal/analysisworker/leader.go`
- Test: `api/internal/analysisworker/heartbeat_test.go`
- Test: `api/internal/analysisworker/leader_test.go`

- [ ] **Step 1: Write the failing heartbeat exclusive tick test**

```go
func TestHeartbeatExclusiveSkipsOverlappingTicks(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	var calls atomic.Int64

	go analysisworker.RunHeartbeat(ctx, analysisworker.HeartbeatOptions{
		Name:      "test-heartbeat",
		Interval: 5 * time.Millisecond,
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
```

- [ ] **Step 2: Run test to verify RED**

Run: `rtk go test ./internal/analysisworker -run TestHeartbeatExclusiveSkipsOverlappingTicks -count=1`

Expected: compile failure because `analysisworker` does not exist.

- [ ] **Step 3: Implement local heartbeat**

Create `api/internal/analysisworker/heartbeat.go` by porting the `rise-bridge/pkg/heartbeat` behavior locally. Keep package name `analysisworker`, function name `RunHeartbeat`, and options `HeartbeatOptions`. Use standard library logging or no-op logging; do not import `rise-bridge`.

- [ ] **Step 4: Verify heartbeat test passes**

Run: `rtk go test ./internal/analysisworker -run TestHeartbeatExclusiveSkipsOverlappingTicks -count=1`

Expected: PASS.

- [ ] **Step 5: Write failing leader capacity test**

```go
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
```

- [ ] **Step 6: Implement local pool and leader**

Port the `rise-bridge/pkg/worker` shape locally:

```go
type ProcessFunc[T any] func(ctx context.Context, job T)
type FetchFunc[T any] func(ctx context.Context) ([]T, error)
type PoolConfig struct { Name string; ChannelBuffer int; ShutdownTimeout time.Duration; CanReceive func(context.Context, int) bool }
type LeaderConfig struct { Name string; Interval time.Duration }
```

Keep `Leader.tick` behavior: if `pool.ActiveWorkerCount(ctx) == 0`, do not fetch/claim durable work.

- [ ] **Step 7: Verify analysisworker tests and commit**

Run: `rtk go test ./internal/analysisworker -count=1`

Commit:

```bash
git add api/internal/analysisworker
git commit -m "feat(api): add analysis worker heartbeat leader"
```

---

### Task 2: Sectioned Full-Chart Run Steps

**Files:**
- Modify: `api/internal/store/analysis_runs.go`
- Modify: `api/internal/store/analysis_run_memory.go`
- Modify: `api/internal/store/analysis_run_postgres.go`
- Modify: `api/db/migrations/0009_analysis_scalability.up.sql`
- Modify: `api/db/migrations/0009_analysis_scalability.down.sql`
- Test: `api/internal/store/analysis_run_scaling_test.go`

- [ ] **Step 1: Write the failing run-step test**

```go
func TestAnalysisRunStepsUpsertAndResumeIncompleteSections(t *testing.T) {
	repo := store.NewMemoryAnalysisRunRepository()
	ctx := context.Background()
	_, err := repo.CreateAnalysisRun(ctx, store.AnalysisRunInput{
		ID: "run-a", ChartID: "chart-a", EntityAddr: "chart", Scope: "reading",
		RequestKey: "key-a", Status: store.AnalysisRunQueued,
	})
	require.NoError(t, err)

	_, err = repo.UpsertAnalysisRunStep(ctx, store.AnalysisRunStepInput{
		RunID: "run-a", StepKey: "root_cycles", Status: store.AnalysisRunStepDone,
		Scope: "section_checkpoint.root_cycles", CacheKey: "chart:v1:root",
	})
	require.NoError(t, err)
	_, err = repo.UpsertAnalysisRunStep(ctx, store.AnalysisRunStepInput{
		RunID: "run-a", StepKey: "palaces", Status: store.AnalysisRunStepQueued,
		Scope: "section_checkpoint.palaces", CacheKey: "chart:v1:palaces",
	})
	require.NoError(t, err)

	steps, err := repo.ListAnalysisRunSteps(ctx, store.AnalysisRunStepsQuery{RunID: "run-a"})
	require.NoError(t, err)
	require.Len(t, steps, 2)
	require.Equal(t, store.AnalysisRunStepDone, steps[0].Status)
	require.Equal(t, store.AnalysisRunStepQueued, steps[1].Status)
}
```

- [ ] **Step 2: Run test to verify RED**

Run: `rtk go test ./internal/store -run TestAnalysisRunStepsUpsertAndResumeIncompleteSections -count=1`

Expected: compile failure for missing step types/methods.

- [ ] **Step 3: Add step types**

Add constants:

```go
const (
	AnalysisRunStepQueued  = "queued"
	AnalysisRunStepRunning = "running"
	AnalysisRunStepDone    = "done"
	AnalysisRunStepError   = "error"
	AnalysisRunStepSkipped = "skipped"
)
```

Add `AnalysisRunStep`, `AnalysisRunStepInput`, and `AnalysisRunStepsQuery` with fields:

```go
RunID, StepKey, Status, Scope, CacheKey, Error string
Attempt int
StartedAt, CompletedAt *time.Time
CreatedAt, UpdatedAt time.Time
```

Add repository methods:

```go
UpsertAnalysisRunStep(context.Context, AnalysisRunStepInput) (AnalysisRunStep, error)
ListAnalysisRunSteps(context.Context, AnalysisRunStepsQuery) ([]AnalysisRunStep, error)
```

- [ ] **Step 4: Implement memory step storage**

Use `map[string]map[string]AnalysisRunStep` keyed by `run_id` then `step_key`; preserve `CreatedAt`, update `UpdatedAt`, set `CompletedAt` for terminal step statuses.

- [ ] **Step 5: Add Postgres table**

Add to migration:

```sql
CREATE TABLE IF NOT EXISTS analysis_run_steps (
    run_id TEXT NOT NULL REFERENCES analysis_runs(id) ON DELETE CASCADE,
    step_key TEXT NOT NULL,
    status TEXT NOT NULL,
    scope TEXT NOT NULL DEFAULT '',
    cache_key TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    attempt INT NOT NULL DEFAULT 0,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (run_id, step_key)
);

CREATE INDEX IF NOT EXISTS analysis_run_steps_status_idx
ON analysis_run_steps (run_id, status, step_key);
```

- [ ] **Step 6: Implement Postgres step upsert/list**

Use `ON CONFLICT (run_id, step_key) DO UPDATE` and `ORDER BY step_key`.

- [ ] **Step 7: Verify and commit**

Run: `rtk go test ./internal/store -count=1`

Commit:

```bash
git add api/internal/store api/db/migrations
git commit -m "feat(api): add analysis run section steps"
```

---

### Task 3: Provider Usage Ledger and Metrics

**Files:**
- Modify: `api/internal/store/analysis_runs.go`
- Modify: `api/internal/store/analysis_run_memory.go`
- Modify: `api/internal/store/analysis_run_postgres.go`
- Modify: `api/db/migrations/0009_analysis_scalability.up.sql`
- Modify: `api/db/migrations/0009_analysis_scalability.down.sql`
- Modify: `api/internal/telemetry/metrics.go`
- Test: `api/internal/store/analysis_run_scaling_test.go`
- Test: `api/internal/telemetry/metrics_test.go`

- [ ] **Step 1: Write failing usage ledger test**

```go
func TestAnalysisUsageEventsPersistTokenAndRateLimitData(t *testing.T) {
	repo := store.NewMemoryAnalysisRunRepository()
	ctx := context.Background()
	_, err := repo.CreateAnalysisRun(ctx, store.AnalysisRunInput{
		ID: "run-a", ChartID: "chart-a", EntityAddr: "chart", Scope: "reading",
		RequestKey: "key-a", Status: store.AnalysisRunRunning,
	})
	require.NoError(t, err)

	_, err = repo.AppendLLMUsageEvent(ctx, store.LLMUsageEventInput{
		RunID: "run-a", ProviderID: "openai", ModelID: "gpt-5.5",
		Status: "ok", PromptTokens: 100, CompletionTokens: 40,
		ReasoningTokens: 10, TotalTokens: 150, Estimated: false,
		RateLimitRemaining: 900, RateLimitResetSeconds: 60,
	})
	require.NoError(t, err)

	events, err := repo.ListLLMUsageEvents(ctx, store.LLMUsageEventsQuery{RunID: "run-a"})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, 150, events[0].TotalTokens)
	require.Equal(t, 900, events[0].RateLimitRemaining)
}
```

- [ ] **Step 2: Run test to verify RED**

Run: `rtk go test ./internal/store -run TestAnalysisUsageEventsPersistTokenAndRateLimitData -count=1`

Expected: compile failure for missing usage event types/methods.

- [ ] **Step 3: Add usage types and repository methods**

Add `LLMUsageEvent`, `LLMUsageEventInput`, `LLMUsageEventsQuery` with:

```go
RunID, ProviderID, ModelID, RequestKind, Status, ErrorType string
HTTPStatus int
PromptTokens, CompletionTokens, ReasoningTokens, CachedInputTokens, TotalTokens int
Estimated bool
PromptChars, CompletionChars int
LatencyMS int64
RateLimitRemaining int
RateLimitResetSeconds int
RawUsage, RawRateLimit json.RawMessage
CreatedAt time.Time
```

Repository methods:

```go
AppendLLMUsageEvent(context.Context, LLMUsageEventInput) (LLMUsageEvent, error)
ListLLMUsageEvents(context.Context, LLMUsageEventsQuery) ([]LLMUsageEvent, error)
```

- [ ] **Step 4: Add DB table**

```sql
CREATE TABLE IF NOT EXISTS llm_usage_events (
    id BIGSERIAL PRIMARY KEY,
    run_id TEXT NOT NULL REFERENCES analysis_runs(id) ON DELETE CASCADE,
    provider_id TEXT NOT NULL DEFAULT '',
    model_id TEXT NOT NULL DEFAULT '',
    request_kind TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT '',
    http_status INT NOT NULL DEFAULT 0,
    error_type TEXT NOT NULL DEFAULT '',
    prompt_tokens INT NOT NULL DEFAULT 0,
    completion_tokens INT NOT NULL DEFAULT 0,
    reasoning_tokens INT NOT NULL DEFAULT 0,
    cached_input_tokens INT NOT NULL DEFAULT 0,
    total_tokens INT NOT NULL DEFAULT 0,
    estimated BOOLEAN NOT NULL DEFAULT false,
    prompt_chars INT NOT NULL DEFAULT 0,
    completion_chars INT NOT NULL DEFAULT 0,
    latency_ms BIGINT NOT NULL DEFAULT 0,
    rate_limit_remaining INT NOT NULL DEFAULT 0,
    rate_limit_reset_seconds INT NOT NULL DEFAULT 0,
    raw_usage JSONB NOT NULL DEFAULT '{}'::jsonb,
    raw_rate_limit JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS llm_usage_events_run_idx ON llm_usage_events (run_id, created_at DESC);
CREATE INDEX IF NOT EXISTS llm_usage_events_provider_model_idx ON llm_usage_events (provider_id, model_id, created_at DESC);
```

- [ ] **Step 5: Implement memory/Postgres usage storage**

Memory repository stores a slice per run. Postgres uses insert/list ordered by `created_at DESC, id DESC`.

- [ ] **Step 6: Add telemetry test**

Test `ObserveLLMUsage` writes counters without high-cardinality labels:

```go
func TestLLMUsageMetricsExposeTokenAndRequestCounters(t *testing.T) {
	telemetry.ObserveLLMUsage(telemetry.LLMUsageObservation{
		ProviderID: "openai", ModelID: "gpt-5.5", Status: "ok",
		PromptTokens: 100, CompletionTokens: 40, ReasoningTokens: 10,
		TotalTokens: 150,
	})
	var out strings.Builder
	telemetry.WritePrometheus(&out)
	require.Contains(t, out.String(), "tuvi_llm_requests_total")
	require.Contains(t, out.String(), "tuvi_llm_tokens_total")
	require.NotContains(t, out.String(), "run_id")
}
```

- [ ] **Step 7: Implement telemetry counters**

Add `counter` type next to histogram or a small focused implementation. Labels: `provider`, `model`, `status` for requests and `provider`, `model`, `type`, `estimated` for token counters.

- [ ] **Step 8: Verify and commit**

Run: `rtk go test ./internal/store ./internal/telemetry -count=1`

Commit:

```bash
git add api/internal/store api/internal/telemetry api/db/migrations
git commit -m "feat(api): record llm usage events"
```

---

### Task 4: OpenCode Usage Extraction

**Files:**
- Modify: `api/internal/analysis/types.go`
- Modify: `api/internal/analysis/opencode.go`
- Modify: `api/internal/analysis/opencode_events.go`
- Modify: `api/internal/analysis/opencode_client.go`
- Test: `api/internal/analysis/opencode_usage_test.go`

- [ ] **Step 1: Write failing OpenCode usage normalization test**

```go
func TestNormalizeOpencodeUsageEvent(t *testing.T) {
	raw := opencodeStreamEvent{
		Type: "message.updated",
		Properties: mustJSON(t, map[string]any{
			"sessionID": "session-a",
			"info": map[string]any{
				"id": "msg-a", "role": "assistant",
				"modelID": "gpt-5.5", "providerID": "openai",
				"usage": map[string]any{
					"input": 100, "output": 40, "reasoning": 10, "cacheRead": 5,
				},
			},
		}),
	}
	events := normalizeOpencodeEvent(raw, "session-a", map[string]string{}, map[string]string{})
	require.Len(t, events, 1)
	require.Equal(t, EventUsage, events[0].Type)
	require.Equal(t, 155, events[0].Usage.TotalTokens)
	require.Equal(t, "openai", events[0].Usage.ProviderID)
}
```

- [ ] **Step 2: Run test to verify RED**

Run: `rtk go test ./internal/analysis -run TestNormalizeOpencodeUsageEvent -count=1`

Expected: compile failure for `EventUsage` and `Usage`.

- [ ] **Step 3: Add normalized usage event type**

In `analysis/types.go`:

```go
const EventUsage EventType = "usage"

type UsageEvent struct {
	ProviderID string `json:"provider_id,omitempty"`
	ModelID string `json:"model_id,omitempty"`
	Status string `json:"status,omitempty"`
	ErrorType string `json:"error_type,omitempty"`
	HTTPStatus int `json:"http_status,omitempty"`
	PromptTokens int `json:"prompt_tokens,omitempty"`
	CompletionTokens int `json:"completion_tokens,omitempty"`
	ReasoningTokens int `json:"reasoning_tokens,omitempty"`
	CachedInputTokens int `json:"cached_input_tokens,omitempty"`
	TotalTokens int `json:"total_tokens,omitempty"`
	Estimated bool `json:"estimated,omitempty"`
	PromptChars int `json:"prompt_chars,omitempty"`
	CompletionChars int `json:"completion_chars,omitempty"`
	LatencyMS int64 `json:"latency_ms,omitempty"`
	RateLimitRemaining int `json:"rate_limit_remaining,omitempty"`
	RateLimitResetSeconds int `json:"rate_limit_reset_seconds,omitempty"`
	RawUsage json.RawMessage `json:"raw_usage,omitempty"`
	RawRateLimit json.RawMessage `json:"raw_rate_limit,omitempty"`
}

type Event struct {
	...
	Usage *UsageEvent `json:"usage,omitempty"`
}
```

- [ ] **Step 4: Parse OpenCode usage payloads defensively**

Extend `opencodeMessageInfo` with optional provider/model/usage fields. Accept common names: `input`, `inputTokens`, `promptTokens`, `output`, `outputTokens`, `completionTokens`, `reasoning`, `reasoningTokens`, `cacheRead`, `cachedInputTokens`.

- [ ] **Step 5: Add terminal estimated usage fallback**

In `streamPrompt`, if no exact usage event arrives before terminal completion, emit one estimated `EventUsage` with:

```go
PromptChars: len([]rune(req.Prompt + AnalyzerSystemPrompt))
CompletionChars: len([]rune(final text observed from deltas or response parts))
Estimated: true
Status: "ok" or "error"
ProviderID/ModelID from request/default model
LatencyMS from stream duration
```

- [ ] **Step 6: Verify and commit**

Run: `rtk go test ./internal/analysis -count=1`

Commit:

```bash
git add api/internal/analysis
git commit -m "feat(api): normalize opencode usage events"
```

---

### Task 5: Persist Usage and Expose Queue Backpressure

**Files:**
- Modify: `api/internal/apihttp/routes/analysis_runs.go`
- Modify: `api/internal/apihttp/analysis_runs_test.go`
- Modify: `api/internal/telemetry/store.go`

- [ ] **Step 1: Write failing API test for usage persistence**

Add to `analysis_runs_test.go` a fake analyzer stream containing an `analysis.Event{Type: analysis.EventUsage, Usage: ...}`. Assert the run repository has one usage event and the event stream still reaches `done`.

- [ ] **Step 2: Run test to verify RED**

Run: `rtk go test ./internal/apihttp -run TestAnalyzeQuestionPersistsUsageEvents -count=1`

Expected: fail because route ignores `EventUsage`.

- [ ] **Step 3: Persist usage events in run execution**

In `executeAnalysisRun`, when `event.Type == analysis.EventUsage`, call `AppendLLMUsageEvent`, call `telemetry.ObserveLLMUsage`, and do not append raw usage details to user-visible delta text. It is acceptable to append a structured `usage` run event for internal replay.

- [ ] **Step 4: Add queue-depth response metadata**

When creating or reusing a run, compute `AnalysisRunQueueDepth` and include it in the initial run response payload as:

```json
{
  "queue": {"queued": 12, "running": 3}
}
```

Do not block run creation based on queue depth in this task.

- [ ] **Step 5: Verify and commit**

Run: `rtk go test ./internal/apihttp ./internal/store ./internal/analysis ./internal/telemetry -count=1`

Commit:

```bash
git add api/internal/apihttp api/internal/telemetry api/internal/store
git commit -m "feat(api): persist analysis usage telemetry"
```

---

### Task 6: Final Validation, Rebuild, and Push

**Files:**
- No new files unless tests reveal required fixes.

- [ ] **Step 1: Run full Go suite**

Run: `rtk go test ./... -count=1` from `/Users/tudo/repo/psn/tuvi-ai/api`.

Expected: PASS.

- [ ] **Step 2: Rebuild services**

Run: `rtk docker compose up -d --build api web` from repo root.

Expected: API container healthy.

- [ ] **Step 3: Restart OpenCode**

Run:

```bash
rtk proxy screen -S tuvi-opencode -X quit || true
lsof -tiTCP:4096 -sTCP:LISTEN | xargs -r kill
rtk proxy screen -dmS tuvi-opencode opencode serve --hostname 127.0.0.1 --port 4096
rtk curl -sS http://127.0.0.1:4096/mcp
```

Expected: JSON contains `"tuvi_chart":{"status":"connected"}`.

- [ ] **Step 4: Push branch**

Run:

```bash
git status --short
git push origin feat/analysis-workbench
```

Expected: branch pushed; only unrelated pre-existing untracked docs may remain.

---

## Self-Review

- Spec coverage: queue leasing, section checkpoints, usage ledger, metrics, OpenCode extraction, API persistence, and rebuild are covered.
- Placeholder scan: no placeholder markers or incomplete implementation steps are present.
- Scope check: provider load rebalancing itself is intentionally excluded; this plan creates the data and queue foundations required before routing decisions are reliable.
