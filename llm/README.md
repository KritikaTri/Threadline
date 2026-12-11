# Standalone LLM streaming

The `llm` package is independent of the database, Kafka, RabbitMQ, and WebSocket
server. It is not connected to the app's chat flow. The existing
`chatbot.ChatbotHandler` temporarily returns `chatbot.ErrNotConnected`, so the
current WebSocket error/fallback behavior remains in place. Dialogflow is no
longer used by the source code; existing Google cloud resources are unchanged.

```go
type LLMProvider interface {
    StreamCompletion(ctx context.Context, messages []Message) (<-chan string, error)
}
```

`Message` has `Role` and `Content` fields. Supported roles are `system`, `user`,
and `assistant`; tool calling and images are outside this text-only interface.
Pass the conversation history explicitly; providers do not store sessions.
Chunks are text deltas, not necessarily individual tokens.

## Configuration

The factory reads `LLM_PROVIDER`; there is no default or automatic fallback.
Constructors can also be used directly with explicit settings.

| Variable | Purpose |
| --- | --- |
| `LLM_PROVIDER` | Required: `groq` or `gemini` |
| `GROQ_API_KEY` | Required only for Groq; never put it in frontend code or Git |
| `GROQ_MODEL` | Required only for Groq; use a model available to your account |
| `GEMINI_API_KEY` | Required only for Gemini; never put it in frontend code or Git |
| `GEMINI_MODEL` | Required only for Gemini; e.g. `gemini-1.5-flash` |
| `GEMINI_BASE_URL` | Optional; defaults to `https://generativelanguage.googleapis.com` |

Groq uses `https://api.groq.com/openai/v1/chat/completions`, bearer authentication,
and SSE through the pinned `github.com/sashabaranov/go-openai` client. Prompts are
sent to Groq; account quotas and usage charges apply according to your plan.
There are no automatic retries or provider switches.

Gemini uses native `POST /v1beta/models/{model}:streamGenerateContent?alt=sse`
with an API-key query parameter and incremental SSE decoding. Both providers are
hosted APIs; neither needs a locally running server, so either can be deployed
outside your own machine. Prompts are sent to Google; account quotas and usage
charges apply according to your plan.

## Console demo

Run from the repository root. The demo reads the ignored root `.env` file when
present; existing shell variables take precedence. Configure a Groq key there
locally, never in a tracked file or a command containing the literal secret.

```sh
LLM_PROVIDER=groq GROQ_MODEL=YOUR_GROQ_MODEL go run ./cmd/llm-demo -prompt "Hello"

LLM_PROVIDER=gemini GEMINI_MODEL=YOUR_GEMINI_MODEL go run ./cmd/llm-demo -prompt "Hello"
```

Replace the model placeholders with actual available model names. The project
declares Go 1.22. On this Mac, use `GOTOOLCHAIN=go1.25.5` before these commands to
avoid the older toolchain's macOS loader issue; no global Go setting is needed.

The demo prints each chunk immediately and exits nonzero on configuration,
HTTP, decoding, interrupted-stream, or cancellation errors. `-timeout 2m` is the
default deadline for the entire request; Ctrl+C cancels it. Partial output can
precede an error and should not be treated as a complete response.

## Stream lifecycle

- The returned `error` covers validation and request startup, including HTTP errors.
- After startup, failures invoke `Options.OnStreamError` once before closing the
  text channel. Without a callback, failures are logged. Provider error bodies
  are not included in logs/errors.
- The callback runs synchronously on the stream goroutine. It must return
  promptly; use a buffered channel if forwarding errors. Do not wait for the
  text channel to close inside the callback. Shared callbacks must be safe for
  concurrent streams.
- Consume the channel until closed, or cancel the supplied context if stopping
  early. Cancellation interrupts HTTP reads and blocked chunk sends.
- Response bodies close on completion or failure. Default clients have a
  two-minute total timeout; a supplied `Options.HTTPClient` can override it.
  The demo uses its context deadline instead, so `-timeout` controls the limit.
- Groq requires a `stop` finish reason; length/content-filter/tool-call finishes
  are reported as errors. Gemini requires a non-empty `finishReason`. Premature
  EOF and empty text completions are errors rather than silent successes.

## Tests

```sh
GOTOOLCHAIN=go1.25.5 go test -race -timeout=45s ./llm ./cmd/llm-demo ./chatbot
GOTOOLCHAIN=go1.25.5 go build -o /tmp/streak-llm-demo ./cmd/llm-demo
```

Tests use local HTTP mocks, not paid APIs. They verify incremental delivery,
request shape, configuration, HTTP errors, malformed/truncated streams, callback
delivery, cancellation, and demo output. Live model verification additionally
requires your own Groq or Gemini API key.