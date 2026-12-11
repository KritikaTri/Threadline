package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestGeminiStreamsBeforeCompletion(test *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/v1beta/models/test-model:streamGenerateContent" {
			test.Errorf("unexpected request: %s %s", request.Method, request.URL.Path)
		}
		if request.URL.Query().Get("key") != "test-key" || request.URL.Query().Get("alt") != "sse" {
			test.Errorf("unexpected query: %s", request.URL.RawQuery)
		}
		var payload struct {
			Contents []geminiContent `json:"contents"`
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			test.Error(err)
		}
		if len(payload.Contents) != 1 || payload.Contents[0].Role != "user" || payload.Contents[0].Parts[0].Text != "Hello" {
			test.Errorf("unexpected request body: %+v", payload)
		}
		if request.Header.Get("Content-Type") != "application/json" {
			test.Error("unexpected request headers")
		}
		writer.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(writer, "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"Hello\"}]}}]}\n\n")
		writer.(http.Flusher).Flush()
		select {
		case <-release:
			fmt.Fprintf(writer, "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\" world\"}]},\"finishReason\":\"STOP\"}]}\n\n")
		case <-request.Context().Done():
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	failures := make(chan error, 1)
	provider, err := NewGeminiProvider(server.URL, "test-key", "test-model", Options{OnStreamError: func(err error) { failures <- err }})
	if err != nil {
		test.Fatal(err)
	}
	chunks, err := provider.StreamCompletion(ctx, []Message{{Role: "user", Content: "Hello"}})
	if err != nil {
		test.Fatal(err)
	}
	select {
	case chunk := <-chunks:
		if chunk != "Hello" {
			test.Fatalf("first chunk = %q", chunk)
		}
	case <-ctx.Done():
		test.Fatal("first chunk was buffered until completion")
	}
	close(release)
	if text := collectChunks(chunks); text != " world" {
		test.Fatalf("remaining chunks = %q", text)
	}
	select {
	case err := <-failures:
		test.Fatalf("unexpected stream failure: %v", err)
	default:
	}
}

func TestGeminiStreamFailures(test *testing.T) {
	for _, scenario := range []struct {
		name string
		body string
	}{
		{"malformed JSON", "data: garbage\n\n"},
		{"empty candidates", "data: {}\n\n"},
	} {
		test.Run(scenario.name, func(test *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				fmt.Fprint(writer, scenario.body)
			}))
			defer server.Close()
			failures := make(chan error, 2)
			provider, err := NewGeminiProvider(server.URL, "test-key", "test-model", Options{OnStreamError: func(err error) { failures <- err }})
			if err != nil {
				test.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			chunks, err := provider.StreamCompletion(ctx, []Message{{Role: "user", Content: "Hello"}})
			if err != nil {
				test.Fatal(err)
			}
			collectChunks(chunks)
			if len(failures) != 1 {
				test.Fatalf("got %d callbacks; want exactly one before channel closure", len(failures))
			}
		})
	}
}

func TestGeminiHTTPError(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusNotFound)
		fmt.Fprint(writer, `{"error":"private provider details"}`)
	}))
	defer server.Close()
	provider, err := NewGeminiProvider(server.URL, "test-key", "missing-model", Options{})
	if err != nil {
		test.Fatal(err)
	}
	chunks, err := provider.StreamCompletion(context.Background(), []Message{{Role: "user", Content: "Hello"}})
	if chunks != nil || err == nil || !strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "private") {
		test.Fatalf("expected sanitized synchronous HTTP error, got %v, %v", chunks, err)
	}
}

func TestGeminiCancellation(test *testing.T) {
	for _, consume := range []bool{false, true} {
		test.Run(fmt.Sprintf("consume=%v", consume), func(test *testing.T) {
			disconnected := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				fmt.Fprintf(writer, "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"first\"}]}}]}\n\n")
				writer.(http.Flusher).Flush()
				<-request.Context().Done()
				close(disconnected)
			}))
			defer server.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			failures := make(chan error, 1)
			provider, err := NewGeminiProvider(server.URL, "test-key", "test-model", Options{OnStreamError: func(err error) { failures <- err }})
			if err != nil {
				test.Fatal(err)
			}
			chunks, err := provider.StreamCompletion(ctx, []Message{{Role: "user", Content: "Hello"}})
			if err != nil {
				test.Fatal(err)
			}
			if consume {
				select {
				case <-chunks:
				case <-time.After(3 * time.Second):
					test.Fatal("no first chunk")
				}
			}
			cancel()
			select {
			case err := <-failures:
				if !errors.Is(err, context.Canceled) {
					test.Fatalf("expected cancellation, got %v", err)
				}
			case <-time.After(3 * time.Second):
				test.Fatal("stream did not cancel")
			}
			collectChunks(chunks)
			select {
			case <-disconnected:
			case <-time.After(3 * time.Second):
				test.Fatal("HTTP request not canceled")
			}
		})
	}
}

