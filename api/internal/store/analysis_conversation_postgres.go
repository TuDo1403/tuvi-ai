package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	createAnalysisConversationSQL = `
INSERT INTO analysis_conversations (id, user_id, chart_id, entity_addr, target, title, subtitle, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, user_id, chart_id, entity_addr, target, title, subtitle, status, created_at, updated_at`

	getAnalysisConversationSQL = `
SELECT id, user_id, chart_id, entity_addr, target, title, subtitle, status, created_at, updated_at
FROM analysis_conversations
WHERE id = $1`

	listAnalysisConversationsSQL = `
SELECT id, user_id, chart_id, entity_addr, target, title, subtitle, status, created_at, updated_at
FROM analysis_conversations
WHERE ($1 = '' OR user_id = $1)
  AND ($2 = '' OR chart_id = $2)
  AND ($3 = '' OR status = $3)
ORDER BY updated_at DESC, id
LIMIT $4`

	createAnalysisMessageSQL = `
WITH next AS (
    UPDATE analysis_conversations
    SET next_message_seq = next_message_seq + 1,
        updated_at = now()
    WHERE id = $2
    RETURNING next_message_seq - 1 AS seq
)
INSERT INTO analysis_messages (id, conversation_id, run_id, role, title, markdown, status, seq)
SELECT $1, $2, $3, $4, $5, $6, $7, next.seq FROM next
RETURNING id, conversation_id, run_id, role, title, markdown, status, seq, created_at, updated_at`

	updateAnalysisMessageSQL = `
UPDATE analysis_messages
SET run_id = CASE WHEN $2 = '' THEN run_id ELSE $2 END,
    title = CASE WHEN $3 = '' THEN title ELSE $3 END,
    markdown = $4,
    status = $5,
    updated_at = now()
WHERE id = $1
RETURNING id, conversation_id, run_id, role, title, markdown, status, seq, created_at, updated_at`

	listAnalysisMessagesSQL = `
SELECT id, conversation_id, run_id, role, title, markdown, status, seq, created_at, updated_at
FROM analysis_messages
WHERE conversation_id = $1
ORDER BY seq
LIMIT $2`
)

// PostgresAnalysisConversationRepository stores chat-style analysis threads.
type PostgresAnalysisConversationRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresAnalysisConversationRepository creates a pgx-backed conversation store.
func NewPostgresAnalysisConversationRepository(pool *pgxpool.Pool) *PostgresAnalysisConversationRepository {
	return &PostgresAnalysisConversationRepository{pool: pool}
}

func (r *PostgresAnalysisConversationRepository) CreateConversation(ctx context.Context, input AnalysisConversationInput) (AnalysisConversation, error) {
	if err := r.ready(); err != nil {
		return AnalysisConversation{}, err
	}
	normalized, err := normalizeAnalysisConversationInput(input)
	if err != nil {
		return AnalysisConversation{}, err
	}
	return scanAnalysisConversation(r.pool.QueryRow(ctx,
		createAnalysisConversationSQL,
		normalized.ID,
		normalized.UserID,
		normalized.ChartID,
		normalized.EntityAddr,
		normalized.Target,
		normalized.Title,
		normalized.Subtitle,
		normalized.Status,
	))
}

func (r *PostgresAnalysisConversationRepository) GetConversation(ctx context.Context, id string) (AnalysisConversation, bool, error) {
	if err := r.ready(); err != nil {
		return AnalysisConversation{}, false, err
	}
	conversation, err := scanAnalysisConversation(r.pool.QueryRow(ctx, getAnalysisConversationSQL, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return AnalysisConversation{}, false, nil
	}
	if err != nil {
		return AnalysisConversation{}, false, err
	}
	return conversation, true, nil
}

func (r *PostgresAnalysisConversationRepository) ListConversations(ctx context.Context, query AnalysisConversationsQuery) ([]AnalysisConversation, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	limit := query.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, listAnalysisConversationsSQL, query.UserID, query.ChartID, query.Status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AnalysisConversation{}
	for rows.Next() {
		conversation, err := scanAnalysisConversation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, conversation)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PostgresAnalysisConversationRepository) CreateMessage(ctx context.Context, input AnalysisMessageInput) (AnalysisMessage, error) {
	if err := r.ready(); err != nil {
		return AnalysisMessage{}, err
	}
	normalized, err := normalizeAnalysisMessageInput(input)
	if err != nil {
		return AnalysisMessage{}, err
	}
	return scanAnalysisMessage(r.pool.QueryRow(ctx,
		createAnalysisMessageSQL,
		normalized.ID,
		normalized.ConversationID,
		normalized.RunID,
		normalized.Role,
		normalized.Title,
		normalized.Markdown,
		normalized.Status,
	))
}

func (r *PostgresAnalysisConversationRepository) UpdateMessage(ctx context.Context, input AnalysisMessageUpdateInput) (AnalysisMessage, error) {
	if err := r.ready(); err != nil {
		return AnalysisMessage{}, err
	}
	normalized, err := normalizeAnalysisMessageUpdateInput(input)
	if err != nil {
		return AnalysisMessage{}, err
	}
	return scanAnalysisMessage(r.pool.QueryRow(ctx, updateAnalysisMessageSQL, normalized.ID, normalized.RunID, normalized.Title, normalized.Markdown, normalized.Status))
}

func (r *PostgresAnalysisConversationRepository) ListMessages(ctx context.Context, query AnalysisMessagesQuery) ([]AnalysisMessage, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	limit := query.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := r.pool.Query(ctx, listAnalysisMessagesSQL, query.ConversationID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AnalysisMessage{}
	for rows.Next() {
		message, err := scanAnalysisMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, message)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PostgresAnalysisConversationRepository) ready() error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("store: nil postgres pool")
	}
	return nil
}

type analysisConversationRow interface {
	Scan(dest ...any) error
}

func scanAnalysisConversation(row analysisConversationRow) (AnalysisConversation, error) {
	var conversation AnalysisConversation
	if err := row.Scan(
		&conversation.ID,
		&conversation.UserID,
		&conversation.ChartID,
		&conversation.EntityAddr,
		&conversation.Target,
		&conversation.Title,
		&conversation.Subtitle,
		&conversation.Status,
		&conversation.CreatedAt,
		&conversation.UpdatedAt,
	); err != nil {
		return AnalysisConversation{}, err
	}
	return conversation, nil
}

func scanAnalysisMessage(row analysisConversationRow) (AnalysisMessage, error) {
	var message AnalysisMessage
	if err := row.Scan(
		&message.ID,
		&message.ConversationID,
		&message.RunID,
		&message.Role,
		&message.Title,
		&message.Markdown,
		&message.Status,
		&message.Seq,
		&message.CreatedAt,
		&message.UpdatedAt,
	); err != nil {
		return AnalysisMessage{}, err
	}
	return message, nil
}
