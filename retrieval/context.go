package retrieval

import (
	"context"
	"fmt"
	"log"

	"github.com/KritikaTri/streak/llm"
	"github.com/KritikaTri/streak/models"
	"gorm.io/gorm"
)

// candidateCount is how many similar messages Weaviate returns before
// reranking; contextCount is how many of those make it into the prompt.
const (
	candidateCount = 10
	contextCount   = 3
)

type Retriever struct {
	embedder     Embedder
	store        Store
	historyLimit int
	tokenBudget  int
}

func NewRetriever(embedder Embedder, store Store, historyLimit, tokenBudget int) *Retriever {
	return &Retriever{embedder: embedder, store: store, historyLimit: historyLimit, tokenBudget: tokenBudget}
}

// EnsureSchema should be called once at startup, before BuildContext.
func (retriever *Retriever) EnsureSchema(ctx context.Context) error {
	return retriever.store.EnsureSchema(ctx)
}

// BuildContext embeds chat.Msg, retrieves and reranks similar past
// messages, combines them with recent conversation history within a token
// budget, and indexes chat.Msg for future retrieval. The returned messages
// are ready to pass to llm.LLMProvider.StreamCompletion.
func (retriever *Retriever) BuildContext(ctx context.Context, db *gorm.DB, chat *models.Chat) ([]llm.Message, error) {
	vector, err := retriever.embedder.Embed(ctx, chat.Msg)
	if err != nil {
		return nil, fmt.Errorf("embed message: %w", err)
	}

	candidates, err := retriever.store.SearchSimilar(ctx, vector, candidateCount)
	if err != nil {
		return nil, fmt.Errorf("search similar messages: %w", err)
	}
	topMatches := RerankByKeywordOverlap(chat.Msg, candidates, contextCount)

	history, err := FetchRecentHistory(db, chat.From, chat.To, chat.Id, retriever.historyLimit)
	if err != nil {
		return nil, fmt.Errorf("fetch conversation history: %w", err)
	}

	messages := assembleMessages(chat, topMatches, history, retriever.tokenBudget)

	// Indexing failure must not block generating a response for this message.
	if err := retriever.store.Index(ctx, IndexedMessage{
		ChatID:    chat.Id,
		From:      chat.From,
		To:        chat.To,
		Content:   chat.Msg,
		Timestamp: chat.Timestamp,
		Vector:    vector,
	}); err != nil {
		log.Printf("retrieval: failed to index message for future retrieval: %v", err)
	}

	return messages, nil
}

// assembleMessages places retrieved context in a system message, maps
// history to user/assistant roles from chat's sender's perspective, and
// trims the oldest history first until the estimated token budget fits.
func assembleMessages(chat *models.Chat, topMatches []SimilarMessage, history []models.Chat, tokenBudget int) []llm.Message {
	system := llm.Message{Role: "system", Content: buildSystemPrompt(topMatches)}
	current := llm.Message{Role: "user", Content: chat.Msg}

	historyMessages := make([]llm.Message, 0, len(history))
	for _, past := range history {
		role := "assistant"
		if past.From == chat.From {
			role = "user"
		}
		historyMessages = append(historyMessages, llm.Message{Role: role, Content: past.Msg})
	}

	historyBudget := tokenBudget - estimateTokens(system.Content) - estimateTokens(current.Content)
	for len(historyMessages) > 0 && (historyBudget < 0 || totalTokens(historyMessages) > historyBudget) {
		historyMessages = historyMessages[1:]
	}

	messages := make([]llm.Message, 0, len(historyMessages)+2)
	messages = append(messages, system)
	messages = append(messages, historyMessages...)
	messages = append(messages, current)
	return messages
}

func buildSystemPrompt(topMatches []SimilarMessage) string {
	if len(topMatches) == 0 {
		return "You are a helpful assistant. Use the conversation history for context."
	}
	prompt := "You are a helpful assistant. Relevant context from past messages:\n"
	for _, match := range topMatches {
		prompt += "- " + match.Content + "\n"
	}
	return prompt
}

// estimateTokens is a rough, provider-independent approximation (~4
// characters per token); this repo has no provider-specific tokenizer.
func estimateTokens(text string) int {
	return (len(text) + 3) / 4
}

func totalTokens(messages []llm.Message) int {
	total := 0
	for _, message := range messages {
		total += estimateTokens(message.Content)
	}
	return total
}
