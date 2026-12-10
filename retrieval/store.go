package retrieval

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// className is the Weaviate class used to store chat message vectors.
const className = "ChatMessage"

// WeaviateStore talks to Weaviate's REST/GraphQL API directly, matching
// this repo's existing preference (see llm.OllamaProvider) for plain HTTP
// over a generated SDK.
type WeaviateStore struct {
	baseURL    string
	httpClient *http.Client
}

var _ Store = (*WeaviateStore)(nil)

func NewWeaviateStore(baseURL string, httpClient *http.Client) (*WeaviateStore, error) {
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8080"
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("WEAVIATE_BASE_URL must be an HTTP(S) URL without credentials, query, or fragment")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &WeaviateStore{baseURL: strings.TrimRight(parsed.String(), "/"), httpClient: httpClient}, nil
}

// EnsureSchema creates the ChatMessage class if it does not already exist.
// Vectors are supplied by the caller (vectorizer "none"); Weaviate does not
// generate them itself.
func (store *WeaviateStore) EnsureSchema(ctx context.Context) error {
	checkRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, store.baseURL+"/v1/schema/"+className, nil)
	if err != nil {
		return fmt.Errorf("create weaviate schema check request: %w", err)
	}
	checkResponse, err := store.httpClient.Do(checkRequest)
	if err != nil {
		return fmt.Errorf("connect to weaviate: %w", err)
	}
	defer checkResponse.Body.Close()
	if checkResponse.StatusCode == http.StatusOK {
		return nil
	}
	if checkResponse.StatusCode != http.StatusNotFound {
		return fmt.Errorf("unexpected weaviate schema check status: HTTP %d", checkResponse.StatusCode)
	}

	payload, err := json.Marshal(map[string]interface{}{
		"class":      className,
		"vectorizer": "none",
		"properties": []map[string]interface{}{
			{"name": "content", "dataType": []string{"text"}},
			{"name": "fromUser", "dataType": []string{"text"}},
			{"name": "toUser", "dataType": []string{"text"}},
			{"name": "timestamp", "dataType": []string{"int"}},
			{"name": "chatId", "dataType": []string{"int"}},
		},
	})
	if err != nil {
		return fmt.Errorf("encode weaviate schema: %w", err)
	}
	createRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, store.baseURL+"/v1/schema", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create weaviate schema request: %w", err)
	}
	createRequest.Header.Set("Content-Type", "application/json")
	createResponse, err := store.httpClient.Do(createRequest)
	if err != nil {
		return fmt.Errorf("connect to weaviate: %w", err)
	}
	defer createResponse.Body.Close()
	if createResponse.StatusCode < 200 || createResponse.StatusCode >= 300 {
		return fmt.Errorf("create weaviate schema failed: HTTP %d", createResponse.StatusCode)
	}
	return nil
}

func (store *WeaviateStore) Index(ctx context.Context, message IndexedMessage) error {
	payload, err := json.Marshal(map[string]interface{}{
		"class": className,
		"properties": map[string]interface{}{
			"content":   message.Content,
			"fromUser":  message.From,
			"toUser":    message.To,
			"timestamp": message.Timestamp,
			"chatId":    message.ChatID,
		},
		"vector": message.Vector,
	})
	if err != nil {
		return fmt.Errorf("encode weaviate object: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, store.baseURL+"/v1/objects", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create weaviate index request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := store.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("connect to weaviate: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("index message in weaviate failed: HTTP %d", response.StatusCode)
	}
	return nil
}

func (store *WeaviateStore) SearchSimilar(ctx context.Context, vector []float32, limit int) ([]SimilarMessage, error) {
	vectorJSON, err := json.Marshal(vector)
	if err != nil {
		return nil, fmt.Errorf("encode query vector: %w", err)
	}
	queryText := fmt.Sprintf(
		`{ Get { %s(nearVector: {vector: %s} limit: %d) { content fromUser toUser timestamp _additional { certainty } } } }`,
		className, string(vectorJSON), limit,
	)
	payload, err := json.Marshal(map[string]string{"query": queryText})
	if err != nil {
		return nil, fmt.Errorf("encode graphql request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, store.baseURL+"/v1/graphql", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create weaviate search request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := store.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("connect to weaviate: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("weaviate search failed: HTTP %d", response.StatusCode)
	}

	var parsed struct {
		Data struct {
			Get map[string][]struct {
				Content    string `json:"content"`
				FromUser   string `json:"fromUser"`
				ToUser     string `json:"toUser"`
				Timestamp  int64  `json:"timestamp"`
				Additional struct {
					Certainty float64 `json:"certainty"`
				} `json:"_additional"`
			} `json:"Get"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(response.Body).Decode(&parsed); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("weaviate returned an empty response")
		}
		return nil, fmt.Errorf("decode weaviate response: %w", err)
	}
	if len(parsed.Errors) > 0 {
		return nil, errors.New("weaviate reported a query error")
	}

	rows := parsed.Data.Get[className]
	results := make([]SimilarMessage, 0, len(rows))
	for _, row := range rows {
		results = append(results, SimilarMessage{
			Content:   row.Content,
			From:      row.FromUser,
			To:        row.ToUser,
			Timestamp: row.Timestamp,
			Certainty: row.Additional.Certainty,
		})
	}
	return results, nil
}
