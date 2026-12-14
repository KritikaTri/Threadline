package kafka

import (
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/net/context"
)

// BrokersFromEnv returns the Kafka broker addresses to connect to, read as a
// comma-separated KAFKA_BROKERS env var (e.g. "kafka:29092" when running
// inside the docker-compose network, since "localhost:9092" only resolves
// from the host machine). Falls back to localhost:9092 if unset.
func BrokersFromEnv() []string {
	if raw := os.Getenv("KAFKA_BROKERS"); raw != "" {
		var brokers []string
		for _, part := range strings.Split(raw, ",") {
			if part = strings.TrimSpace(part); part != "" {
				brokers = append(brokers, part)
			}
		}
		if len(brokers) > 0 {
			return brokers
		}
	}
	return []string{"localhost:9092"}
}

func StartKafkaConsumer() {
	brokers := BrokersFromEnv()
	if err := InitProducer(brokers); err != nil {
		log.Fatalf("Failed to initialize Kafka producer: %s", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go ConsumeMessages(ctx, brokers, "user_event_group", []string{NotificationTopic, ActivityTopic, ChatTopic, FileTopic})

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop // Wait for a signal

	log.Println("Shutting down gracefully...")
	os.Exit(0)
	// cancel() called

}
