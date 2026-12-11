package retrieval

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
)

const (
	DefaultTokenBudget  = 2000
	DefaultHistoryLimit = 6
)

// NewRetrieverFromEnv builds a Retriever from environment variables; there
// is no default/fallback for required settings, matching llm.NewProviderFromEnv.
//
//	GEMINI_API_KEY          required
//	GEMINI_EMBED_MODEL      required; e.g. text-embedding-004
//	GEMINI_EMBED_BASE_URL   optional; defaults to https://generativelanguage.googleapis.com
//	WEAVIATE_BASE_URL       optional; defaults to http://127.0.0.1:8080
//	AI_RESPONDER_HISTORY_LIMIT  optional positive integer; defaults to 6
//	AI_RESPONDER_TOKEN_BUDGET   optional positive integer; defaults to 2000
func NewRetrieverFromEnv(httpClient *http.Client) (*Retriever, error) {
	embedder, err := NewGeminiEmbedder(os.Getenv("GEMINI_EMBED_BASE_URL"), os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_EMBED_MODEL"), httpClient)
	if err != nil {
		return nil, err
	}
	store, err := NewWeaviateStore(os.Getenv("WEAVIATE_BASE_URL"), httpClient)
	if err != nil {
		return nil, err
	}
	historyLimit, err := positiveIntEnv("AI_RESPONDER_HISTORY_LIMIT", DefaultHistoryLimit)
	if err != nil {
		return nil, err
	}
	tokenBudget, err := positiveIntEnv("AI_RESPONDER_TOKEN_BUDGET", DefaultTokenBudget)
	if err != nil {
		return nil, err
	}
	return NewRetriever(embedder, store, historyLimit, tokenBudget), nil
}

func positiveIntEnv(name string, fallback int) (int, error) {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return value, nil
}
