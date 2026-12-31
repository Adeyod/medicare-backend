package embedding

import (
	"fmt"
	"strings"
)

func NewEmbedder(config Config) (Embedder, error) {
	config.Provider = strings.ToLower(strings.TrimSpace(config.Provider))

	if config.Model == "" {
		return nil, fmt.Errorf("embedding model is required")
	}

	switch config.Provider {

	case "openrouter":
		if config.BaseURL == "" {
			return nil, fmt.Errorf("Open router base URL is required.")
		}

		if config.APIKey == "" {
			return nil, fmt.Errorf("OpenRouter API key is required")
		}
		return NewOpenRouterCompatibleEmbedder(config), nil

	case "ollama":
		if config.BaseURL == "" {
			return nil, fmt.Errorf("Ollama base URL is required")
		}

		return NewOllamaEmbedder(config), nil

	case "openai":
		if config.APIKey == "" {
			return nil, fmt.Errorf("OpenAI API key is required")
		}

		if config.BaseURL == "" {
			config.BaseURL = "https://api.openai.com/v1"
		}

		return NewOpenAIEmbedder(config), nil

	case "openai-compatible":
		if config.BaseURL == "" {
			return nil, fmt.Errorf("embedding provider base URL is required")
		}

		if config.APIKey == "" {
			return nil, fmt.Errorf("embedding provider API key is required")
		}

		return NewOpenAIEmbedder(config), nil

	case "gemini":
		if config.APIKey == "" {
			return nil, fmt.Errorf("Gemini API key is required")
		}

		return NewGeminiEmbedder(config), nil

	default:
		return nil, fmt.Errorf(
			"unsupported embedding provider: %s",
			config.Provider,
		)
	}
}
