-- name: CreateAnalysisConversation :one
INSERT INTO analysis_conversations (id, user_id, chart_id, entity_addr, target, title, subtitle, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetAnalysisConversation :one
SELECT * FROM analysis_conversations WHERE id = $1;

-- name: ListAnalysisConversationsForChart :many
SELECT * FROM analysis_conversations
WHERE ($1 = '' OR user_id = $1)
  AND ($2 = '' OR chart_id = $2)
  AND ($3 = '' OR status = $3)
ORDER BY updated_at DESC, id
LIMIT $4;

-- name: CreateAnalysisMessage :one
WITH next AS (
    UPDATE analysis_conversations
    SET next_message_seq = next_message_seq + 1,
        updated_at = now()
    WHERE id = $2
    RETURNING next_message_seq - 1 AS seq
)
INSERT INTO analysis_messages (id, conversation_id, run_id, role, title, markdown, status, seq)
SELECT $1, $2, $3, $4, $5, $6, $7, next.seq FROM next
RETURNING *;

-- name: UpdateAnalysisMessage :one
UPDATE analysis_messages
SET run_id = CASE WHEN $2 = '' THEN run_id ELSE $2 END,
    title = CASE WHEN $3 = '' THEN title ELSE $3 END,
    markdown = $4,
    status = $5,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListAnalysisMessages :many
SELECT * FROM analysis_messages
WHERE conversation_id = $1
ORDER BY seq
LIMIT $2;
