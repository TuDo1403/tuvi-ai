DROP INDEX IF EXISTS llm_usage_events_provider_model_idx;
DROP INDEX IF EXISTS llm_usage_events_run_idx;
DROP TABLE IF EXISTS llm_usage_events;

DROP INDEX IF EXISTS analysis_run_steps_status_idx;
DROP TABLE IF EXISTS analysis_run_steps;

DROP INDEX IF EXISTS analysis_runs_running_lease_idx;
DROP INDEX IF EXISTS analysis_runs_queue_claim_idx;

ALTER TABLE analysis_runs
    DROP COLUMN IF EXISTS attempts,
    DROP COLUMN IF EXISTS started_at,
    DROP COLUMN IF EXISTS lease_until,
    DROP COLUMN IF EXISTS worker_id;
