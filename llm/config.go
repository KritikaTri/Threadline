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
	case "gemini":
		return NewGeminiProvider(os.Getenv("GEMINI_BASE_URL"), os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL"), options)
	default:
		return nil, errors.New("LLM_PROVIDER must be groq or gemini")
	}
}
