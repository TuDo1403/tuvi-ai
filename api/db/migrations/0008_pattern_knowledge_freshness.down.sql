DROP INDEX IF EXISTS pattern_knowledge_cards_last_used_idx;
DROP INDEX IF EXISTS pattern_knowledge_cards_freshness_idx;

ALTER TABLE pattern_knowledge_cards
    DROP COLUMN IF EXISTS last_used_at,
    DROP COLUMN IF EXISTS validated_at,
    DROP COLUMN IF EXISTS prompt_version,
    DROP COLUMN IF EXISTS knowledge_corpus_hash,
    DROP COLUMN IF EXISTS pattern_contract_version;
