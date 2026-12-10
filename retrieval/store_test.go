package retrieval

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWeaviateStoreEnsureSchemaCreatesWhenMissing(t *testing.T) {
	var sawCreate bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/schema/"+className:
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/schema":
			sawCreate = true
			w.WriteHeader(http.StatusOK)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	store, err := NewWeaviateStore(server.URL, server.Client())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := store.EnsureSchema(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !sawCreate {
		t.Fatal("expected schema creation request")
	}
}

func TestWeaviateStoreEnsureSchemaSkipsWhenPresent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			t.Fatal("should not attempt to create an already-existing schema")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	store, err := NewWeaviateStore(server.URL, server.Client())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := store.EnsureSchema(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWeaviateStoreIndex(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/objects" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		var body struct {
			Class      string `json:"class"`
			Properties struct {
				Content string `json:"content"`
			} `json:"properties"`
			Vector []float32 `json:"vector"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if body.Class != className || body.Properties.Content != "hello" || len(body.Vector) != 2 {
			t.Fatalf("unexpected request body: %+v", body)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	store, err := NewWeaviateStore(server.URL, server.Client())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	err = store.Index(context.Background(), IndexedMessage{Content: "hello", Vector: []float32{0.1, 0.2}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWeaviateStoreSearchSimilar(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/graphql" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"Get": map[string]interface{}{
					className: []map[string]interface{}{
						{
							"content":   "past message",
							"fromUser":  "alice",
							"toUser":    "bob",
							"timestamp": 123,
							"_additional": map[string]interface{}{
								"certainty": 0.9,
							},
						},
					},
				},
			},
		})
	}))
	defer server.Close()

	store, err := NewWeaviateStore(server.URL, server.Client())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	results, err := store.SearchSimilar(context.Background(), []float32{0.1, 0.2}, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 || results[0].Content != "past message" || results[0].Certainty != 0.9 {
		t.Fatalf("unexpected results: %+v", results)
	}
}

func TestWeaviateStoreSearchSimilarQueryError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"errors": []map[string]interface{}{{"message": "boom"}},
		})
	}))
	defer server.Close()

	store, err := NewWeaviateStore(server.URL, server.Client())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := store.SearchSimilar(context.Background(), []float32{0.1}, 10); err == nil {
		t.Fatal("expected error when weaviate reports a query error")
	}
}

func TestNewWeaviateStoreRejectsMalformedBaseURL(t *testing.T) {
	if _, err := NewWeaviateStore("ftp://example.com", nil); err == nil {
		t.Fatal("expected error for non-http(s) base URL")
	}
}
