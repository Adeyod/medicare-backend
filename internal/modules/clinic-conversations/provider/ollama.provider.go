package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	clinagentschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/schema"
)

type OllamaProvider struct {
	baseURL string
	client  *http.Client
}

func NewOllamaProvider(baseURL string) *OllamaProvider {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")

	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	return &OllamaProvider{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

type ollamaRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
	Format   string          `json:"format"`
	Options  ollamaOptions   `json:"options"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaOptions struct {
	Temperature float64 `json:"temperature"`
	NumPredict  int     `json:"num_predict"`
}

type ollamaResponse struct {
	Message ollamaMessage `json:"message"`
	Error   string        `json:"error"`
}

func (provider *OllamaProvider) Generate(
	ctx context.Context,
	agent *clinagentschema.ClinicAgent,
	messages []ChatMessage,
) (string, error) {
	if agent == nil {
		return "", fmt.Errorf("AI agent is required")
	}

	if strings.TrimSpace(agent.Model) == "" {
		return "", fmt.Errorf("AI model is not configured")
	}

	requestMessages := make([]ollamaMessage, 0, len(messages))

	for _, message := range messages {
		role := strings.ToLower(strings.TrimSpace(message.Role))

		if role != "system" && role != "user" && role != "assistant" {
			continue
		}

		requestMessages = append(requestMessages, ollamaMessage{
			Role:    role,
			Content: message.Content,
		})
	}

	if len(requestMessages) == 0 {
		return "", fmt.Errorf("Ollama requires at least one message")
	}

	payload := ollamaRequest{
		Model:    agent.Model,
		Messages: requestMessages,
		Stream:   false,
		Format:   "json",
		Options: ollamaOptions{
			Temperature: agent.Temperature,
			NumPredict:  agent.MaxTokens,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal Ollama request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		provider.baseURL+"/api/chat",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("create Ollama request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	response, err := provider.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Ollama request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("Ollama returned HTTP status %d", response.StatusCode)
	}

	var result ollamaResponse

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode Ollama response: %w", err)
	}

	if result.Error != "" {
		return "", fmt.Errorf("Ollama error: %s", result.Error)
	}

	content := strings.TrimSpace(result.Message.Content)

	if content == "" {
		return "", fmt.Errorf("Ollama returned an empty response")
	}

	return content, nil
}
