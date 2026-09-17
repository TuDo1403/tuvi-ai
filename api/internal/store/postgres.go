package store

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

const (
	insertChartSQL = `
INSERT INTO charts (user_id, label, subject, convention, build_hash)
VALUES ($1, $2, $3, $4, decode($5, 'hex'))
ON CONFLICT (user_id, build_hash) DO NOTHING
RETURNING
    id::text AS repository_key,
    encode(build_hash, 'hex') AS id,
    user_id,
    label,
    subject,
    convention,
    encode(build_hash, 'hex') AS build_hash,
    created_at`

	getChartSQL = `
SELECT
    id::text AS repository_key,
    encode(build_hash, 'hex') AS id,
    user_id,
    label,
    subject,
    convention,
    encode(build_hash, 'hex') AS build_hash,
    created_at
FROM charts
WHERE build_hash = decode($1, 'hex')
ORDER BY created_at, id
LIMIT 1`

	getChartByUserHashSQL = `
SELECT
    id::text AS repository_key,
    encode(build_hash, 'hex') AS id,
    user_id,
    label,
    subject,
    convention,
    encode(build_hash, 'hex') AS build_hash,
    created_at
FROM charts
WHERE user_id = $1 AND build_hash = decode($2, 'hex')
LIMIT 1`

	listChartsSQL = `
SELECT
    id::text AS repository_key,
    encode(build_hash, 'hex') AS id,
    user_id,
    label,
    subject,
    convention,
    encode(build_hash, 'hex') AS build_hash,
    created_at
FROM charts
WHERE ($1 = '' OR user_id = $1)
  AND ($2::timestamptz IS NULL OR created_at > $2 OR (created_at = $2 AND id > $3::uuid))
ORDER BY created_at, id
LIMIT $4`

	deleteChartSQL = `DELETE FROM charts WHERE build_hash = decode($1, 'hex')`
)

// PostgresChartRepository stores chart inputs in Postgres through pgx.
type PostgresChartRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresChartRepository creates a pgx-backed chart repository.
func NewPostgresChartRepository(pool *pgxpool.Pool) *PostgresChartRepository {
	return &PostgresChartRepository{pool: pool}
}

// UpsertChart stores chart inputs and returns false when the same user/hash
// already exists.
func (r *PostgresChartRepository) UpsertChart(ctx context.Context, input ChartInput) (ChartRecord, bool, error) {
	if err := r.ready(); err != nil {
		return ChartRecord{}, false, err
	}
	buildHash, err := normalizeBuildHash(input.BuildHash)
	if err != nil {
		return ChartRecord{}, false, err
	}
	subjectJSON, conventionJSON, err := encodeStoredInput(input.Subject, input.Convention)
	if err != nil {
		return ChartRecord{}, false, err
	}

	record, err := scanChartRecord(r.pool.QueryRow(
		ctx,
		insertChartSQL,
		input.UserID,
		input.Label,
		subjectJSON,
		conventionJSON,
		buildHash,
	))
	if err == nil {
		return record, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return ChartRecord{}, false, err
	}

	record, err = scanChartRecord(r.pool.QueryRow(ctx, getChartByUserHashSQL, input.UserID, buildHash))
	if err != nil {
		return ChartRecord{}, false, err
	}
	return record, false, nil
}

// GetChart returns a stored record for a content-addressed id in a user scope.
func (r *PostgresChartRepository) GetChart(ctx context.Context, id, userID string) (ChartRecord, bool, error) {
	if err := r.ready(); err != nil {
		return ChartRecord{}, false, err
	}
	buildHash, err := normalizeBuildHash(id)
	if err != nil {
		return ChartRecord{}, false, err
	}
	var record ChartRecord
	if strings.TrimSpace(userID) != "" {
		record, err = scanChartRecord(r.pool.QueryRow(ctx, getChartByUserHashSQL, userID, buildHash))
	} else {
		record, err = scanChartRecord(r.pool.QueryRow(ctx, getChartSQL, buildHash))
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ChartRecord{}, false, nil
	}
	if err != nil {
		return ChartRecord{}, false, err
	}
	return record, true, nil
}

