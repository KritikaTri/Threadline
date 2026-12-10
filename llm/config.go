package llm

import (
	"errors"
	"os"
	"strings"
)

func NewProviderFromEnv(options Options) (LLMProvider, error) {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("LLM_PROVIDER"))) {
	case "groq":
		return NewGroqProvider(os.Getenv("GROQ_API_KEY"), os.Getenv("GROQ_MODEL"), options)
	case "ollama":
		return NewOllamaProvider(os.Getenv("OLLAMA_BASE_URL"), os.Getenv("OLLAMA_MODEL"), options)
	default:
		return nil, errors.New("LLM_PROVIDER must be groq or ollama")
	}
}
