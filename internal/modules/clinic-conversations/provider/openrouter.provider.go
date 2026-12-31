package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	clinagentschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/schema"
)

type OpenRouterProvider struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewOpenRouterProvider(
	baseURL string,
	apiKey string,
	timeout time.Duration,
) *OpenRouterProvider {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")

	if baseURL == "" {
		baseURL = "https://openrouter.ai/api/v1"
	}

	if timeout <= 0 {
		timeout = 90 * time.Second
	}

	return &OpenRouterProvider{
		baseURL: baseURL,
		apiKey:  strings.TrimSpace(apiKey),
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

type openRouterRequest struct {
	Model          string              `json:"model"`
	Messages       []openRouterMessage `json:"messages"`
	Temperature    float64             `json:"temperature"`
	MaxTokens      int                 `json:"max_tokens"`
	Stream         bool                `json:"stream"`
	ResponseFormat openRouterFormat    `json:"response_format"`
}

type openRouterFormat struct {
	Type string `json:"type"`
}

type openRouterMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openRouterResponse struct {
	Choices []struct {
		Message openRouterMessage `json:"message"`
	} `json:"choices"`

	Error *struct {
		Message string `json:"message"`
		Code    any    `json:"code"`
	} `json:"error"`
}

func (provider *OpenRouterProvider) Generate(
	ctx context.Context,
	agent *clinagentschema.ClinicAgent,
	messages []ChatMessage,
) (string, error) {
	if agent == nil {
		return "", fmt.Errorf("AI agent is required")
	}

	if provider.apiKey == "" {
		return "", fmt.Errorf("OpenRouter API key is not configured")
	}

	if strings.TrimSpace(agent.Model) == "" {
		return "", fmt.Errorf("AI model is not configured")
	}

	requestMessages := make([]openRouterMessage, 0, len(messages))

	for _, message := range messages {
		role := strings.ToLower(strings.TrimSpace(message.Role))

		if role != "system" && role != "user" && role != "assistant" {
			continue
		}

		requestMessages = append(requestMessages, openRouterMessage{
			Role:    role,
			Content: message.Content,
		})
	}

	if len(requestMessages) == 0 {
		return "", fmt.Errorf("OpenRouter requires at least one message")
	}

	payload := openRouterRequest{
		Model:       strings.TrimSpace(agent.Model),
		Messages:    requestMessages,
		Temperature: agent.Temperature,
		MaxTokens:   agent.MaxTokens,
		Stream:      false,
		ResponseFormat: openRouterFormat{
			Type: "json_object",
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal OpenRouter request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		provider.baseURL+"/chat/completions",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("create OpenRouter request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+provider.apiKey)
	req.Header.Set("HTTP-Referer", "https://medicare.com")
	req.Header.Set("X-Title", "MediCare Clinic")

	response, err := provider.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("OpenRouter request failed: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 2*1024*1024))
	if err != nil {
		return "", fmt.Errorf("read OpenRouter response: %w", err)
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf(
			"OpenRouter returned HTTP %d: %s",
			response.StatusCode,
			strings.TrimSpace(string(responseBody)),
		)
	}

	var result openRouterResponse

	if err := json.Unmarshal(responseBody, &result); err != nil {
		return "", fmt.Errorf("decode OpenRouter response: %w", err)
	}

	if result.Error != nil {
		return "", fmt.Errorf("OpenRouter error: %s", result.Error.Message)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("OpenRouter returned no completion choices")
	}

	content := strings.TrimSpace(result.Choices[0].Message.Content)

	if content == "" {
		return "", fmt.Errorf("OpenRouter returned an empty response")
	}

	return content, nil
}