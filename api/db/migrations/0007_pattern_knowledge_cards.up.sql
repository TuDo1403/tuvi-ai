CREATE TABLE IF NOT EXISTS pattern_knowledge_cards (
    pattern_id TEXT NOT NULL,
    locale TEXT NOT NULL DEFAULT 'vi',
    status TEXT NOT NULL DEFAULT 'candidate',
    version INT NOT NULL DEFAULT 1,
    aliases JSONB NOT NULL DEFAULT '[]',
    summary TEXT NOT NULL DEFAULT '',
    claims JSONB NOT NULL DEFAULT '[]',
    applicability_rules JSONB NOT NULL DEFAULT '[]',
    failure_modes JSONB NOT NULL DEFAULT '[]',
    source_chunk_ids JSONB NOT NULL DEFAULT '[]',
    created_from_run_id TEXT NOT NULL DEFAULT '',
    confidence TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (pattern_id, locale, version),
    CONSTRAINT pattern_knowledge_cards_status_chk
        CHECK (status IN ('candidate', 'validated', 'rejected', 'stale'))
);

CREATE INDEX IF NOT EXISTS pattern_knowledge_cards_lookup_idx
ON pattern_knowledge_cards (pattern_id, locale, status, updated_at DESC);

CREATE INDEX IF NOT EXISTS pattern_knowledge_cards_metadata_gin_idx
ON pattern_knowledge_cards USING gin (metadata);
