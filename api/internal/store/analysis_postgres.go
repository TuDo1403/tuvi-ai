package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tuvi/internal/core/project"
)

const (
	upsertAnalysisContentSQL = `
INSERT INTO analysis_content (
    signature,
    entity_addr,
    scope,
    locale,
    model,
    title,
    markdown,
    refs,
    trace,
    status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (signature) DO UPDATE SET
    entity_addr = EXCLUDED.entity_addr,
    scope = EXCLUDED.scope,
    locale = EXCLUDED.locale,
    model = EXCLUDED.model,
    title = EXCLUDED.title,
    markdown = EXCLUDED.markdown,
    refs = EXCLUDED.refs,
    trace = EXCLUDED.trace,
    status = EXCLUDED.status,
    updated_at = now()
RETURNING
    signature,
    entity_addr,
    scope,
    locale,
    model,
    title,
    markdown,
    refs,
    trace,
    status,
    created_at,
    updated_at`

	upsertChartAnalysisSQL = `
INSERT INTO chart_analysis (
    chart_id,
    entity_addr,
    scope,
    year,
    month,
    day,
    hour,
    signature
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (chart_id, entity_addr, scope, year, month, day, hour) DO UPDATE SET
    signature = EXCLUDED.signature,
    updated_at = now()`

	getAnalysisBySignatureSQL = `
SELECT
    c.signature,
    COALESCE(ca.chart_id, '') AS chart_id,
    c.entity_addr,
    c.scope,
    COALESCE(ca.year, 0) AS year,
    COALESCE(ca.month, 0) AS month,
    COALESCE(ca.day, 0) AS day,
    COALESCE(ca.hour, 0) AS hour,
    c.locale,
    c.model,
    c.title,
    c.markdown,
    c.refs,
    c.trace,
    c.status,
    c.created_at,
    c.updated_at
FROM analysis_content c
LEFT JOIN chart_analysis ca ON ca.signature = c.signature
WHERE c.signature = $1
ORDER BY ca.updated_at DESC NULLS LAST
LIMIT 1`

	getAnalysisForChartSQL = `
SELECT
    c.signature,
    ca.chart_id,
    c.entity_addr,
    c.scope,
    ca.year,
    ca.month,
    ca.day,
    ca.hour,
    c.locale,
    c.model,
    c.title,
    c.markdown,
    c.refs,
    c.trace,
    c.status,
    c.created_at,
    c.updated_at
FROM chart_analysis ca
JOIN analysis_content c ON c.signature = ca.signature
WHERE ca.chart_id = $1
  AND ($2 = '' OR ca.entity_addr = $2)
  AND ($3 = '' OR ca.scope = $3)
  AND ($4 = 0 OR ca.year = $4)
  AND ($5 = 0 OR ca.month = $5)
  AND ($6 = 0 OR ca.day = $6)
  AND ($7 = 0 OR ca.hour = $7)
  AND ($8 = '' OR c.status = $8)
ORDER BY ca.entity_addr, ca.scope, c.signature`
)

// PostgresAnalysisRepository stores analysis sections in Postgres through pgx.
type PostgresAnalysisRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresAnalysisRepository creates a pgx-backed analysis repository.
func NewPostgresAnalysisRepository(pool *pgxpool.Pool) *PostgresAnalysisRepository {
	return &PostgresAnalysisRepository{pool: pool}
}

