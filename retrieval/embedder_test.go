package retrieval

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOllamaEmbedderEmbed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embeddings" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		var body struct {
			Model  string `json:"model"`
			Prompt string `json:"prompt"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if body.Model != "nomic-embed-text" || body.Prompt != "hello" {
			t.Fatalf("unexpected request body: %+v", body)
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"embedding": []float32{0.1, 0.2, 0.3}})
	}))
	defer server.Close()

	embedder, err := NewOllamaEmbedder(server.URL, "nomic-embed-text", server.Client())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	vector, err := embedder.Embed(context.Background(), "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vector) != 3 {
		t.Fatalf("unexpected vector: %+v", vector)
	}
}

func TestOllamaEmbedderRejectsEmptyText(t *testing.T) {
	embedder, err := NewOllamaEmbedder("", "nomic-embed-text", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := embedder.Embed(context.Background(), "   "); err == nil {
		t.Fatal("expected error for empty text")
	}
}

func TestOllamaEmbedderRequiresModel(t *testing.T) {
	if _, err := NewOllamaEmbedder("", "", nil); err == nil {
		t.Fatal("expected error for missing model")
	}
}

func TestOllamaEmbedderRejectsMalformedBaseURL(t *testing.T) {
	if _, err := NewOllamaEmbedder("ftp://example.com", "model", nil); err == nil {
		t.Fatal("expected error for non-http(s) base URL")
	}
	if _, err := NewOllamaEmbedder("http://user:pass@example.com", "model", nil); err == nil {
		t.Fatal("expected error for base URL with credentials")
	}
}

func TestOllamaEmbedderHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	embedder, err := NewOllamaEmbedder(server.URL, "nomic-embed-text", server.Client())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := embedder.Embed(context.Background(), "hello"); err == nil {
		t.Fatal("expected error for non-2xx response")
	}
}
