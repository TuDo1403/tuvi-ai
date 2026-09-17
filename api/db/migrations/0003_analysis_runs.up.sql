CREATE TABLE IF NOT EXISTS analysis_runs (
    id TEXT PRIMARY KEY,
    chart_id TEXT NOT NULL,
    entity_addr TEXT NOT NULL,
    scope TEXT NOT NULL,
    year INT NOT NULL DEFAULT 0,
    month INT NOT NULL DEFAULT 0,
    day INT NOT NULL DEFAULT 0,
    hour INT NOT NULL DEFAULT 0,
    question TEXT NOT NULL DEFAULT '',
    topic TEXT NOT NULL DEFAULT 'general',
    request_key TEXT NOT NULL,
    status TEXT NOT NULL,
    error TEXT NOT NULL DEFAULT '',
    final_signature TEXT NOT NULL DEFAULT '',
    next_seq BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS analysis_run_events (
    run_id TEXT NOT NULL REFERENCES analysis_runs(id) ON DELETE CASCADE,
    seq BIGINT NOT NULL,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    text TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (run_id, seq)
);

CREATE INDEX IF NOT EXISTS analysis_runs_chart_created_idx ON analysis_runs (chart_id, created_at DESC);
CREATE INDEX IF NOT EXISTS analysis_runs_chart_status_created_idx ON analysis_runs (chart_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS analysis_runs_active_request_idx
ON analysis_runs (chart_id, request_key, created_at DESC)
WHERE status IN ('queued', 'running');
CREATE INDEX IF NOT EXISTS analysis_run_events_run_seq_idx ON analysis_run_events (run_id, seq);
