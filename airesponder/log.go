package airesponder

import (
	"log"
	"time"
)

// requestLog captures one AI request's outcome for structured logging.
type requestLog struct {
	user        string
	provider    string
	rateLimited bool
	success     bool
	attempts    int
	tokens      int
	latency     time.Duration
	err         error
}

func logRequest(entry requestLog) {
	status := "success"
	if entry.rateLimited {
		status = "rate_limited"
	} else if !entry.success {
		status = "failure"
	}
	errMsg := ""
	if entry.err != nil {
		errMsg = entry.err.Error()
	}
	log.Printf(
		"ai_responder_request user=%q provider=%q status=%s attempts=%d tokens=%d latency_ms=%d error=%q",
		entry.user, entry.provider, status, entry.attempts, entry.tokens, entry.latency.Milliseconds(), errMsg,
	)
}

// estimateTokens is a cheap, dependency-free heuristic (~4 chars/token),
// matching the approximation used by the retrieval package.
func estimateTokens(text string) int {
	return len(text) / 4
}
