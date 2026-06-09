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

CREATE INDEX IF NOT EXISTS llm_usage_events_run_idx
ON llm_usage_events (run_id, created_at DESC);

CREATE INDEX IF NOT EXISTS llm_usage_events_provider_model_idx
ON llm_usage_events (provider_id, model_id, created_at DESC);
