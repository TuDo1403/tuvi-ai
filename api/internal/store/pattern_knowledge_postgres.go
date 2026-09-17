package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	upsertPatternKnowledgeCardSQL = `
INSERT INTO pattern_knowledge_cards (
    pattern_id, locale, status, version, aliases, summary, claims,
    applicability_rules, failure_modes, source_chunk_ids, created_from_run_id,
    confidence, pattern_contract_version, knowledge_corpus_hash, prompt_version,
    metadata, validated_at, last_used_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, now()
)
ON CONFLICT (pattern_id, locale, version) DO UPDATE SET
    status = EXCLUDED.status,
    aliases = EXCLUDED.aliases,
    summary = EXCLUDED.summary,
    claims = EXCLUDED.claims,
    applicability_rules = EXCLUDED.applicability_rules,
    failure_modes = EXCLUDED.failure_modes,
    source_chunk_ids = EXCLUDED.source_chunk_ids,
    created_from_run_id = EXCLUDED.created_from_run_id,
    confidence = EXCLUDED.confidence,
    pattern_contract_version = EXCLUDED.pattern_contract_version,
    knowledge_corpus_hash = EXCLUDED.knowledge_corpus_hash,
    prompt_version = EXCLUDED.prompt_version,
    metadata = EXCLUDED.metadata,
    validated_at = EXCLUDED.validated_at,
    last_used_at = EXCLUDED.last_used_at,
    updated_at = now()
RETURNING pattern_id, locale, status, version, aliases, summary, claims,
    applicability_rules, failure_modes, source_chunk_ids, created_from_run_id,
    confidence, pattern_contract_version, knowledge_corpus_hash, prompt_version,
    metadata, validated_at, last_used_at, created_at, updated_at`

	listPatternKnowledgeCardsSQL = `
SELECT pattern_id, locale, status, version, aliases, summary, claims,
    applicability_rules, failure_modes, source_chunk_ids, created_from_run_id,
    confidence, pattern_contract_version, knowledge_corpus_hash, prompt_version,
    metadata, validated_at, last_used_at, created_at, updated_at
FROM pattern_knowledge_cards
WHERE (cardinality($1::text[]) = 0 OR pattern_id = ANY($1::text[]))
  AND ($2 = '' OR locale = $2)
  AND (cardinality($3::text[]) = 0 OR status = ANY($3::text[]))
ORDER BY updated_at DESC, pattern_id, version DESC
LIMIT $4`
)

// PostgresPatternKnowledgeRepository stores reusable doctrine cards in Postgres.
type PostgresPatternKnowledgeRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresPatternKnowledgeRepository(pool *pgxpool.Pool) *PostgresPatternKnowledgeRepository {
	return &PostgresPatternKnowledgeRepository{pool: pool}
}

func (r *PostgresPatternKnowledgeRepository) UpsertPatternKnowledgeCard(ctx context.Context, input PatternKnowledgeCardInput) (PatternKnowledgeCard, error) {
	if err := r.ready(); err != nil {
		return PatternKnowledgeCard{}, err
	}
	card, err := normalizePatternKnowledgeCardInput(input)
	if err != nil {
		return PatternKnowledgeCard{}, err
	}
	aliases, err := json.Marshal(card.Aliases)
	if err != nil {
		return PatternKnowledgeCard{}, err
	}
	claims, err := json.Marshal(card.Claims)
	if err != nil {
		return PatternKnowledgeCard{}, err
	}
	rules, err := json.Marshal(card.ApplicabilityRules)
	if err != nil {
		return PatternKnowledgeCard{}, err
	}
	failures, err := json.Marshal(card.FailureModes)
	if err != nil {
		return PatternKnowledgeCard{}, err
	}
	chunks, err := json.Marshal(card.SourceChunkIDs)
	if err != nil {
		return PatternKnowledgeCard{}, err
	}
	return scanPatternKnowledgeCard(r.pool.QueryRow(ctx,
		upsertPatternKnowledgeCardSQL,
		card.PatternID,
		card.Locale,
		card.Status,
		card.Version,
		aliases,
		card.Summary,
		claims,
		rules,
		failures,
		chunks,
		card.CreatedFromRunID,
		card.Confidence,
		card.PatternContractVersion,
		card.KnowledgeCorpusHash,
		card.PromptVersion,
		card.Metadata,
		card.ValidatedAt,
		card.LastUsedAt,
	))
}

func (r *PostgresPatternKnowledgeRepository) ListPatternKnowledgeCards(ctx context.Context, query PatternKnowledgeCardQuery) ([]PatternKnowledgeCard, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	limit := normalizePatternKnowledgeLimit(query.Limit)
	rows, err := r.pool.Query(ctx, listPatternKnowledgeCardsSQL, patternKnowledgePatternIDs(query), query.Locale, patternKnowledgeStatuses(query), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PatternKnowledgeCard{}
	for rows.Next() {
		card, err := scanPatternKnowledgeCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, card)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PostgresPatternKnowledgeRepository) ready() error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("store: nil postgres pool")
	}
	return nil
}

type patternKnowledgeCardRow interface {
	Scan(dest ...any) error
}

func scanPatternKnowledgeCard(row patternKnowledgeCardRow) (PatternKnowledgeCard, error) {
	var card PatternKnowledgeCard
	var aliases, claims, rules, failures, chunks []byte
	if err := row.Scan(
		&card.PatternID,
		&card.Locale,
		&card.Status,
		&card.Version,
		&aliases,
		&card.Summary,
		&claims,
		&rules,
		&failures,
		&chunks,
		&card.CreatedFromRunID,
		&card.Confidence,
		&card.PatternContractVersion,
		&card.KnowledgeCorpusHash,
		&card.PromptVersion,
		&card.Metadata,
		&card.ValidatedAt,
		&card.LastUsedAt,
		&card.CreatedAt,
		&card.UpdatedAt,
	); err != nil {
		return PatternKnowledgeCard{}, err
	}
	_ = json.Unmarshal(aliases, &card.Aliases)
	_ = json.Unmarshal(claims, &card.Claims)
	_ = json.Unmarshal(rules, &card.ApplicabilityRules)
	_ = json.Unmarshal(failures, &card.FailureModes)
	_ = json.Unmarshal(chunks, &card.SourceChunkIDs)
	if len(card.Metadata) == 0 {
		card.Metadata = json.RawMessage(`{}`)
	}
	return card, nil
}
