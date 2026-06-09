ALTER TABLE pattern_knowledge_cards
    ADD COLUMN IF NOT EXISTS pattern_contract_version TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS knowledge_corpus_hash TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS prompt_version TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS validated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_used_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS pattern_knowledge_cards_freshness_idx
ON pattern_knowledge_cards (pattern_id, locale, status, pattern_contract_version, knowledge_corpus_hash, prompt_version);

CREATE INDEX IF NOT EXISTS pattern_knowledge_cards_last_used_idx
ON pattern_knowledge_cards (last_used_at DESC);
