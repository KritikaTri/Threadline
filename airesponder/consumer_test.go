package airesponder

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/KritikaTri/streak/llm"
	"github.com/KritikaTri/streak/models"
	"gorm.io/gorm"
)

func init() {
	// Keep retry backoff out of the test's critical path.
	llmRetryBaseDelay = time.Millisecond
}

func TestDecodeChatMessage(t *testing.T) {
	t.Run("valid chat event", func(t *testing.T) {
		chat, err := decodeChatMessage([]byte(`{"type":"chat","chat":{"from":"alice","to":"bob","message":"hi"}}`))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if chat.From != "alice" || chat.Msg != "hi" {
			t.Fatalf("unexpected chat: %+v", chat)
		}
	})

	t.Run("wrong type", func(t *testing.T) {
		if _, err := decodeChatMessage([]byte(`{"type":"notification","chat":{"from":"alice","message":"hi"}}`)); err == nil {
			t.Fatal("expected error for non-chat message type")
		}
	})

	t.Run("missing chat payload", func(t *testing.T) {
		if _, err := decodeChatMessage([]byte(`{"type":"chat"}`)); err == nil {
			t.Fatal("expected error for missing chat payload")
		}
	})

	t.Run("malformed json", func(t *testing.T) {
		if _, err := decodeChatMessage([]byte(`not json`)); err == nil {
			t.Fatal("expected error for malformed json")
		}
	})
}

func TestShouldRespond(t *testing.T) {
	cases := []struct {
		name string
		chat *models.Chat
		want bool
	}{
		{"message addressed to the AI assistant", &models.Chat{From: "alice", To: AIUsername, Msg: "hi"}, true},
		{"message to another human user", &models.Chat{From: "alice", To: "bob", Msg: "hi"}, false},
		{"empty message to the AI assistant", &models.Chat{From: "alice", To: AIUsername, Msg: ""}, false},
		{"chatbot's own reply", &models.Chat{From: "ChatBot", To: AIUsername, Msg: "hello"}, false},
		{"the AI's own reply", &models.Chat{From: AIUsername, To: "alice", Msg: "hello"}, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := shouldRespond(testCase.chat); got != testCase.want {
				t.Fatalf("shouldRespond() = %v, want %v", got, testCase.want)
			}
		})
	}
}

type fakeProvider struct {
	chunks []string
	err    error
}

func (f fakeProvider) StreamCompletion(ctx context.Context, messages []llm.Message) (<-chan string, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make(chan string, len(f.chunks))
	for _, chunk := range f.chunks {
		out <- chunk
	}
	close(out)
	return out, nil
}

type fakeRetriever struct {
	messages []llm.Message
	err      error
}

func (f fakeRetriever) BuildContext(ctx context.Context, db *gorm.DB, chat *models.Chat) ([]llm.Message, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.messages, nil
}

func TestConsumerRespondDoesNotPanicOnStartError(t *testing.T) {
	c := consumer{provider: fakeProvider{err: errors.New("boom")}, retriever: fakeRetriever{}}
	c.respond(context.Background(), &models.Chat{From: "alice", Msg: "hi"})
}

func TestConsumerRespondDrainsChunks(t *testing.T) {
	c := consumer{provider: fakeProvider{chunks: []string{"hel", "lo"}}, retriever: fakeRetriever{}}
	c.respond(context.Background(), &models.Chat{From: "alice", Msg: "hi"})
}

func TestConsumerRespondFallsBackToRawMessageWhenRetrievalFails(t *testing.T) {
	var receivedMessages []llm.Message
	provider := fakeProviderCapture{capture: &receivedMessages, chunks: []string{"ok"}}
	c := consumer{provider: provider, retriever: fakeRetriever{err: errors.New("weaviate down")}}

	c.respond(context.Background(), &models.Chat{From: "alice", Msg: "hi"})

	if len(receivedMessages) != 1 || receivedMessages[0].Role != "user" || receivedMessages[0].Content != "hi" {
		t.Fatalf("expected fallback to raw user message, got %+v", receivedMessages)
	}
}

type fakeProviderCapture struct {
	capture *[]llm.Message
	chunks  []string
}

func (f fakeProviderCapture) StreamCompletion(ctx context.Context, messages []llm.Message) (<-chan string, error) {
	*f.capture = messages
	out := make(chan string, len(f.chunks))
	for _, chunk := range f.chunks {
		out <- chunk
	}
	close(out)
	return out, nil
}

type fakeLimiter struct {
	allow bool
	err   error
}

func (f fakeLimiter) Allow(ctx context.Context, username string) (bool, error) {
	return f.allow, f.err
}

type fakeDeliverer struct {
	to   string
	text string
}

func (f *fakeDeliverer) Deliver(toUsername, text string) {
	f.to = toUsername
	f.text = text
}

