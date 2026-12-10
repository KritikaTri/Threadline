package airesponder

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/KritikaTri/streak/llm"
)

// maxLLMAttempts bounds how many times the provider is called for a single
// message before falling back to a canned reply.
const maxLLMAttempts = 3

// llmRetryBaseDelay is the base of the exponential backoff between attempts
// (500ms, 1s, 2s, ...). It's a var (not const) so tests can shrink it.
var llmRetryBaseDelay = 500 * time.Millisecond

// collectCompletion drains a single streamed completion into one string. An
// empty result is treated as a failure so it's retried rather than
// delivered as a silent empty reply.
func collectCompletion(ctx context.Context, provider llm.LLMProvider, messages []llm.Message) (string, error) {
	chunks, err := provider.StreamCompletion(ctx, messages)
	if err != nil {
		return "", err
	}
	var builder strings.Builder
	for chunk := range chunks {
		builder.WriteString(chunk)
	}
	if builder.Len() == 0 {
		return "", errors.New("llm stream produced no output")
	}
	return builder.String(), nil
}

// generateWithRetry calls the provider with exponential backoff between
// failed attempts, up to maxLLMAttempts. It returns the number of attempts
// made along with the result, for logging.
func generateWithRetry(ctx context.Context, provider llm.LLMProvider, messages []llm.Message) (reply string, attempts int, err error) {
	for attempts = 1; attempts <= maxLLMAttempts; attempts++ {
		reply, err = collectCompletion(ctx, provider, messages)
		if err == nil {
			return reply, attempts, nil
		}
		if attempts == maxLLMAttempts {
			break
		}
		delay := llmRetryBaseDelay * time.Duration(1<<(attempts-1))
		select {
		case <-ctx.Done():
			return "", attempts, ctx.Err()
		case <-time.After(delay):
		}
	}
	return "", attempts, err
}
