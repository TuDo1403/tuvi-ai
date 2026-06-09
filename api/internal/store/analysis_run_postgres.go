package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	createAnalysisRunSQL = `
INSERT INTO analysis_runs (
    id,
    chart_id,
    entity_addr,
    scope,
    year,
    month,
    day,
    hour,
    question,
    topic,
    request_key,
    status,
    conversation_id,
    assistant_message_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING
    id,
    chart_id,
    entity_addr,
    scope,
    year,
    month,
    day,
    hour,
    question,
    topic,
    request_key,
    status,
    error,
    final_signature,
    conversation_id,
    assistant_message_id,
    worker_id,
    lease_until,
    started_at,
    attempts,
    created_at,
    updated_at,
    completed_at`

	getAnalysisRunSQL = `
SELECT
    id,
    chart_id,
    entity_addr,
    scope,
    year,
    month,
    day,
    hour,
    question,
    topic,
    request_key,
    status,
    error,
    final_signature,
    conversation_id,
    assistant_message_id,
    worker_id,
    lease_until,
    started_at,
    attempts,
    created_at,
    updated_at,
    completed_at
FROM analysis_runs
WHERE id = $1`

	getActiveAnalysisRunSQL = `
SELECT
    id,
    chart_id,
    entity_addr,
    scope,
    year,
    month,
    day,
    hour,
    question,
    topic,
    request_key,
    status,
    error,
    final_signature,
    conversation_id,
    assistant_message_id,
    worker_id,
    lease_until,
    started_at,
    attempts,
    created_at,
    updated_at,
    completed_at
FROM analysis_runs
WHERE chart_id = $1
  AND request_key = $2
  AND status IN ('queued', 'running')
ORDER BY created_at DESC
LIMIT 1`

	updateAnalysisRunStatusSQL = `
UPDATE analysis_runs
SET status = $2,
    error = $3,
    final_signature = $4,
    worker_id = CASE
        WHEN $2 = 'running' AND $5 <> '' THEN $5
        WHEN $2 IN ('done', 'error', 'cancelled', 'interrupted') THEN ''
        ELSE worker_id
    END,
    lease_until = CASE
        WHEN $2 = 'running' AND $6 > 0 THEN $7::timestamptz + ($6::bigint * interval '1 millisecond')
        WHEN $2 IN ('done', 'error', 'cancelled', 'interrupted') THEN NULL
        ELSE lease_until
    END,
    started_at = CASE
        WHEN $2 = 'running' THEN COALESCE(started_at, $7::timestamptz)
        ELSE started_at
    END,
    attempts = CASE
        WHEN $2 = 'running' AND $6 > 0 THEN attempts + 1
        ELSE attempts
    END,
    updated_at = $7::timestamptz,
    completed_at = CASE WHEN $2 IN ('done', 'error', 'cancelled', 'interrupted') THEN $7::timestamptz ELSE completed_at END
WHERE id = $1
RETURNING
    id,
    chart_id,
    entity_addr,
    scope,
    year,
    month,
    day,
    hour,
    question,
    topic,
    request_key,
    status,
    error,
    final_signature,
    conversation_id,
    assistant_message_id,
    worker_id,
    lease_until,
    started_at,
    attempts,
    created_at,
    updated_at,
    completed_at`

	claimQueuedAnalysisRunSQL = `
WITH picked AS (
    SELECT id
    FROM analysis_runs
    WHERE status = 'queued'
       OR (status = 'running' AND lease_until IS NOT NULL AND lease_until <= $3::timestamptz)
    ORDER BY created_at ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE analysis_runs
SET status = 'running',
    worker_id = $1,
    started_at = COALESCE(started_at, $3::timestamptz),
    lease_until = $3::timestamptz + ($2::bigint * interval '1 millisecond'),
    attempts = attempts + 1,
    updated_at = $3::timestamptz
FROM picked
WHERE analysis_runs.id = picked.id
RETURNING
    analysis_runs.id,
    analysis_runs.chart_id,
    analysis_runs.entity_addr,
    analysis_runs.scope,
    analysis_runs.year,
    analysis_runs.month,
    analysis_runs.day,
    analysis_runs.hour,
    analysis_runs.question,
    analysis_runs.topic,
    analysis_runs.request_key,
    analysis_runs.status,
    analysis_runs.error,
    analysis_runs.final_signature,
    analysis_runs.conversation_id,
    analysis_runs.assistant_message_id,
    analysis_runs.worker_id,
    analysis_runs.lease_until,
    analysis_runs.started_at,
    analysis_runs.attempts,
    analysis_runs.created_at,
    analysis_runs.updated_at,
    analysis_runs.completed_at`

	appendAnalysisRunEventSQL = `
WITH next AS (
    UPDATE analysis_runs
    SET next_seq = next_seq + 1,
        updated_at = now()
    WHERE id = $1
    RETURNING next_seq - 1 AS seq
)
INSERT INTO analysis_run_events (run_id, seq, event_type, payload, text)
SELECT $1, next.seq, $2, $3, $4 FROM next
RETURNING run_id, seq, event_type, payload, text, created_at`

	listAnalysisRunEventsSQL = `
SELECT run_id, seq, event_type, payload, text, created_at
FROM analysis_run_events
WHERE run_id = $1 AND seq > $2
ORDER BY seq
LIMIT $3`

	listAnalysisRunsSQL = `
SELECT
    id,
    chart_id,
    entity_addr,
    scope,
    year,
    month,
    day,
    hour,
    question,
    topic,
    request_key,
    status,
    error,
    final_signature,
    conversation_id,
    assistant_message_id,
    worker_id,
    lease_until,
    started_at,
    attempts,
    created_at,
    updated_at,
    completed_at
FROM analysis_runs
WHERE chart_id = $1
  AND ($2 = '' OR status = $2)
ORDER BY created_at DESC
LIMIT $3`

	analysisRunQueueDepthSQL = `
SELECT
    count(*) FILTER (WHERE status = 'queued')::int AS queued,
    count(*) FILTER (WHERE status = 'running')::int AS running
FROM analysis_runs
WHERE status IN ('queued', 'running')`

	upsertAnalysisRunStepSQL = `
INSERT INTO analysis_run_steps (
    run_id,
    step_key,
    status,
    scope,
    cache_key,
    error,
    attempt,
    started_at,
    completed_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (run_id, step_key) DO UPDATE
SET status = EXCLUDED.status,
    scope = EXCLUDED.scope,
    cache_key = EXCLUDED.cache_key,
    error = EXCLUDED.error,
    attempt = CASE WHEN EXCLUDED.attempt = 0 THEN analysis_run_steps.attempt ELSE EXCLUDED.attempt END,
    started_at = EXCLUDED.started_at,
    completed_at = EXCLUDED.completed_at,
    updated_at = now()
RETURNING
    run_id,
    step_key,
    status,
    scope,
    cache_key,
    error,
    attempt,
    started_at,
    completed_at,
    created_at,
    updated_at`

	listAnalysisRunStepsSQL = `
SELECT
    run_id,
    step_key,
    status,
    scope,
    cache_key,
    error,
    attempt,
    started_at,
    completed_at,
    created_at,
    updated_at
FROM analysis_run_steps
WHERE run_id = $1
  AND ($2 = '' OR status = $2)
ORDER BY created_at ASC, step_key ASC`

	appendLLMUsageEventSQL = `
INSERT INTO llm_usage_events (
    run_id,
    provider_id,
    model_id,
    request_kind,
    status,
    http_status,
    error_type,
    prompt_tokens,
    completion_tokens,
    reasoning_tokens,
    cached_input_tokens,
    total_tokens,
    estimated,
    prompt_chars,
    completion_chars,
    latency_ms,
    rate_limit_remaining,
    rate_limit_reset_seconds,
    raw_usage,
    raw_rate_limit
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
RETURNING
    id,
    run_id,
    provider_id,
    model_id,
    request_kind,
    status,
    http_status,
    error_type,
    prompt_tokens,
    completion_tokens,
    reasoning_tokens,
    cached_input_tokens,
    total_tokens,
    estimated,
    prompt_chars,
    completion_chars,
    latency_ms,
    rate_limit_remaining,
    rate_limit_reset_seconds,
    raw_usage,
    raw_rate_limit,
    created_at`

	listLLMUsageEventsSQL = `
SELECT
    id,
    run_id,
    provider_id,
    model_id,
    request_kind,
    status,
    http_status,
    error_type,
    prompt_tokens,
    completion_tokens,
    reasoning_tokens,
    cached_input_tokens,
    total_tokens,
    estimated,
    prompt_chars,
    completion_chars,
    latency_ms,
    rate_limit_remaining,
    rate_limit_reset_seconds,
    raw_usage,
    raw_rate_limit,
    created_at
FROM llm_usage_events
WHERE run_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2`
)