// UpsertAnalysis stores reusable content and links it to one chart/time/entity key.
func (r *PostgresAnalysisRepository) UpsertAnalysis(ctx context.Context, input AnalysisInput) (AnalysisSection, error) {
	if err := r.ready(); err != nil {
		return AnalysisSection{}, err
	}
	normalized, err := normalizeAnalysisInput(input)
	if err != nil {
		return AnalysisSection{}, err
	}
	refsJSON, err := json.Marshal(normalized.Refs)
	if err != nil {
		return AnalysisSection{}, fmt.Errorf("store: encode analysis refs: %w", err)
	}
	content, err := scanAnalysisContent(r.pool.QueryRow(ctx,
		upsertAnalysisContentSQL,
		normalized.Signature,
		normalized.EntityAddr,
		normalized.Scope,
		normalized.Locale,
		normalized.Model,
		normalized.Title,
		normalized.Markdown,
		refsJSON,
		normalized.Trace,
		normalized.Status,
	))
	if err != nil {
		return AnalysisSection{}, err
	}
	if _, err := r.pool.Exec(ctx,
		upsertChartAnalysisSQL,
		normalized.ChartID,
		normalized.EntityAddr,
		normalized.Scope,
		int(normalized.Time.Year),
		int(normalized.Time.Month),
		int(normalized.Time.Day),
		int(normalized.Time.Hour),
		normalized.Signature,
	); err != nil {
		return AnalysisSection{}, err
	}
	content.ChartID = normalized.ChartID
	content.Time = normalized.Time
	return content, nil
}

// GetAnalysis returns matching sections for a chart.
func (r *PostgresAnalysisRepository) GetAnalysis(ctx context.Context, query AnalysisQuery) ([]AnalysisSection, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx,
		getAnalysisForChartSQL,
		query.ChartID,
		query.EntityAddr,
		query.Scope,
		int(query.Time.Year),
		int(query.Time.Month),
		int(query.Time.Day),
		int(query.Time.Hour),
		query.Status,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []AnalysisSection{}
	for rows.Next() {
		section, err := scanAnalysisSection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, section)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// GetAnalysisBySignature returns one content-addressed section.
func (r *PostgresAnalysisRepository) GetAnalysisBySignature(ctx context.Context, signature string) (AnalysisSection, bool, error) {
	if err := r.ready(); err != nil {
		return AnalysisSection{}, false, err
	}
	section, err := scanAnalysisSection(r.pool.QueryRow(ctx, getAnalysisBySignatureSQL, signature))
	if errors.Is(err, pgx.ErrNoRows) {
		return AnalysisSection{}, false, nil
	}
	if err != nil {
		return AnalysisSection{}, false, err
	}
	return section, true, nil
}

func (r *PostgresAnalysisRepository) ready() error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("store: nil postgres pool")
	}
	return nil
}

type analysisContentRow interface {
	Scan(dest ...any) error
}

func scanAnalysisContent(row analysisContentRow) (AnalysisSection, error) {
	var section AnalysisSection
	var refsJSON []byte
	if err := row.Scan(
		&section.Signature,
		&section.EntityAddr,
		&section.Scope,
		&section.Locale,
		&section.Model,
		&section.Title,
		&section.Markdown,
		&refsJSON,
		&section.Trace,
		&section.Status,
		&section.CreatedAt,
		&section.UpdatedAt,
	); err != nil {
		return AnalysisSection{}, err
	}
	if err := json.Unmarshal(refsJSON, &section.Refs); err != nil {
		return AnalysisSection{}, fmt.Errorf("store: decode analysis refs: %w", err)
	}
	return section, nil
}

func scanAnalysisSection(row analysisContentRow) (AnalysisSection, error) {
	var section AnalysisSection
	var refsJSON []byte
	var year, month, day, hour int
	if err := row.Scan(
		&section.Signature,
		&section.ChartID,
		&section.EntityAddr,
		&section.Scope,
		&year,
		&month,
		&day,
		&hour,
		&section.Locale,
		&section.Model,
		&section.Title,
		&section.Markdown,
		&refsJSON,
		&section.Trace,
		&section.Status,
		&section.CreatedAt,
		&section.UpdatedAt,
	); err != nil {
		return AnalysisSection{}, err
	}
	if err := json.Unmarshal(refsJSON, &section.Refs); err != nil {
		return AnalysisSection{}, fmt.Errorf("store: decode analysis refs: %w", err)
	}
	section.Time = project.TimeCoord{Year: year, Month: uint8(month), Day: uint8(day), Hour: uint8(hour)}
	return section, nil
}
