CREATE TABLE IF NOT EXISTS analysis_content (
    signature TEXT PRIMARY KEY,
    entity_addr TEXT NOT NULL,
    scope TEXT NOT NULL,
    locale TEXT NOT NULL DEFAULT 'vi',
    model TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    markdown TEXT NOT NULL,
    refs JSONB NOT NULL DEFAULT '[]'::jsonb,
    trace JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS chart_analysis (
    chart_id TEXT NOT NULL,
    entity_addr TEXT NOT NULL,
    scope TEXT NOT NULL,
    year INT NOT NULL DEFAULT 0,
    month INT NOT NULL DEFAULT 0,
    day INT NOT NULL DEFAULT 0,
    hour INT NOT NULL DEFAULT 0,
    signature TEXT NOT NULL REFERENCES analysis_content(signature) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (chart_id, entity_addr, scope, year, month, day, hour)
);

CREATE INDEX IF NOT EXISTS chart_analysis_signature_idx ON chart_analysis (signature);
CREATE INDEX IF NOT EXISTS analysis_content_status_idx ON analysis_content (status);
