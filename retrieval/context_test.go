package retrieval

import (
	"strings"
	"testing"

	"github.com/KritikaTri/streak/models"
)

func TestAssembleMessagesIncludesSystemAndCurrent(t *testing.T) {
	chat := &models.Chat{From: "alice", To: "bob", Msg: "hello there"}
	matches := []SimilarMessage{{Content: "previous related message"}}

	messages := assembleMessages(chat, matches, nil, DefaultTokenBudget)

	if len(messages) != 2 {
		t.Fatalf("expected system + current message, got %d: %+v", len(messages), messages)
	}
	if messages[0].Role != "system" || !strings.Contains(messages[0].Content, "previous related message") {
		t.Fatalf("expected system message with retrieved context, got %+v", messages[0])
	}
	if messages[len(messages)-1].Role != "user" || messages[len(messages)-1].Content != "hello there" {
		t.Fatalf("expected current message last, got %+v", messages[len(messages)-1])
	}
}

func TestAssembleMessagesMapsHistoryRoles(t *testing.T) {
	chat := &models.Chat{From: "alice", To: "bob", Msg: "how are you"}
	history := []models.Chat{
		{From: "alice", To: "bob", Msg: "hi"},
		{From: "bob", To: "alice", Msg: "hello"},
	}

	messages := assembleMessages(chat, nil, history, DefaultTokenBudget)

	if messages[1].Role != "user" || messages[1].Content != "hi" {
		t.Fatalf("expected alice's message mapped to user, got %+v", messages[1])
	}
	if messages[2].Role != "assistant" || messages[2].Content != "hello" {
		t.Fatalf("expected bob's message mapped to assistant, got %+v", messages[2])
	}
}

func TestAssembleMessagesTrimsOldestHistoryFirstWhenOverBudget(t *testing.T) {
	chat := &models.Chat{From: "alice", To: "bob", Msg: "current"}
	history := []models.Chat{
		{From: "alice", To: "bob", Msg: "oldest message in history"},
		{From: "bob", To: "alice", Msg: "newest message in history"},
	}

	// A tiny budget should force dropping the oldest history message first.
	budget := estimateTokens("You are a helpful assistant. Use the conversation history for context.") +
		estimateTokens("current") + estimateTokens("newest message in history")

	messages := assembleMessages(chat, nil, history, budget)

	for _, message := range messages {
		if message.Content == "oldest message in history" {
			t.Fatalf("expected oldest history to be trimmed, got %+v", messages)
		}
	}
	found := false
	for _, message := range messages {
		if message.Content == "newest message in history" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected newest history message to survive trimming, got %+v", messages)
	}
}

func TestAssembleMessagesTrimsAllHistoryWhenBudgetTooSmall(t *testing.T) {
	chat := &models.Chat{From: "alice", To: "bob", Msg: "current"}
	history := []models.Chat{{From: "alice", To: "bob", Msg: "some history"}}

	messages := assembleMessages(chat, nil, history, 1)

	if len(messages) != 2 {
		t.Fatalf("expected only system + current to remain, got %+v", messages)
	}
}

func TestEstimateTokensApproximatesLength(t *testing.T) {
	if estimateTokens("") != 0 {
		t.Fatalf("expected 0 tokens for empty string")
	}
	if estimateTokens("abcd") != 1 {
		t.Fatalf("expected ~1 token for 4 characters, got %d", estimateTokens("abcd"))
	}
}
