package chatbot

import (
	"errors"
	"testing"
)

func TestChatbotHandlerNotConnected(test *testing.T) {
	response, err := ChatbotHandler("hello", "session")
	if response != "" || !errors.Is(err, ErrNotConnected) {
		test.Fatalf("ChatbotHandler() = %q, %v; want empty response and ErrNotConnected", response, err)
	}
}
