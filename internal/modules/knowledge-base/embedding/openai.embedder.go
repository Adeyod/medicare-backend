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

type OpenAIEmbedder struct {
	config Config
	client *http.Client
}

func NewOpenAIEmbedder(config Config) *OpenAIEmbedder {
	timeout := time.Duration(config.Timeout) * time.Second
	if timeout <= 0 {
		timeout = 120 * time.Second
	}

	return &OpenAIEmbedder{
		config: config,
		client: &http.Client{Timeout: timeout},
	}
}

func (e *OpenAIEmbedder) Provider() string {
	return "openai-compatible"
}

func (e *OpenAIEmbedder) Model() string {
	return e.config.Model
}

func (e *OpenAIEmbedder) Embed(
	ctx context.Context,
	texts []string,
) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("no texts provided")
	}

	if e.config.APIKey == "" {
		return nil, fmt.Errorf("embedding API key is required")
	}

	payload := map[string]any{
		"model": e.config.Model,
		"input": texts,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	baseURL := strings.TrimRight(e.config.BaseURL, "/")

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		baseURL+"/embeddings",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.config.APIKey)

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedding API request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return nil, fmt.Errorf(
			"embedding API returned status %d: %s",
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
		return nil, err
	}

	if len(result.Data) != len(texts) {
		return nil, fmt.Errorf("embedding count mismatch")
	}

	embeddings := make([][]float64, len(texts))
	seen := make([]bool, len(texts))

	for _, item := range result.Data {
		if item.Index < 0 || item.Index >= len(texts) {
			return nil, fmt.Errorf("invalid embedding index")
		}

		if seen[item.Index] || len(item.Embedding) == 0 {
			return nil, fmt.Errorf("invalid embedding response")
		}

		embeddings[item.Index] = item.Embedding
		seen[item.Index] = true
	}

	for _, exists := range seen {
		if !exists {
			return nil, fmt.Errorf("missing embedding result")
		}
	}

	return embeddings, nil
}
