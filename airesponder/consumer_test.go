package airesponder

import (
	"context"
	"errors"
	"testing"

	"github.com/KritikaTri/streak/llm"
	"github.com/KritikaTri/streak/models"
	"gorm.io/gorm"
)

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
		{"normal user message", &models.Chat{From: "alice", Msg: "hi"}, true},
		{"empty message", &models.Chat{From: "alice", Msg: ""}, false},
		{"chatbot's own reply", &models.Chat{From: "ChatBot", Msg: "hello"}, false},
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