func collectChunks(chunks <-chan string) string {
	var result strings.Builder
	for chunk := range chunks {
		result.WriteString(chunk)
	}
	return result.String()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (transport roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func groqTestOptions(test *testing.T, server *httptest.Server, onError func(error)) Options {
	test.Helper()
	target, err := url.Parse(server.URL)
	if err != nil {
		test.Fatal(err)
	}
	transport := server.Client().Transport
	return Options{
		OnStreamError: onError,
		HTTPClient: &http.Client{Timeout: 3 * time.Second, Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			if request.URL.Scheme != "https" || request.URL.Host != "api.groq.com" || request.URL.Path != "/openai/v1/chat/completions" {
				test.Errorf("unexpected Groq endpoint: %s", request.URL)
			}
			forward := request.Clone(request.Context())
			forward.URL.Scheme = target.Scheme
			forward.URL.Host = target.Host
			return transport.RoundTrip(forward)
		})},
	}
}

func TestGroqStreamsBeforeCompletion(test *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.Header.Get("Authorization") != "Bearer test-key" {
			test.Error("expected POST with bearer authentication")
		}
		var payload struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
			Stream   bool      `json:"stream"`
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			test.Error(err)
		}
		if payload.Model != "test-model" || !payload.Stream || len(payload.Messages) != 2 || payload.Messages[0].Role != "system" || payload.Messages[1].Content != "Hello" {
			test.Errorf("unexpected request body: %+v", payload)
		}
		writer.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(writer, ": keepalive\n\ndata: {\"choices\":[{\"delta\":{\"role\":\"assistant\"}}]}\n\n")
		fmt.Fprint(writer, "data: {\"choices\":[{\"delta\":{\"content\":\"Hello\"}}]}\n\n")
		writer.(http.Flusher).Flush()
		select {
		case <-release:
			fmt.Fprint(writer, "data: {\"choices\":[{\"delta\":{\"content\":\" world\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
		case <-request.Context().Done():
		}
	}))
	defer server.Close()
	failures := make(chan error, 1)
	provider, err := NewGroqProvider("test-key", "test-model", groqTestOptions(test, server, func(err error) { failures <- err }))
	if err != nil {
		test.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	chunks, err := provider.StreamCompletion(ctx, []Message{{Role: "system", Content: "Be brief"}, {Role: "user", Content: "Hello"}})
	if err != nil {
		test.Fatal(err)
	}
	select {
	case chunk := <-chunks:
		if chunk != "Hello" {
			test.Fatalf("first chunk = %q", chunk)
		}
	case <-ctx.Done():
		test.Fatal("first chunk was buffered until completion")
	}
	close(release)
	if text := collectChunks(chunks); text != " world" {
		test.Fatalf("remaining chunks = %q", text)
	}
	select {
	case err := <-failures:
		test.Fatalf("unexpected stream failure: %v", err)
	default:
	}
}

func TestGroqStreamFailures(test *testing.T) {
	for _, scenario := range []struct {
		name string
		body string
	}{
		{"malformed JSON", "data: garbage\n\n"},
		{"truncated stream", "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n"},
		{"early done", "data: [DONE]\n\n"},
		{"provider error", "data: {\"error\":{\"message\":\"private provider details\",\"type\":\"server_error\"}}\n\n"},
		{"token limit", "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"length\"}]}\n\n"},
		{"empty response", "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n"},
	} {
		test.Run(scenario.name, func(test *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				writer.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(writer, scenario.body)
			}))
			defer server.Close()
			failures := make(chan error, 2)
			provider, err := NewGroqProvider("test-key", "test-model", groqTestOptions(test, server, func(err error) { failures <- err }))
			if err != nil {
				test.Fatal(err)
			}
			chunks, err := provider.StreamCompletion(context.Background(), []Message{{Role: "user", Content: "Hello"}})
			if err != nil {
				test.Fatal(err)
			}
			collectChunks(chunks)
			if len(failures) != 1 {
				test.Fatalf("got %d callbacks; want exactly one", len(failures))
			}
			failure := <-failures
			if strings.Contains(failure.Error(), "private") {
				test.Fatal("provider response leaked into error")
			}
			if scenario.name == "truncated stream" && !errors.Is(failure, io.ErrUnexpectedEOF) {
				test.Fatalf("expected unexpected EOF, got %v", failure)
			}
		})
	}
}

