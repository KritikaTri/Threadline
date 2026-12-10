package airesponder

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// connectRedis establishes airesponder's own Redis connection for rate
// limiting and online-presence checks, independent of the online package
// (whose package-level init() requires a .env file in the process's
// working directory and would otherwise fire as an unwanted side effect of
// merely importing it, e.g. in tests). Returns nil if Redis isn't
// configured or reachable; callers must treat that as best-effort.
func connectRedis() *redis.Client {
	addr := os.Getenv("REDIS_ADDRESS")
	if addr == "" {
		log.Printf("ai-responder: REDIS_ADDRESS not set, rate limiting disabled")
		return nil
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("ai-responder: could not connect to Redis at %s, rate limiting disabled: %v", addr, err)
		return nil
	}
	return client
}
