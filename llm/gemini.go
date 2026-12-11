package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// GeminiProvider calls Google's Gemini API over its native streaming REST
// endpoint. It is a hosted API like Groq, so (unlike Ollama) it needs no
// locally running server to deploy.
type GeminiProvider struct {
	endpoint string
	options  Options
}

var _ LLMProvider = (*GeminiProvider)(nil)

func NewGeminiProvider(baseURL, apiKey, model string, options Options) (*GeminiProvider, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("GEMINI_API_KEY is required")
	}
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("GEMINI_MODEL is required")
	}
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com"
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("GEMINI_BASE_URL must be an HTTP(S) URL without credentials, query, or fragment")
	}
	endpoint := parsed.JoinPath("v1beta", "models", model+":streamGenerateContent")
	query := endpoint.Query()
	query.Set("alt", "sse")
	query.Set("key", apiKey)
	endpoint.RawQuery = query.Encode()
	return &GeminiProvider{endpoint: endpoint.String(), options: options.defaults()}, nil
}

// geminiContent is a single turn in Gemini's "contents" array. Gemini only
// recognizes "user" and "model" roles; system messages are sent separately.
type geminiContent struct {
	Role  string       `json:"role"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

func toGeminiRequest(messages []Message) ([]byte, error) {
	var contents []geminiContent
	var systemParts []geminiPart
	for _, message := range messages {
		switch message.Role {
		case "system":
			systemParts = append(systemParts, geminiPart{Text: message.Content})
		case "assistant":
			contents = append(contents, geminiContent{Role: "model", Parts: []geminiPart{{Text: message.Content}}})
		default:
			contents = append(contents, geminiContent{Role: "user", Parts: []geminiPart{{Text: message.Content}}})
		}
	}
	request := struct {
		Contents          []geminiContent `json:"contents"`
		SystemInstruction *geminiContent  `json:"systemInstruction,omitempty"`
	}{Contents: contents}
	if len(systemParts) > 0 {
		request.SystemInstruction = &geminiContent{Parts: systemParts}
	}
	return json.Marshal(request)
}

func (provider *GeminiProvider) StreamCompletion(ctx context.Context, messages []Message) (<-chan string, error) {
	if err := validateMessages(messages); err != nil {
		return nil, err
	}
	payload, err := toGeminiRequest(messages)
	if err != nil {
		return nil, fmt.Errorf("encode Gemini request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, provider.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create Gemini request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "text/event-stream")
	response, err := provider.options.HTTPClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("connect to Gemini: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		response.Body.Close()
		return nil, fmt.Errorf("Gemini request failed (HTTP %d); check the API key, model, and quota", response.StatusCode)
	}
	scanner := bufio.NewScanner(response.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	return streamChunks(ctx, provider.options.OnStreamError, func() (string, bool, error) {
		for scanner.Scan() {
			line := scanner.Text()
			data, ok := strings.CutPrefix(line, "data: ")
			if !ok {
				continue
			}
			var event struct {
				Candidates []struct {
					Content struct {
						Parts []geminiPart `json:"parts"`
					} `json:"content"`
					FinishReason string `json:"finishReason"`
				} `json:"candidates"`
			}
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				return "", false, fmt.Errorf("decode Gemini stream: %w", err)
			}
			if len(event.Candidates) == 0 {
				continue
			}
			candidate := event.Candidates[0]
			var text strings.Builder
			for _, part := range candidate.Content.Parts {
				text.WriteString(part.Text)
			}
			return text.String(), candidate.FinishReason != "", nil
		}
		if err := scanner.Err(); err != nil {
			return "", false, fmt.Errorf("read Gemini stream: %w", err)
		}
		return "", true, nil
	}, response.Body.Close), nil
}