func TestGroqHTTPError(test *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusInternalServerError} {
		test.Run(fmt.Sprint(status), func(test *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(status)
				fmt.Fprint(writer, `{"error":{"message":"private provider details","type":"request_error"}}`)
			}))
			defer server.Close()
			provider, err := NewGroqProvider("test-key", "test-model", groqTestOptions(test, server, nil))
			if err != nil {
				test.Fatal(err)
			}
			chunks, err := provider.StreamCompletion(context.Background(), []Message{{Role: "user", Content: "Hello"}})
			if chunks != nil || err == nil || !strings.Contains(err.Error(), fmt.Sprint(status)) || strings.Contains(err.Error(), "private") {
				test.Fatalf("expected sanitized HTTP %d error, got %v, %v", status, chunks, err)
			}
		})
	}
}

func TestGroqCancellation(test *testing.T) {
	disconnected := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/event-stream")
		writer.(http.Flusher).Flush()
		<-request.Context().Done()
		close(disconnected)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	failures := make(chan error, 1)
	provider, err := NewGroqProvider("test-key", "test-model", groqTestOptions(test, server, func(err error) { failures <- err }))
	if err != nil {
		test.Fatal(err)
	}
	chunks, err := provider.StreamCompletion(ctx, []Message{{Role: "user", Content: "Hello"}})
	if err != nil {
		test.Fatal(err)
	}
	cancel()
	select {
	case err := <-failures:
		if !errors.Is(err, context.Canceled) {
			test.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(3 * time.Second):
		test.Fatal("Groq stream did not cancel")
	}
	collectChunks(chunks)
	select {
	case <-disconnected:
	case <-time.After(3 * time.Second):
		test.Fatal("Groq HTTP request not canceled")
	}
}

func TestProviderConfiguration(test *testing.T) {
	test.Setenv("GROQ_API_KEY", "")
	test.Setenv("GROQ_MODEL", "")
	test.Setenv("GEMINI_API_KEY", "")
	test.Setenv("GEMINI_MODEL", "")
	test.Setenv("GEMINI_BASE_URL", "")
	for _, name := range []string{"", "unknown", "groq", "gemini"} {
		test.Setenv("LLM_PROVIDER", name)
		if _, err := NewProviderFromEnv(Options{}); err == nil {
			test.Fatalf("expected missing/invalid configuration error for %q", name)
		}
	}
	test.Setenv("LLM_PROVIDER", "groq")
	test.Setenv("GROQ_API_KEY", "test-key")
	if _, err := NewProviderFromEnv(Options{}); err == nil {
		test.Fatal("expected missing Groq model error")
	}
	test.Setenv("GROQ_MODEL", "test-model")
	provider, err := NewProviderFromEnv(Options{})
	if err != nil {
		test.Fatal(err)
	}
	if _, ok := provider.(*GroqProvider); !ok {
		test.Fatalf("expected GroqProvider, got %T", provider)
	}
	test.Setenv("GROQ_API_KEY", "")
	test.Setenv("LLM_PROVIDER", "gemini")
	test.Setenv("GEMINI_API_KEY", "test-key")
	test.Setenv("GEMINI_MODEL", "test-model")
	provider, err = NewProviderFromEnv(Options{})
	if err != nil {
		test.Fatal(err)
	}
	gemini, ok := provider.(*GeminiProvider)
	if !ok || !strings.HasPrefix(gemini.endpoint, "https://generativelanguage.googleapis.com/v1beta/models/test-model:streamGenerateContent") {
		test.Fatalf("expected default hosted Gemini provider, got %+v", provider)
	}
	for _, baseURL := range []string{"file:///tmp/model", "localhost:8080", "http://user:password@localhost", "http://localhost?key=secret", "http://localhost/#fragment"} {
		if _, err := NewGeminiProvider(baseURL, "test-key", "test-model", Options{}); err == nil {
			test.Fatal("expected invalid URL error")
		}
	}
	for _, messages := range [][]Message{nil, {{Role: "tool", Content: "unsupported"}}, {{Role: "user", Content: " "}}} {
		if _, err := provider.StreamCompletion(context.Background(), messages); err == nil {
			test.Fatal("expected invalid messages error before HTTP request")
		}
	}
}
