package llm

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
)

type OllamaProvider struct {
	endpoint string
	model    string
	options  Options
}

var _ LLMProvider = (*OllamaProvider)(nil)

func NewOllamaProvider(baseURL, model string, options Options) (*OllamaProvider, error) {
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("OLLAMA_MODEL is required")
	}
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("OLLAMA_BASE_URL must be an HTTP(S) URL without credentials, query, or fragment")
	}
	return &OllamaProvider{
		endpoint: parsed.JoinPath("api", "chat").String(),
		model:    model,
		options:  options.defaults(),
	}, nil
}

func (provider *OllamaProvider) StreamCompletion(ctx context.Context, messages []Message) (<-chan string, error) {
	if err := validateMessages(messages); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(struct {
		Model    string    `json:"model"`
		Messages []Message `json:"messages"`
		Stream   bool      `json:"stream"`
	}{provider.model, messages, true})
	if err != nil {
		return nil, fmt.Errorf("encode Ollama request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, provider.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create Ollama request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/x-ndjson")
	response, err := provider.options.HTTPClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("connect to Ollama: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		response.Body.Close()
		return nil, fmt.Errorf("Ollama request failed (HTTP %d); check the endpoint and installed model", response.StatusCode)
	}
	decoder := json.NewDecoder(response.Body)
	return streamChunks(ctx, provider.options.OnStreamError, func() (string, bool, error) {
		var event struct {
			Message Message `json:"message"`
			Done    bool    `json:"done"`
			Error   string  `json:"error"`
		}
		if err := decoder.Decode(&event); err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return "", false, fmt.Errorf("read Ollama stream: %w", err)
		}
		if event.Error != "" {
			return "", false, errors.New("Ollama reported a stream error; check the local server logs")
		}
		return event.Message.Content, event.Done, nil
	}, response.Body.Close), nil
}
