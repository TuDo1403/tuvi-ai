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
ON analysis_run_steps (run_id, status, created_at, step_key);
