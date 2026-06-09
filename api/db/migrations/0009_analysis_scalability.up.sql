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
