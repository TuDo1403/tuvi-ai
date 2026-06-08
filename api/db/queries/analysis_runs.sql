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
    updated_at = now(),
    completed_at = CASE WHEN $2 IN ('done', 'error', 'cancelled', 'interrupted') THEN now() ELSE completed_at END
WHERE id = $1
RETURNING *;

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