// ListCharts returns a page of stored chart inputs sorted by creation time, then repository key.
func (r *PostgresChartRepository) ListCharts(ctx context.Context, query ChartListQuery) (ChartListPage, error) {
	if err := r.ready(); err != nil {
		return ChartListPage{}, err
	}
	limit := normalizeChartListLimit(query.Limit)
	var afterCreatedAt any
	var afterRepositoryKey any
	if !query.AfterCreatedAt.IsZero() && strings.TrimSpace(query.AfterRepositoryKey) != "" {
		afterCreatedAt = query.AfterCreatedAt
		afterRepositoryKey = query.AfterRepositoryKey
	}
	rows, err := r.pool.Query(ctx, listChartsSQL, query.UserID, afterCreatedAt, afterRepositoryKey, limit+1)
	if err != nil {
		return ChartListPage{}, err
	}
	defer rows.Close()

	records := make([]ChartRecord, 0, limit+1)
	for rows.Next() {
		record, err := scanChartRecord(rows)
		if err != nil {
			return ChartListPage{}, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return ChartListPage{}, err
	}
	page := ChartListPage{Records: records}
	if len(records) > limit {
		next := records[limit-1]
		page.Records = records[:limit]
		page.NextCursor = &ChartListCursor{CreatedAt: next.CreatedAt, RepositoryKey: next.RepositoryKey}
	}
	return page, nil
}

// DeleteChart removes every stored record for a public content-addressed id.
func (r *PostgresChartRepository) DeleteChart(ctx context.Context, id string) (bool, error) {
	if err := r.ready(); err != nil {
		return false, err
	}
	buildHash, err := normalizeBuildHash(id)
	if err != nil {
		return false, err
	}
	tag, err := r.pool.Exec(ctx, deleteChartSQL, buildHash)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *PostgresChartRepository) ready() error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("store: nil postgres pool")
	}
	return nil
}

type chartRow interface {
	Scan(dest ...any) error
}

func scanChartRecord(row chartRow) (ChartRecord, error) {
	var record ChartRecord
	var subjectJSON []byte
	var conventionJSON []byte
	if err := row.Scan(
		&record.RepositoryKey,
		&record.ID,
		&record.UserID,
		&record.Label,
		&subjectJSON,
		&conventionJSON,
		&record.BuildHash,
		&record.CreatedAt,
	); err != nil {
		return ChartRecord{}, err
	}

	if err := json.Unmarshal(subjectJSON, &record.Subject); err != nil {
		return ChartRecord{}, fmt.Errorf("store: decode subject: %w", err)
	}
	convention, err := decodeConvention(conventionJSON)
	if err != nil {
		return ChartRecord{}, err
	}
	record.Convention = convention
	return record, nil
}

type storedConvention struct {
	ID canon.ConventionID `json:"id"`
}

func encodeStoredInput(subject chart.Subject, convention canon.ConventionID) ([]byte, []byte, error) {
	subjectJSON, err := json.Marshal(subject)
	if err != nil {
		return nil, nil, fmt.Errorf("store: encode subject: %w", err)
	}
	conventionJSON, err := json.Marshal(storedConvention{ID: convention})
	if err != nil {
		return nil, nil, fmt.Errorf("store: encode convention: %w", err)
	}
	return subjectJSON, conventionJSON, nil
}

func decodeConvention(raw []byte) (canon.ConventionID, error) {
	var payload storedConvention
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("store: decode convention: %w", err)
	}
	if payload.ID == "" {
		return "", fmt.Errorf("store: missing convention id")
	}
	return payload.ID, nil
}

func normalizeBuildHash(buildHash string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(buildHash))
	if normalized == "" {
		return "", fmt.Errorf("store: build_hash is required")
	}
	if _, err := hex.DecodeString(normalized); err != nil {
		return "", fmt.Errorf("store: build_hash must be hex: %w", err)
	}
	return normalized, nil
}

func normalizeChartListLimit(limit int) int {
	if limit <= 0 {
		return 100
	}
	if limit > 500 {
		return 500
	}
	return limit
}
