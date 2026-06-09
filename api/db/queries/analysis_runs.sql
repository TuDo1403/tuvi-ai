-- name: CreateAnalysisRun :one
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
RETURNING *;

-- name: GetAnalysisRun :one
SELECT * FROM analysis_runs WHERE id = $1;

-- name: GetActiveAnalysisRun :one
SELECT * FROM analysis_runs
WHERE chart_id = $1
  AND request_key = $2
  AND status IN ('queued', 'running')
ORDER BY created_at DESC
LIMIT 1;

-- name: UpdateAnalysisRunStatus :one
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
RETURNING *;

-- name: ClaimQueuedAnalysisRun :one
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
RETURNING analysis_runs.*;

-- name: AppendAnalysisRunEvent :one
WITH next AS (
    UPDATE analysis_runs
    SET next_seq = next_seq + 1,
        updated_at = now()
    WHERE id = $1
    RETURNING next_seq - 1 AS seq
)
INSERT INTO analysis_run_events (run_id, seq, event_type, payload, text)
SELECT $1, next.seq, $2, $3, $4 FROM next
RETURNING *;

-- name: ListAnalysisRunEvents :many
SELECT * FROM analysis_run_events
WHERE run_id = $1 AND seq > $2
ORDER BY seq
LIMIT $3;

-- name: ListAnalysisRunsForChart :many
SELECT * FROM analysis_runs
WHERE chart_id = $1
  AND ($2 = '' OR status = $2)
ORDER BY created_at DESC
LIMIT $3;
