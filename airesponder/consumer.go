// Package airesponder consumes chat messages from the existing Kafka chat
// topic, retrieves relevant context (Weaviate similarity search + recent
// conversation history), and streams an LLM completion for each one,
// logging the streamed chunks to the console. It does not persist or reply
// back to the client; see consumer_test.go/README for scope.
package airesponder

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/IBM/sarama"
	"github.com/KritikaTri/streak/chatbot"
	"github.com/KritikaTri/streak/database"
	"github.com/KritikaTri/streak/kafka"
	"github.com/KritikaTri/streak/llm"
	"github.com/KritikaTri/streak/models"
	"github.com/KritikaTri/streak/retrieval"
	"gorm.io/gorm"
)

// GroupID is a dedicated consumer group so this service receives its own
// copy of every chat message independently of the persistence consumer's
// "user_event_group".
const GroupID = "ai_responder_group"

// contextBuilder lets tests substitute a fake in place of *retrieval.Retriever.
type contextBuilder interface {
	BuildContext(ctx context.Context, db *gorm.DB, chat *models.Chat) ([]llm.Message, error)
}

type consumer struct {
	provider  llm.LLMProvider
	retriever contextBuilder
}

func (consumer) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (consumer) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (c consumer) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		chat, err := decodeChatMessage(message.Value)
		if err != nil {
			log.Printf("ai-responder: error decoding message: %v", err)
			sess.MarkMessage(message, "")
			continue
		}
		if shouldRespond(chat) {
			c.respond(sess.Context(), chat)
		}
		sess.MarkMessage(message, "")
	}
	return nil
}

// decodeChatMessage parses a ChatTopic payload. Only ChatMsgType is
// expected on this topic; anything else is reported as an error.
func decodeChatMessage(value []byte) (*models.Chat, error) {
	var chatEvent models.ChatEvent
	if err := json.Unmarshal(value, &chatEvent); err != nil {
		return nil, err
	}
	if chatEvent.Type != kafka.ChatMsgType {
		return nil, errors.New("unexpected message type on chat topic: " + chatEvent.Type)
	}
	if chatEvent.ChatMsg == nil {
		return nil, errors.New("chat event missing chat payload")
	}
	return chatEvent.ChatMsg, nil
}

// shouldRespond skips empty messages and the chatbot's own replies so they
// don't trigger another generation.
func shouldRespond(chat *models.Chat) bool {
	return chat.Msg != "" && chat.From != chatbot.ChatbotUsername
}

func (c consumer) respond(ctx context.Context, chat *models.Chat) {
	messages, err := c.retriever.BuildContext(ctx, database.DB, chat)
	if err != nil {
		// Retrieval is best-effort: fall back to the raw message rather than
		// skipping the response entirely.
		log.Printf("ai-responder: failed to build retrieval context for message from %s: %v", chat.From, err)
		messages = []llm.Message{{Role: "user", Content: chat.Msg}}
	}

	chunks, err := c.provider.StreamCompletion(ctx, messages)
	if err != nil {
		log.Printf("ai-responder: failed to start completion for message from %s: %v", chat.From, err)
		return
	}
	log.Printf("ai-responder: streaming response for message from %s", chat.From)
	for chunk := range chunks {
		log.Print(chunk)
	}
}

// StartConsumer builds the configured LLM provider and retriever, then
// consumes chat messages from Kafka, logging streamed completions to the
// console. It blocks, matching kafka.StartKafkaConsumer's existing
// convention. If required configuration is missing, it logs that and
// returns without starting, leaving the rest of the backend unaffected.
func StartConsumer() {
	provider, err := llm.NewProviderFromEnv(llm.Options{})
	if err != nil {
		log.Printf("ai-responder: not starting: %v", err)
		return
	}

	httpClient := &http.Client{Timeout: 30 * time.Second}
	retriever, err := retrieval.NewRetrieverFromEnv(httpClient)
	if err != nil {
		log.Printf("ai-responder: not starting: %v", err)
		return
	}

	ctx := context.Background()
	if err := retriever.EnsureSchema(ctx); err != nil {
		log.Printf("ai-responder: not starting, failed to prepare Weaviate schema: %v", err)
		return
	}

	brokers := []string{"localhost:9092"}
	config := sarama.NewConfig()
	config.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	consumerGroup, err := sarama.NewConsumerGroup(brokers, GroupID, config)
	if err != nil {
		log.Printf("ai-responder: failed to create consumer group: %v", err)
		return
	}
	defer consumerGroup.Close()

	handler := consumer{provider: provider, retriever: retriever}
	for {
		if err := consumerGroup.Consume(ctx, []string{kafka.ChatTopic}, handler); err != nil {
			log.Printf("ai-responder: consumer error: %v", err)
			return
		}
	}
}
