package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv        string
	AppPort       string
	MongoURI      string
	MongoDatabase string

	JWTSecret       string
	RedisURL        string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	SMTPHost      string
	SMTPPort      string
	SMTPUsername  string
	SMTPPassword  string
	SMTPFromEmail string
	SMTPFromName  string

	ResendAPIKey    string
	ResendFromEmail string
	ResendFromName  string

	OllamaBaseURL string

	OpenRouterAPIKey  string
	OpenRouterBaseURL string
	OpenRouterTimeout time.Duration

	EmbeddingProvider string
	EmbeddingTimeout  time.Duration

	OllamaEmbeddingModel   string
	OllamaEmbeddingBaseURL string

	OpenAIEmbeddingModel   string
	OpenAIEmbeddingBaseURL string
	OpenAIEmbeddingAPIKey  string

	GeminiEmbeddingModel  string
	GeminiEmbeddingAPIKey string

	OpenRouterEmbeddingModel   string
	OpenRouterEmbeddingBaseURL string
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("load environment variables: %w", err)
	}

	accessTokenTTL, err := time.ParseDuration(
		os.Getenv("ACCESS_TOKEN_TTL"),
	)
	if err != nil {
		return nil, fmt.Errorf("parse ACCESS_TOKEN_TTL: %w", err)
	}

	refreshTokenTTL, err := time.ParseDuration(
		os.Getenv("REFRESH_TOKEN_TTL"),
	)
	if err != nil {
		return nil, fmt.Errorf("parse REFRESH_TOKEN_TTL: %w", err)
	}

	ollamaBaseURL := strings.TrimSpace(
		os.Getenv("OLLAMA_BASE_URL"),
	)
	if ollamaBaseURL == "" {
		ollamaBaseURL = "http://localhost:11434"
	}

	openRouterBaseURL := strings.TrimSpace(
		os.Getenv("OPEN_ROUTER_BASE_URL"),
	)
	if openRouterBaseURL == "" {
		openRouterBaseURL = "https://openrouter.ai/api/v1"
	}

	openRouterTimeout := 90 * time.Second

	timeoutValue := strings.TrimSpace(
		os.Getenv("OPEN_ROUTER_TIMEOUT"),
	)
	if timeoutValue != "" {
		openRouterTimeout, err = time.ParseDuration(timeoutValue)
		if err != nil {
			return nil, fmt.Errorf("parse OPEN_ROUTER_TIMEOUT: %w", err)
		}

		if openRouterTimeout <= 0 {
			return nil, fmt.Errorf(
				"OPEN_ROUTER_TIMEOUT must be greater than zero",
			)
		}
	}

	embeddingProvider := strings.ToLower(
		strings.TrimSpace(os.Getenv("EMBEDDING_PROVIDER")),
	)

	if embeddingProvider == "" {
		embeddingProvider = "openrouter"
	}

	embeddingTimeout := 120 * time.Second

	embeddingTimeoutValue := strings.TrimSpace(
		os.Getenv("EMBEDDING_TIMEOUT"),
	)

	if embeddingTimeoutValue != "" {
		embeddingTimeout, err = time.ParseDuration(
			embeddingTimeoutValue,
		)

		if err != nil {
			return nil, fmt.Errorf("parse EMBEDDING_TIMEOUT: %w", err)
		}

		if embeddingTimeout <= 0 {
			return nil, fmt.Errorf(
				"EMBEDDING_TIMEOUT must be greater than zero",
			)
		}
	}

	ollamaEmbeddingBaseURL := strings.TrimSpace(
		os.Getenv("OLLAMA_EMBEDDING_BASE_URL"),
	)

	if ollamaEmbeddingBaseURL == "" {
		ollamaEmbeddingBaseURL = ollamaBaseURL
	}

	openAIEmbeddingBaseURL := strings.TrimSpace(
		os.Getenv("OPENAI_EMBEDDING_BASE_URL"),
	)

	if openAIEmbeddingBaseURL == "" {
		openAIEmbeddingBaseURL = "https://api.openai.com/v1"
	}

	openRouterEmbeddingModel := strings.TrimSpace(
		os.Getenv("OPEN_ROUTER_EMBEDDING_MODEL"),
	)

	if openRouterEmbeddingModel == "" {
		openRouterEmbeddingModel = "openai/text-embedding-3-small"
	}

	openRouterEmbeddingBaseURL := strings.TrimSpace(
		os.Getenv("OPEN_ROUTER_EMBEDDING_BASE_URL"),
	)

	if openRouterEmbeddingBaseURL == "" {
		openRouterEmbeddingBaseURL = openRouterBaseURL
	}

	return &Config{
		AppEnv:        os.Getenv("APP_ENV"),
		AppPort:       os.Getenv("APP_PORT"),
		MongoURI:      os.Getenv("MONGO_URI"),
		MongoDatabase: os.Getenv("MONGO_DATABASE"),

		JWTSecret: os.Getenv("JWT_SECRET"),
		RedisURL:  os.Getenv("REDIS_URL"),

		AccessTokenTTL:  accessTokenTTL,
		RefreshTokenTTL: refreshTokenTTL,

		SMTPHost:      os.Getenv("SMTP_HOST"),
		SMTPPort:      os.Getenv("SMTP_PORT"),
		SMTPUsername:  os.Getenv("SMTP_USERNAME"),
		SMTPPassword:  os.Getenv("SMTP_PASSWORD"),
		SMTPFromEmail: os.Getenv("SMTP_FROM_EMAIL"),
		SMTPFromName:  os.Getenv("SMTP_FROM_NAME"),

		ResendAPIKey:    os.Getenv("RESEND_API_KEY"),
		ResendFromEmail: os.Getenv("RESEND_FROM_EMAIL"),
		ResendFromName:  os.Getenv("RESEND_FROM_NAME"),

		OllamaBaseURL: ollamaBaseURL,

		OpenRouterAPIKey:  strings.TrimSpace(os.Getenv("OPEN_ROUTER_API_KEY")),
		OpenRouterBaseURL: openRouterBaseURL,
		OpenRouterTimeout: openRouterTimeout,

		EmbeddingProvider: embeddingProvider,
		EmbeddingTimeout:  embeddingTimeout,

		OllamaEmbeddingModel: strings.TrimSpace(
			os.Getenv("OLLAMA_EMBEDDING_MODEL"),
		),
		OllamaEmbeddingBaseURL: ollamaEmbeddingBaseURL,

		OpenAIEmbeddingModel: strings.TrimSpace(
			os.Getenv("OPENAI_EMBEDDING_MODEL"),
		),
		OpenAIEmbeddingBaseURL: openAIEmbeddingBaseURL,
		OpenAIEmbeddingAPIKey: strings.TrimSpace(
			os.Getenv("OPENAI_EMBEDDING_API_KEY"),
		),

		GeminiEmbeddingModel: strings.TrimSpace(
			os.Getenv("GEMINI_EMBEDDING_MODEL"),
		),
		GeminiEmbeddingAPIKey: strings.TrimSpace(
			os.Getenv("GEMINI_EMBEDDING_API_KEY"),
		),

		OpenRouterEmbeddingModel:   openRouterEmbeddingModel,
		OpenRouterEmbeddingBaseURL: openRouterEmbeddingBaseURL,
	}, nil
}
