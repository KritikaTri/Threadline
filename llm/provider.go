package llm

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLMProvider interface {
	StreamCompletion(ctx context.Context, messages []Message) (<-chan string, error)
}

type Options struct {
	HTTPClient    *http.Client
	OnStreamError func(error)
}

func (options Options) defaults() Options {
	if options.HTTPClient == nil {
		options.HTTPClient = &http.Client{Timeout: 2 * time.Minute}
	}
	if options.OnStreamError == nil {
		options.OnStreamError = func(err error) {
			log.Printf("LLM stream failed: %v", err)
		}
	}
	return options
}

func validateMessages(messages []Message) error {
	if len(messages) == 0 {
		return errors.New("at least one message is required")
	}
	for index, message := range messages {
		switch message.Role {
		case "system", "user", "assistant":
		default:
			return fmt.Errorf("message %d has an unsupported role", index)
		}
		if strings.TrimSpace(message.Content) == "" {
			return fmt.Errorf("message %d has empty content", index)
		}
	}
	return nil
}

func streamChunks(ctx context.Context, onError func(error), receive func() (string, bool, error), closeStream func() error) <-chan string {
	chunks := make(chan string)
	go func() {
		defer close(chunks)
		defer closeStream()
		hasText := false
		for {
			text, done, err := receive()
			if ctx.Err() != nil {
				onError(ctx.Err())
				return
			}
			if err != nil {
				onError(err)
				return
			}
			if text != "" {
				select {
				case chunks <- text:
					hasText = true
				case <-ctx.Done():
					onError(ctx.Err())
					return
				}
			}
			if done {
				if !hasText {
					onError(errors.New("LLM stream completed without text"))
				}
				return
			}
		}
	}()
	return chunks
}
