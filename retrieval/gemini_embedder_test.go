package retrieval

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGeminiEmbedderEmbed(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v1beta/models/text-embedding-004:embedContent" {
			test.Fatalf("unexpected path: %s", request.URL.Path)
		}
		if request.URL.Query().Get("key") != "test-key" {
			test.Fatalf("unexpected query: %s", request.URL.RawQuery)
		}
		var body geminiEmbedContentRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			test.Fatalf("decode request: %v", err)
		}
		if len(body.Content.Parts) != 1 || body.Content.Parts[0].Text != "hello" {
			test.Fatalf("unexpected request body: %+v", body)
		}
		json.NewEncoder(writer).Encode(map[string]interface{}{
			"embedding": map[string]interface{}{"values": []float32{0.1, 0.2, 0.3}},
		})
	}))
	defer server.Close()

	embedder, err := NewGeminiEmbedder(server.URL, "test-key", "text-embedding-004", server.Client())
	if err != nil {
		test.Fatalf("unexpected error: %v", err)
	}

	vector, err := embedder.Embed(context.Background(), "hello")
	if err != nil {
		test.Fatalf("unexpected error: %v", err)
	}
	if len(vector) != 3 {
		test.Fatalf("unexpected vector: %+v", vector)
	}
}

func TestGeminiEmbedderRejectsEmptyText(test *testing.T) {
	embedder, err := NewGeminiEmbedder("", "test-key", "text-embedding-004", nil)
	if err != nil {
		test.Fatalf("unexpected error: %v", err)
	}
	if _, err := embedder.Embed(context.Background(), "   "); err == nil {
		test.Fatal("expected error for empty text")
	}
}

func TestGeminiEmbedderRequiresAPIKeyAndModel(test *testing.T) {
	if _, err := NewGeminiEmbedder("", "", "text-embedding-004", nil); err == nil {
		test.Fatal("expected error for missing API key")
	}
	if _, err := NewGeminiEmbedder("", "test-key", "", nil); err == nil {
		test.Fatal("expected error for missing model")
	}
}

func TestGeminiEmbedderRejectsMalformedBaseURL(test *testing.T) {
	if _, err := NewGeminiEmbedder("ftp://example.com", "test-key", "model", nil); err == nil {
		test.Fatal("expected error for non-http(s) base URL")
	}
	if _, err := NewGeminiEmbedder("http://user:pass@example.com", "test-key", "model", nil); err == nil {
		test.Fatal("expected error for base URL with credentials")
	}
}

func TestGeminiEmbedderHTTPError(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	embedder, err := NewGeminiEmbedder(server.URL, "test-key", "text-embedding-004", server.Client())
	if err != nil {
		test.Fatalf("unexpected error: %v", err)
	}
	if _, err := embedder.Embed(context.Background(), "hello"); err == nil {
		test.Fatal("expected error for non-2xx response")
	} else if !strings.Contains(err.Error(), "500") {
		test.Fatalf("expected HTTP 500 in error, got %v", err)
	}
}

func TestGeminiEmbedderEmptyEmbedding(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		json.NewEncoder(writer).Encode(map[string]interface{}{"embedding": map[string]interface{}{"values": []float32{}}})
	}))
	defer server.Close()

	embedder, err := NewGeminiEmbedder(server.URL, "test-key", "text-embedding-004", server.Client())
	if err != nil {
		test.Fatalf("unexpected error: %v", err)
	}
	if _, err := embedder.Embed(context.Background(), "hello"); err == nil {
		test.Fatal("expected error for empty embedding")
	}
}
