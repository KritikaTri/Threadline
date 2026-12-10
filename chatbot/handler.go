package chatbot

import "errors"

var ErrNotConnected = errors.New("chatbot LLM provider is not connected to the chat flow")

func ChatbotHandler(query string, sessionID string) (string, error) {
	return "", ErrNotConnected
}
