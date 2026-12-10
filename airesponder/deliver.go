package airesponder

import (
	"context"
	"log"
	"time"

	"github.com/KritikaTri/streak/kafka"
	"github.com/KritikaTri/streak/models"
	"github.com/KritikaTri/streak/msgqueue"
	"github.com/redis/go-redis/v9"
)

// AIUsername identifies AI-generated replies so they're filtered out of the
// trigger loop (see shouldRespond) and recognizable to clients like any
// other sender.
const AIUsername = "AIAssistant"

// onlineUsersKey mirrors the online package's own Redis set name so the
// presence check below sees the same data without importing that package.
const onlineUsersKey = "online_users"

// replyDeliverer lets tests substitute a fake in place of the real,
// infrastructure-backed delivery path.
type replyDeliverer interface {
	Deliver(toUsername, text string)
}

// queueDeliverer sends a reply back through exactly the same path normal
// chat messages use: persisted via Kafka's chat topic, pushed to the
// recipient's RabbitMQ queue (which their live WebSocket connection drains
// via ws.ConsumeMessages), and a notification event if they're online.
// This mirrors ws.deliverMessageToUser/sendMessageToQueue.
type queueDeliverer struct {
	redisClient *redis.Client
}

func (d queueDeliverer) Deliver(toUsername, text string) {
	reply := &models.Chat{
		From:      AIUsername,
		To:        toUsername,
		Msg:       text,
		Timestamp: time.Now().Unix(),
	}

	replyEvent := models.ChatEvent{Type: kafka.ChatMsgType, ChatMsg: reply}
	if err := kafka.ProduceEventToKafka(kafka.ChatTopic, replyEvent); err != nil {
		log.Printf("ai-responder: failed to persist reply to %s: %v", toUsername, err)
	}

	if err := msgqueue.Publish(toUsername, reply); err != nil {
		log.Printf("ai-responder: failed to queue reply for %s: %v", toUsername, err)
		return
	}

	if d.redisClient != nil && d.redisClient.SIsMember(context.Background(), onlineUsersKey, toUsername).Val() {
		notification := models.Notification{
			Type:     kafka.NotificationMsgType,
			Username: toUsername,
			Message:  "You have a new message from " + AIUsername,
		}
		if err := kafka.ProduceEventToKafka(kafka.NotificationTopic, notification); err != nil {
			log.Printf("ai-responder: failed to produce notification for %s: %v", toUsername, err)
		}
	}
}
