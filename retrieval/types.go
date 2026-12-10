// Package retrieval builds LLM prompt context for ai-responder: it embeds
// an incoming message, retrieves similar past messages from Weaviate,
// reranks them by keyword overlap, combines them with recent conversation
// history from Postgres, and trims the result to a token budget.
package retrieval

import "context"

// Embedder turns text into a vector for similarity search.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// IndexedMessage is a chat message stored in the vector store.
type IndexedMessage struct {
	ChatID    uint
	From      string
	To        string
	Content   string
	Timestamp int64
	Vector    []float32
}

// SimilarMessage is a chat message returned by a similarity search.
type SimilarMessage struct {
	Content   string
	From      string
	To        string
	Timestamp int64
	Certainty float64
}

// Store is the vector store used for retrieval and ingestion.
type Store interface {
	EnsureSchema(ctx context.Context) error
	Index(ctx context.Context, message IndexedMessage) error
	SearchSimilar(ctx context.Context, vector []float32, limit int) ([]SimilarMessage, error)
}
