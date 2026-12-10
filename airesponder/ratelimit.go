package airesponder

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// defaultRateLimitPerMinute is the number of AI requests a single user may
// trigger per rolling minute before being rate limited.
const defaultRateLimitPerMinute = 10

const rateLimitWindow = time.Minute

// rateLimiter lets tests substitute a fake in place of the real,
// Redis-backed limiter.
type rateLimiter interface {
	// Allow reports whether username may make another AI request right now.
	Allow(ctx context.Context, username string) (bool, error)
}

// redisRateLimiter implements a fixed-window per-user counter in Redis:
// INCR the window's key, and on the first request in a window set it to
// expire after the window so it resets automatically.
type redisRateLimiter struct {
	client *redis.Client
	limit  int
	window time.Duration
}

func newRedisRateLimiter(client *redis.Client, limit int) rateLimiter {
	return redisRateLimiter{client: client, limit: limit, window: rateLimitWindow}
}

func (r redisRateLimiter) Allow(ctx context.Context, username string) (bool, error) {
	if r.client == nil {
		return true, errors.New("redis client not initialized")
	}

	key := "ai_responder:rate:" + username
	count, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return true, err
	}
	if count == 1 {
		if err := r.client.Expire(ctx, key, r.window).Err(); err != nil {
			log.Printf("ai-responder: failed to set rate limit expiry for %s: %v", username, err)
		}
	}

	return count <= int64(r.limit), nil
}