// PostgresAnalysisRunRepository stores durable analysis runs in Postgres.
type PostgresAnalysisRunRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresAnalysisRunRepository creates a pgx-backed run repository.
func NewPostgresAnalysisRunRepository(pool *pgxpool.Pool) *PostgresAnalysisRunRepository {
	return &PostgresAnalysisRunRepository{pool: pool}
}

func (r *PostgresAnalysisRunRepository) CreateAnalysisRun(ctx context.Context, input AnalysisRunInput) (AnalysisRun, error) {
	if err := r.ready(); err != nil {
		return AnalysisRun{}, err
	}
	normalized, err := normalizeAnalysisRunInput(input)
	if err != nil {
		return AnalysisRun{}, err
	}
	return scanAnalysisRun(r.pool.QueryRow(ctx,
		createAnalysisRunSQL,
		normalized.ID,
		normalized.ChartID,
		normalized.EntityAddr,
		normalized.Scope,
		int(normalized.Time.Year),
		int(normalized.Time.Month),
		int(normalized.Time.Day),
		int(normalized.Time.Hour),
		normalized.Question,
		normalized.Topic,
		normalized.RequestKey,
		normalized.Status,
		normalized.ConversationID,
		normalized.AssistantMessageID,
	))
}

func (r *PostgresAnalysisRunRepository) GetAnalysisRun(ctx context.Context, id string) (AnalysisRun, bool, error) {
	if err := r.ready(); err != nil {
		return AnalysisRun{}, false, err
	}
	run, err := scanAnalysisRun(r.pool.QueryRow(ctx, getAnalysisRunSQL, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return AnalysisRun{}, false, nil
	}
	if err != nil {
		return AnalysisRun{}, false, err
	}
	return run, true, nil
}

func (r *PostgresAnalysisRunRepository) GetActiveAnalysisRun(ctx context.Context, chartID, requestKey string) (AnalysisRun, bool, error) {
	if err := r.ready(); err != nil {
		return AnalysisRun{}, false, err
	}
	run, err := scanAnalysisRun(r.pool.QueryRow(ctx, getActiveAnalysisRunSQL, chartID, requestKey))
	if errors.Is(err, pgx.ErrNoRows) {
		return AnalysisRun{}, false, nil
	}
	if err != nil {
		return AnalysisRun{}, false, err
	}
	return run, true, nil
}

func (r *PostgresAnalysisRunRepository) UpdateAnalysisRunStatus(ctx context.Context, input AnalysisRunStatusInput) (AnalysisRun, error) {
	if err := r.ready(); err != nil {
		return AnalysisRun{}, err
	}
	normalized, err := normalizeAnalysisRunStatusInput(input)
	if err != nil {
		return AnalysisRun{}, err
	}
	return scanAnalysisRun(r.pool.QueryRow(ctx,
		updateAnalysisRunStatusSQL,
		normalized.ID,
		normalized.Status,
		normalized.Error,
		normalized.FinalSignature,
		normalized.WorkerID,
		normalized.LeaseFor.Milliseconds(),
		normalized.Now,
	))
}

func (r *PostgresAnalysisRunRepository) AppendAnalysisRunEvent(ctx context.Context, input AnalysisRunEventInput) (AnalysisRunEvent, error) {
	if err := r.ready(); err != nil {
		return AnalysisRunEvent{}, err
	}
	normalized, err := normalizeAnalysisRunEventInput(input)
	if err != nil {
		return AnalysisRunEvent{}, err
	}
	return scanAnalysisRunEvent(r.pool.QueryRow(ctx, appendAnalysisRunEventSQL, normalized.RunID, normalized.EventType, normalized.Payload, normalized.Text))
}

func (r *PostgresAnalysisRunRepository) ListAnalysisRunEvents(ctx context.Context, query AnalysisRunEventsQuery) ([]AnalysisRunEvent, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	limit := query.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := r.pool.Query(ctx, listAnalysisRunEventsSQL, query.RunID, query.AfterSeq, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AnalysisRunEvent{}
	for rows.Next() {
		event, err := scanAnalysisRunEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, event)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PostgresAnalysisRunRepository) ListAnalysisRuns(ctx context.Context, query AnalysisRunsQuery) ([]AnalysisRun, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	limit := query.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, listAnalysisRunsSQL, query.ChartID, query.Status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AnalysisRun{}
	for rows.Next() {
		run, err := scanAnalysisRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, run)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PostgresAnalysisRunRepository) ClaimQueuedAnalysisRun(ctx context.Context, input AnalysisRunClaimInput) (AnalysisRun, bool, error) {
	if err := r.ready(); err != nil {
		return AnalysisRun{}, false, err
	}
	normalized, err := normalizeAnalysisRunClaimInput(input)
	if err != nil {
		return AnalysisRun{}, false, err
	}
	run, err := scanAnalysisRun(r.pool.QueryRow(ctx, claimQueuedAnalysisRunSQL, normalized.WorkerID, normalized.LeaseFor.Milliseconds(), normalized.Now))
	if errors.Is(err, pgx.ErrNoRows) {
		return AnalysisRun{}, false, nil
	}
	if err != nil {
		return AnalysisRun{}, false, err
	}
	return run, true, nil
}

func (r *PostgresAnalysisRunRepository) AnalysisRunQueueDepth(ctx context.Context) (AnalysisRunQueueDepth, error) {
	if err := r.ready(); err != nil {
		return AnalysisRunQueueDepth{}, err
	}
	var depth AnalysisRunQueueDepth
	if err := r.pool.QueryRow(ctx, analysisRunQueueDepthSQL).Scan(&depth.Queued, &depth.Running); err != nil {
		return AnalysisRunQueueDepth{}, err
	}
	return depth, nil
}

func (r *PostgresAnalysisRunRepository) UpsertAnalysisRunStep(ctx context.Context, input AnalysisRunStepInput) (AnalysisRunStep, error) {
	if err := r.ready(); err != nil {
		return AnalysisRunStep{}, err
	}
	normalized, err := normalizeAnalysisRunStepInput(input)
	if err != nil {
		return AnalysisRunStep{}, err
	}
	return scanAnalysisRunStep(r.pool.QueryRow(ctx,
		upsertAnalysisRunStepSQL,
		normalized.RunID,
		normalized.StepKey,
		normalized.Status,
		normalized.Scope,
		normalized.CacheKey,
		normalized.Error,
		normalized.Attempt,
		normalized.StartedAt,
		normalized.CompletedAt,
	))
}

func (r *PostgresAnalysisRunRepository) ListAnalysisRunSteps(ctx context.Context, query AnalysisRunStepsQuery) ([]AnalysisRunStep, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	normalized, err := normalizeAnalysisRunStepsQuery(query)
	if err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, listAnalysisRunStepsSQL, normalized.RunID, normalized.Status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AnalysisRunStep{}
	for rows.Next() {
		step, err := scanAnalysisRunStep(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, step)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PostgresAnalysisRunRepository) AppendLLMUsageEvent(ctx context.Context, input LLMUsageEventInput) (LLMUsageEvent, error) {
	if err := r.ready(); err != nil {
		return LLMUsageEvent{}, err
	}
	normalized, err := normalizeLLMUsageEventInput(input)
	if err != nil {
		return LLMUsageEvent{}, err
	}
	return scanLLMUsageEvent(r.pool.QueryRow(ctx,
		appendLLMUsageEventSQL,
		normalized.RunID,
		normalized.ProviderID,
		normalized.ModelID,
		normalized.RequestKind,
		normalized.Status,
		normalized.HTTPStatus,
		normalized.ErrorType,
		normalized.PromptTokens,
		normalized.CompletionTokens,
		normalized.ReasoningTokens,
		normalized.CachedInputTokens,
		normalized.TotalTokens,
		normalized.Estimated,
		normalized.PromptChars,
		normalized.CompletionChars,
		normalized.LatencyMS,
		normalized.RateLimitRemaining,
		normalized.RateLimitResetSeconds,
		normalized.RawUsage,
		normalized.RawRateLimit,
	))
}

func (r *PostgresAnalysisRunRepository) ListLLMUsageEvents(ctx context.Context, query LLMUsageEventsQuery) ([]LLMUsageEvent, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	normalized, err := normalizeLLMUsageEventsQuery(query)
	if err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, listLLMUsageEventsSQL, normalized.RunID, normalized.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LLMUsageEvent{}
	for rows.Next() {
		event, err := scanLLMUsageEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, event)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PostgresAnalysisRunRepository) ready() error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("store: nil postgres pool")
	}
	return nil
}

type analysisRunRow interface {
	Scan(dest ...any) error
}

func scanAnalysisRun(row analysisRunRow) (AnalysisRun, error) {
	var run AnalysisRun
	var year, month, day, hour int
	if err := row.Scan(
		&run.ID,
		&run.ChartID,
		&run.EntityAddr,
		&run.Scope,
		&year,
		&month,
		&day,
		&hour,
		&run.Question,
		&run.Topic,
		&run.RequestKey,
		&run.Status,
		&run.Error,
		&run.FinalSignature,
		&run.ConversationID,
		&run.AssistantMessageID,
		&run.WorkerID,
		&run.LeaseUntil,
		&run.StartedAt,
		&run.Attempts,
		&run.CreatedAt,
		&run.UpdatedAt,
		&run.CompletedAt,
	); err != nil {
		return AnalysisRun{}, err
	}
	run.Time.Year = year
	run.Time.Month = uint8(month)
	run.Time.Day = uint8(day)
	run.Time.Hour = uint8(hour)
	return run, nil
}

func scanAnalysisRunEvent(row analysisRunRow) (AnalysisRunEvent, error) {
	var event AnalysisRunEvent
	if err := row.Scan(
		&event.RunID,
		&event.Seq,
		&event.EventType,
		&event.Payload,
		&event.Text,
		&event.CreatedAt,
	); err != nil {
		return AnalysisRunEvent{}, err
	}
	event.Payload = append([]byte(nil), event.Payload...)
	return event, nil
}

func scanAnalysisRunStep(row analysisRunRow) (AnalysisRunStep, error) {
	var step AnalysisRunStep
	if err := row.Scan(
		&step.RunID,
		&step.StepKey,
		&step.Status,
		&step.Scope,
		&step.CacheKey,
		&step.Error,
		&step.Attempt,
		&step.StartedAt,
		&step.CompletedAt,
		&step.CreatedAt,
		&step.UpdatedAt,
	); err != nil {
		return AnalysisRunStep{}, err
	}
	return step, nil
}

func scanLLMUsageEvent(row analysisRunRow) (LLMUsageEvent, error) {
	var event LLMUsageEvent
	if err := row.Scan(
		&event.ID,
		&event.RunID,
		&event.ProviderID,
		&event.ModelID,
		&event.RequestKind,
		&event.Status,
		&event.HTTPStatus,
		&event.ErrorType,
		&event.PromptTokens,
		&event.CompletionTokens,
		&event.ReasoningTokens,
		&event.CachedInputTokens,
		&event.TotalTokens,
		&event.Estimated,
		&event.PromptChars,
		&event.CompletionChars,
		&event.LatencyMS,
		&event.RateLimitRemaining,
		&event.RateLimitResetSeconds,
		&event.RawUsage,
		&event.RawRateLimit,
		&event.CreatedAt,
	); err != nil {
		return LLMUsageEvent{}, err
	}
	event.RawUsage = append([]byte(nil), event.RawUsage...)
	event.RawRateLimit = append([]byte(nil), event.RawRateLimit...)
	return event, nil
}
