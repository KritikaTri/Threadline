// Package airesponder consumes chat messages from the existing Kafka chat
// topic, retrieves relevant context (Weaviate similarity search + recent
// conversation history), and streams an LLM completion for each one. The
// completed reply is delivered back to the sender through the same path
// normal chat messages use (Kafka chat topic + RabbitMQ per-user queue
// consumed by their live WebSocket connection). See consumer_test.go/README
// for scope.
package airesponder

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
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

// fallbackReply is sent when every retry attempt against the LLM provider
// fails. rateLimitedReply is sent instead of calling the LLM at all when a
// user is over their per-minute request budget.
const (
	fallbackReply    = "Sorry, I'm having trouble generating a response right now. Please try again in a bit."
	rateLimitedReply = "You're sending AI requests a bit too fast. Please wait a moment and try again."
)

// contextBuilder lets tests substitute a fake in place of *retrieval.Retriever.
type contextBuilder interface {
	BuildContext(ctx context.Context, db *gorm.DB, chat *models.Chat) ([]llm.Message, error)
}

type consumer struct {
	provider     llm.LLMProvider
	providerName string
	retriever    contextBuilder
	limiter      rateLimiter
	deliverer    replyDeliverer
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

// shouldRespond triggers a reply only for non-empty messages addressed
// directly to the AI assistant contact (see AIUsername), so the AI doesn't
// reply to every message exchanged between two human users; it also skips
// the chatbot's/this service's own replies so they don't trigger another
// generation (the AI's reply is itself persisted via the chat topic, which
// this consumer also reads).
func shouldRespond(chat *models.Chat) bool {
	return chat.Msg != "" && chat.To == AIUsername && chat.From != chatbot.ChatbotUsername && chat.From != AIUsername
}

func (c consumer) respond(ctx context.Context, chat *models.Chat) {
	start := time.Now()

	allowed := true
	if c.limiter != nil {
		var err error
		allowed, err = c.limiter.Allow(ctx, chat.From)
		if err != nil {
			log.Printf("ai-responder: rate limit check failed for %s, allowing request: %v", chat.From, err)
			allowed = true
		}
	}
	if !allowed {
		log.Printf("ai-responder: %s is rate limited, skipping LLM call", chat.From)
		c.deliver(chat.From, rateLimitedReply)
		logRequest(requestLog{user: chat.From, provider: c.providerName, rateLimited: true, latency: time.Since(start)})
		return
	}

	messages, err := c.retriever.BuildContext(ctx, database.DB, chat)
	if err != nil {
		// Retrieval is best-effort: fall back to the raw message rather than
		// skipping the response entirely.
		log.Printf("ai-responder: failed to build retrieval context for message from %s: %v", chat.From, err)
		messages = []llm.Message{{Role: "user", Content: chat.Msg}}
	}

	reply, attempts, err := generateWithRetry(ctx, c.provider, messages)
	latency := time.Since(start)
	if err != nil {
		log.Printf("ai-responder: all %d attempt(s) failed for message from %s: %v", attempts, chat.From, err)
		c.deliver(chat.From, fallbackReply)
		logRequest(requestLog{user: chat.From, provider: c.providerName, attempts: attempts, latency: latency, success: false, err: err})
		return
	}

	c.deliver(chat.From, reply)
	logRequest(requestLog{user: chat.From, provider: c.providerName, attempts: attempts, latency: latency, tokens: estimateTokens(reply), success: true})
}

func (c consumer) deliver(toUsername, text string) {
	if c.deliverer == nil {
		return
	}
	c.deliverer.Deliver(toUsername, text)
}

// StartConsumer builds the configured LLM provider and retriever, then
// consumes chat messages from Kafka, streaming a completion for each one
// back to the sender over their existing WebSocket connection. It blocks,
// matching kafka.StartKafkaConsumer's existing convention. If required
// configuration is missing, it logs that and returns without starting,
// leaving the rest of the backend unaffected.
func StartConsumer() {
	provider, err := llm.NewProviderFromEnv(llm.Options{})
	if err != nil {
		log.Printf("ai-responder: not starting: %v", err)
		return
	}
	providerName := strings.ToLower(strings.TrimSpace(os.Getenv("LLM_PROVIDER")))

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

	brokers := kafka.BrokersFromEnv()
	config := sarama.NewConfig()
	config.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	consumerGroup, err := sarama.NewConsumerGroup(brokers, GroupID, config)
	if err != nil {
		log.Printf("ai-responder: failed to create consumer group: %v", err)
		return
	}
	defer consumerGroup.Close()

	redisClient := connectRedis()
	handler := consumer{
		provider:     provider,
		providerName: providerName,
		retriever:    retriever,
		limiter:      newRedisRateLimiter(redisClient, rateLimitFromEnv()),
		deliverer:    queueDeliverer{redisClient: redisClient},
	}
	for {
		if err := consumerGroup.Consume(ctx, []string{kafka.ChatTopic}, handler); err != nil {
			log.Printf("ai-responder: consumer error: %v", err)
			return
		}
	}
}

// rateLimitFromEnv allows overriding the default per-user, per-minute AI
// request budget via AI_RESPONDER_RATE_LIMIT_PER_MINUTE.
func rateLimitFromEnv() int {
	if value := os.Getenv("AI_RESPONDER_RATE_LIMIT_PER_MINUTE"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			return parsed
		}
	}
	return defaultRateLimitPerMinute
}
