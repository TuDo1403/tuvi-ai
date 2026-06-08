package knowledge

import (
	"context"
	"math"
	"strings"
)

type memoryChunk struct {
	doc       Document
	chunk     Chunk
	embedding []float32
	norm      float64
}

// MemoryIndex is a vector searcher backed by in-memory embeddings.
type MemoryIndex struct {
	chunks []memoryChunk
}

func NewMemoryIndex(ctx context.Context, docs []Document, embedder Embedder) (*MemoryIndex, error) {
	if embedder == nil {
		embedder = LocalEmbedder{}
	}
	var chunks []memoryChunk
	for _, doc := range docs {
		docChunks := ChunksForDocument(doc)
		inputs := make([]string, len(docChunks))
		for i, chunk := range docChunks {
			inputs[i] = chunkText(doc, chunk)
		}
		embeddings, err := embedder.Embed(ctx, inputs)
		if err != nil {
			return nil, err
		}
		for i, chunk := range docChunks {
			chunks = append(chunks, memoryChunk{
				doc:       doc,
				chunk:     chunk,
				embedding: embeddings[i],
				norm:      embeddingNorm(embeddings[i]),
			})
		}
	}
	return &MemoryIndex{chunks: chunks}, nil
}

func NewDirectoryMemoryIndex(ctx context.Context, root string, embedder Embedder) (*MemoryIndex, error) {
	docs, err := LoadDirectory(root)
	if err != nil {
		return nil, err
	}
	return NewMemoryIndex(ctx, docs, embedder)
}

func (m *MemoryIndex) Search(ctx context.Context, query string, limit int) ([]Result, error) {
	query = strings.TrimSpace(query)
	if query == "" || m == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 5
	}
	embedder := LocalEmbedder{}
	embeddings, err := embedder.Embed(ctx, []string{query})
	if err != nil {
		return nil, err
	}
	queryVec := embeddings[0]
	queryNorm := embeddingNorm(queryVec)
	top := make([]scoredChunk, 0, limit)
	for _, chunk := range m.chunks {
		score := cosineWithNorm(queryVec, queryNorm, chunk.embedding, chunk.norm)
		if score <= 0 {
			continue
		}
		top = insertTopChunk(top, scoredChunk{chunk: chunk, score: score}, limit)
	}
	results := make([]Result, 0, len(top))
	for _, item := range top {
		results = append(results, Result{
			Source:   item.chunk.doc.SourcePath,
			Title:    item.chunk.doc.Title,
			Snippet:  Snippet(item.chunk.chunk.Content),
			Score:    item.score,
			Metadata: item.chunk.chunk.Metadata,
		})
	}
	return results, nil
}

type scoredChunk struct {
	chunk memoryChunk
	score float64
}

func insertTopChunk(top []scoredChunk, item scoredChunk, limit int) []scoredChunk {
	pos := len(top)
	for i := range top {
		if betterChunk(item, top[i]) {
			pos = i
			break
		}
	}
	if pos >= limit {
		return top
	}
	top = append(top, scoredChunk{})
	copy(top[pos+1:], top[pos:])
	top[pos] = item
	if len(top) > limit {
		top = top[:limit]
	}
	return top
}

func betterChunk(a, b scoredChunk) bool {
	if a.score == b.score {
		return a.chunk.doc.SourcePath < b.chunk.doc.SourcePath
	}
	return a.score > b.score
}

func embeddingNorm(values []float32) float64 {
	var normSq float64
	for _, value := range values {
		v := float64(value)
		normSq += v * v
	}
	return math.Sqrt(normSq)
}

func cosineWithNorm(a []float32, aNorm float64, b []float32, bNorm float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	if aNorm == 0 || bNorm == 0 {
		return 0
	}
	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	return dot / (aNorm * bNorm)
}
