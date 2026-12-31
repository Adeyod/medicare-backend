package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OpenRouterEmbedder struct {
	config Config
	client *http.Client
}

func NewOpenRouterCompatibleEmbedder(config Config) *OpenRouterEmbedder {
	timeout := time.Duration(config.Timeout) * time.Second

	if timeout <= 0 {
		timeout = 120 * time.Second
	}

	return &OpenRouterEmbedder{
		config: config,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (e *OpenRouterEmbedder) Provider() string {
	return "openrouter"
}

func (e *OpenRouterEmbedder) Model() string {
	return e.config.Model
}

func (e *OpenRouterEmbedder) Embed(
	ctx context.Context,
	texts []string,
) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("no texts provided for embedding")
	}

	if strings.TrimSpace(e.config.APIKey) == "" {
		return nil, fmt.Errorf("OpenRouter API key is required")
	}

	if strings.TrimSpace(e.config.Model) == "" {
		return nil, fmt.Errorf("OpenRouter embedding model is required")
	}

	if strings.TrimSpace(e.config.BaseURL) == "" {
		return nil, fmt.Errorf("OpenRouter base URL is required.")
	}

	payload := map[string]any{
		"model": e.config.Model,
		"input": texts,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshall OpenRouter embedding request: %w", err)
	}

	baseURL := strings.TrimRight(e.config.BaseURL, "/")

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		baseURL+"/embeddings",
		bytes.NewReader(body),
	)

	if err != nil {
		return nil, fmt.Errorf("create OpenRouter embedding request: %w", err)
	}

	// req.Header.Set("Content-Type", "application/json")
	// req.Header.Set("Authentication", "Bearer "+e.config.APIKey)

	req.Header.Set("Authorization", "Bearer "+e.config.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenRouter embedding request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return nil, fmt.Errorf(
			"OpenRouter embedding API returned status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	var result struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf(
			"decode OpenRouter embedding response: %w", err,
		)
	}

	if len(result.Data) != len(texts) {
		return nil, fmt.Errorf(
			"OpenRouter embedding count mismatch: expected %d, received %d",
			len(texts),
			len(result.Data),
		)
	}

	embeddings := make([][]float64, len(texts))
	seen := make([]bool, len(texts))

	for _, item := range result.Data {
		if item.Index < 0 || item.Index >= len(texts) {
			return nil, fmt.Errorf("invalid OpenRouter embedding index")
		}

		if seen[item.Index] || len(item.Embedding) == 0 {
			return nil, fmt.Errorf("invalid OpenRouter embedding response")
		}

		embeddings[item.Index] = item.Embedding
		seen[item.Index] = true
	}

	for _, exists := range seen {
		if !exists {
			return nil, fmt.Errorf("missing OpenRouter embedding result")
		}
	}

	return embeddings, nil
}
