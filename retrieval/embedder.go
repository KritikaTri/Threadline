package retrieval

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OllamaEmbedder generates embeddings via Ollama's native /api/embeddings
// endpoint. It is independent of llm.LLMProvider because Groq does not
// offer an embeddings API; embeddings always go through a local model.
type OllamaEmbedder struct {
	endpoint   string
	model      string
	httpClient *http.Client
}

var _ Embedder = (*OllamaEmbedder)(nil)

func NewOllamaEmbedder(baseURL, model string, httpClient *http.Client) (*OllamaEmbedder, error) {
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("OLLAMA_EMBED_MODEL is required")
	}
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("OLLAMA_EMBED_BASE_URL must be an HTTP(S) URL without credentials, query, or fragment")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &OllamaEmbedder{
		endpoint:   parsed.JoinPath("api", "embeddings").String(),
		model:      model,
		httpClient: httpClient,
	}, nil
}

func (embedder *OllamaEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("cannot embed empty text")
	}
	payload, err := json.Marshal(struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
	}{embedder.model, text})
	if err != nil {
		return nil, fmt.Errorf("encode embedding request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, embedder.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create embedding request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := embedder.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("connect to Ollama embeddings: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("Ollama embeddings request failed (HTTP %d); check the endpoint and installed model", response.StatusCode)
	}
	var result struct {
		Embedding []float32 `json:"embedding"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode Ollama embeddings response: %w", err)
	}
	if len(result.Embedding) == 0 {
		return nil, errors.New("Ollama returned an empty embedding")
	}
	return result.Embedding, nil
}
