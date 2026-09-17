package knowledge

import "context"

const (
	LocalEmbeddingModel = "tuvi-local-hash-v1"
	VectorDimensions    = 384
)

// Result is one semantic knowledge hit.
type Result struct {
	Source   string         `json:"source"`
	Title    string         `json:"title,omitempty"`
	Snippet  string         `json:"snippet"`
	Score    float64        `json:"score,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// Searcher retrieves semantically relevant knowledge chunks.
type Searcher interface {
	Search(ctx context.Context, query string, limit int) ([]Result, error)
}

// Embedder turns query or chunk text into fixed-width vectors.
type Embedder interface {
	Model() string
	Embed(ctx context.Context, inputs []string) ([][]float32, error)
}

// Document is a normalized source file.
type Document struct {
	SourcePath string
	SourceHash string
	Title      string
	Kind       string
	Metadata   map[string]any
	Content    string
}

// Chunk is an indexed document section.
type Chunk struct {
	SourcePath  string
	ChunkIndex  int
	Heading     string
	Content     string
	TokenCount  int
	Metadata    map[string]any
	ContentHash string
}
