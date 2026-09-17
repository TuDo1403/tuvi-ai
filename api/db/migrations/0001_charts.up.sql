CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS charts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id TEXT NOT NULL DEFAULT '',
    label TEXT NOT NULL DEFAULT '',
    subject JSONB NOT NULL,
    convention JSONB NOT NULL,
    build_hash BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, build_hash)
);

CREATE INDEX IF NOT EXISTS charts_created_at_idx ON charts (created_at, id);
CREATE INDEX IF NOT EXISTS charts_build_hash_created_idx ON charts (build_hash, created_at, id);
