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

// GeminiEmbedder generates embeddings via Google's Gemini embedContent REST
// endpoint. Unlike OllamaEmbedder, it is a hosted API and needs no locally
// running server to deploy.
type GeminiEmbedder struct {
	endpoint   string
	httpClient *http.Client
}

var _ Embedder = (*GeminiEmbedder)(nil)

func NewGeminiEmbedder(baseURL, apiKey, model string, httpClient *http.Client) (*GeminiEmbedder, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("GEMINI_API_KEY is required")
	}
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("GEMINI_EMBED_MODEL is required")
	}
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com"
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("GEMINI_EMBED_BASE_URL must be an HTTP(S) URL without credentials, query, or fragment")
	}
	endpoint := parsed.JoinPath("v1beta", "models", model+":embedContent")
	query := endpoint.Query()
	query.Set("key", apiKey)
	endpoint.RawQuery = query.Encode()
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &GeminiEmbedder{endpoint: endpoint.String(), httpClient: httpClient}, nil
}

type geminiEmbedPart struct {
	Text string `json:"text"`
}

type geminiEmbedContent struct {
	Parts []geminiEmbedPart `json:"parts"`
}

type geminiEmbedContentRequest struct {
	Content geminiEmbedContent `json:"content"`
}

func (embedder *GeminiEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("cannot embed empty text")
	}
	payload, err := json.Marshal(geminiEmbedContentRequest{Content: geminiEmbedContent{Parts: []geminiEmbedPart{{Text: text}}}})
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
		return nil, fmt.Errorf("connect to Gemini embeddings: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("Gemini embeddings request failed (HTTP %d); check the API key, model, and quota", response.StatusCode)
	}
	var result struct {
		Embedding struct {
			Values []float32 `json:"values"`
		} `json:"embedding"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode Gemini embeddings response: %w", err)
	}
	if len(result.Embedding.Values) == 0 {
		return nil, errors.New("Gemini returned an empty embedding")
	}
	return result.Embedding.Values, nil
}