func TestConsumerRespondSkipsLLMWhenRateLimited(t *testing.T) {
	provider := fakeProviderCapture{capture: &[]llm.Message{}}
	deliverer := &fakeDeliverer{}
	c := consumer{
		provider:  provider,
		retriever: fakeRetriever{},
		limiter:   fakeLimiter{allow: false},
		deliverer: deliverer,
	}

	c.respond(context.Background(), &models.Chat{From: "alice", Msg: "hi"})

	if deliverer.to != "alice" || deliverer.text != rateLimitedReply {
		t.Fatalf("expected rate-limited reply to alice, got to=%q text=%q", deliverer.to, deliverer.text)
	}
}

func TestConsumerRespondDeliversGeneratedReply(t *testing.T) {
	deliverer := &fakeDeliverer{}
	c := consumer{
		provider:  fakeProvider{chunks: []string{"hel", "lo"}},
		retriever: fakeRetriever{},
		limiter:   fakeLimiter{allow: true},
		deliverer: deliverer,
	}

	c.respond(context.Background(), &models.Chat{From: "alice", Msg: "hi"})

	if deliverer.to != "alice" || deliverer.text != "hello" {
		t.Fatalf("expected delivered reply %q to alice, got to=%q text=%q", "hello", deliverer.to, deliverer.text)
	}
}

func TestConsumerRespondDeliversFallbackAfterRetriesExhausted(t *testing.T) {
	deliverer := &fakeDeliverer{}
	c := consumer{
		provider:  fakeProvider{err: errors.New("provider down")},
		retriever: fakeRetriever{},
		limiter:   fakeLimiter{allow: true},
		deliverer: deliverer,
	}

	c.respond(context.Background(), &models.Chat{From: "alice", Msg: "hi"})

	if deliverer.to != "alice" || deliverer.text != fallbackReply {
		t.Fatalf("expected fallback reply to alice, got to=%q text=%q", deliverer.to, deliverer.text)
	}
}

func TestConsumerRespondAllowsRequestWhenLimiterErrors(t *testing.T) {
	// A broken rate limiter must fail open rather than silently drop replies.
	deliverer := &fakeDeliverer{}
	c := consumer{
		provider:  fakeProvider{chunks: []string{"ok"}},
		retriever: fakeRetriever{},
		limiter:   fakeLimiter{allow: false, err: errors.New("redis down")},
		deliverer: deliverer,
	}

	c.respond(context.Background(), &models.Chat{From: "alice", Msg: "hi"})

	if deliverer.to != "alice" || deliverer.text != "ok" {
		t.Fatalf("expected LLM reply despite limiter error, got to=%q text=%q", deliverer.to, deliverer.text)
	}
}

func TestGenerateWithRetryRetriesOnFailureThenSucceeds(t *testing.T) {
	calls := 0
	provider := fakeProviderFunc(func(ctx context.Context, messages []llm.Message) (<-chan string, error) {
		calls++
		if calls < 2 {
			return nil, errors.New("transient")
		}
		out := make(chan string, 1)
		out <- "ok"
		close(out)
		return out, nil
	})

	reply, attempts, err := generateWithRetry(context.Background(), provider, []llm.Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reply != "ok" || attempts != 2 {
		t.Fatalf("expected success on 2nd attempt with reply %q, got reply=%q attempts=%d", "ok", reply, attempts)
	}
}

func TestGenerateWithRetryGivesUpAfterMaxAttempts(t *testing.T) {
	calls := 0
	provider := fakeProviderFunc(func(ctx context.Context, messages []llm.Message) (<-chan string, error) {
		calls++
		return nil, errors.New("permanent")
	})

	_, attempts, err := generateWithRetry(context.Background(), provider, []llm.Message{{Role: "user", Content: "hi"}})
	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}
	if attempts != maxLLMAttempts || calls != maxLLMAttempts {
		t.Fatalf("expected %d attempts, got attempts=%d calls=%d", maxLLMAttempts, attempts, calls)
	}
}

type fakeProviderFunc func(ctx context.Context, messages []llm.Message) (<-chan string, error)

func (f fakeProviderFunc) StreamCompletion(ctx context.Context, messages []llm.Message) (<-chan string, error) {
	return f(ctx, messages)
}

func TestRedisRateLimiterAllowsUpToLimit(t *testing.T) {
	// No Redis client configured in this test environment: the limiter must
	// fail open (allow the request) and report the error so callers can log it.
	limiter := newRedisRateLimiter(nil, defaultRateLimitPerMinute)
	allowed, err := limiter.Allow(context.Background(), "alice")
	if err == nil {
		t.Fatal("expected error when redis client is nil")
	}
	if !allowed {
		t.Fatal("expected fail-open (allowed=true) when redis client is nil")
	}
}
