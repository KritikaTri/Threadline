package llm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

type GroqProvider struct {
	client  *openai.Client
	model   string
	options Options
}

var _ LLMProvider = (*GroqProvider)(nil)

func NewGroqProvider(apiKey, model string, options Options) (*GroqProvider, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("GROQ_API_KEY is required")
	}
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("GROQ_MODEL is required")
	}
	options = options.defaults()
	config := openai.DefaultConfig(apiKey)
	config.BaseURL = "https://api.groq.com/openai/v1"
	config.HTTPClient = options.HTTPClient
	return &GroqProvider{client: openai.NewClientWithConfig(config), model: model, options: options}, nil
}

func (provider *GroqProvider) StreamCompletion(ctx context.Context, messages []Message) (<-chan string, error) {
	if err := validateMessages(messages); err != nil {
		return nil, err
	}
	requestMessages := make([]openai.ChatCompletionMessage, len(messages))
	for index, message := range messages {
		requestMessages[index] = openai.ChatCompletionMessage{Role: message.Role, Content: message.Content}
	}
	stream, err := provider.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
		Model:    provider.model,
		Messages: requestMessages,
		Stream:   true,
	})
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var apiError *openai.APIError
		if errors.As(err, &apiError) {
			return nil, fmt.Errorf("Groq request failed (HTTP %d); check API key, model, and quota", apiError.HTTPStatusCode)
		}
		var requestError *openai.RequestError
		if errors.As(err, &requestError) {
			return nil, fmt.Errorf("Groq request failed (HTTP %d)", requestError.HTTPStatusCode)
		}
		return nil, errors.New("could not connect to Groq or create the streaming request")
	}
	return streamChunks(ctx, provider.options.OnStreamError, func() (string, bool, error) {
		event, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return "", false, fmt.Errorf("Groq stream ended without a finish reason: %w", io.ErrUnexpectedEOF)
		}
		if err != nil {
			return "", false, errors.New("could not read or decode the Groq stream")
		}
		if len(event.Choices) == 0 {
			return "", false, nil
		}
		choice := event.Choices[0]
		switch choice.FinishReason {
		case "":
			return choice.Delta.Content, false, nil
		case "stop":
			return choice.Delta.Content, true, nil
		default:
			return "", false, fmt.Errorf("Groq completion stopped with reason %q", choice.FinishReason)
		}
	}, stream.Close), nil
}
