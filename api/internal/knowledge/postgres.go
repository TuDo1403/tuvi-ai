package knowledge

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresIndex struct {
	pool     *pgxpool.Pool
	embedder Embedder
}

func NewPostgresIndex(pool *pgxpool.Pool, embedder Embedder) *PostgresIndex {
	if embedder == nil {
		embedder = LocalEmbedder{}
	}
	return &PostgresIndex{pool: pool, embedder: embedder}
}

func (p *PostgresIndex) Search(ctx context.Context, query string, limit int) ([]Result, error) {
	query = strings.TrimSpace(query)
	if query == "" || p == nil || p.pool == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 5
	}
	vectors, err := p.embedder.Embed(ctx, []string{query})
	if err != nil {
		return nil, err
	}
	rows, err := p.pool.Query(ctx, `
SELECT
    source_path,
    heading,
    content,
    metadata,
    1 - (embedding <=> $1::vector) AS score
FROM knowledge_chunks
WHERE embedding_model = $2
ORDER BY embedding <=> $1::vector
LIMIT $3`, vectorLiteral(vectors[0]), p.embedder.Model(), limit)
	if err != nil {
		return nil, fmt.Errorf("knowledge: vector search: %w", err)
	}
	defer rows.Close()

	var results []Result
	for rows.Next() {
		var source, heading, content string
		var metadataJSON []byte
		var score float64
		if err := rows.Scan(&source, &heading, &content, &metadataJSON, &score); err != nil {
			return nil, err
		}
		metadata := map[string]any{}
		_ = json.Unmarshal(metadataJSON, &metadata)
		results = append(results, Result{
			Source:   source,
			Title:    heading,
			Snippet:  Snippet(content),
			Score:    score,
			Metadata: metadata,
		})
	}
	return results, rows.Err()
}

func (p *PostgresIndex) IndexDirectory(ctx context.Context, root string) (int, error) {
	if p == nil || p.pool == nil {
		return 0, fmt.Errorf("knowledge: nil postgres pool")
	}
	docs, err := LoadDirectory(root)
	if err != nil {
		return 0, err
	}
	indexed := 0
	for _, doc := range docs {
		n, err := p.indexDocument(ctx, doc)
		if err != nil {
			return indexed, err
		}
		indexed += n
	}
	return indexed, nil
}

func (p *PostgresIndex) indexDocument(ctx context.Context, doc Document) (int, error) {
	chunks := ChunksForDocument(doc)
	inputs := make([]string, len(chunks))
	for i, chunk := range chunks {
		inputs[i] = chunkText(doc, chunk)
	}
	embeddings, err := p.embedder.Embed(ctx, inputs)
	if err != nil {
		return 0, err
	}

	metadata, err := json.Marshal(doc.Metadata)
	if err != nil {
		return 0, err
	}

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var documentID string
	if err := tx.QueryRow(ctx, `
INSERT INTO knowledge_documents (source_path, source_hash, title, kind, metadata, content, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, now())
ON CONFLICT (source_path) DO UPDATE SET
    source_hash = EXCLUDED.source_hash,
    title = EXCLUDED.title,
    kind = EXCLUDED.kind,
    metadata = EXCLUDED.metadata,
    content = EXCLUDED.content,
    updated_at = now()
RETURNING id::text`, doc.SourcePath, doc.SourceHash, doc.Title, doc.Kind, metadata, doc.Content).Scan(&documentID); err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM knowledge_chunks WHERE document_id = $1 AND embedding_model = $2`, documentID, p.embedder.Model()); err != nil {
		return 0, err
	}
	for i, chunk := range chunks {
		chunkMetadata, err := json.Marshal(chunk.Metadata)
		if err != nil {
			return 0, err
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO knowledge_chunks (
    document_id, source_path, chunk_index, heading, content, token_count,
    metadata, embedding_model, embedding, content_hash
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::vector, $10)`,
			documentID,
			chunk.SourcePath,
			chunk.ChunkIndex,
			chunk.Heading,
			chunk.Content,
			chunk.TokenCount,
			chunkMetadata,
			p.embedder.Model(),
			vectorLiteral(embeddings[i]),
			chunk.ContentHash,
		); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(chunks), nil
}

func vectorLiteral(values []float32) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, value := range values {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(value), 'g', -1, 32))
	}
	b.WriteByte(']')
	return b.String()
}

var _ Searcher = (*PostgresIndex)(nil)
