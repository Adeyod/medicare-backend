package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type GeminiEmbedder struct {
	config Config
	client *http.Client
}

func NewGeminiEmbedder(config Config) *GeminiEmbedder {
	timeout := time.Duration(config.Timeout) * time.Second
	if timeout <= 0 {
		timeout = 120 * time.Second
	}

	return &GeminiEmbedder{
		config: config,
		client: &http.Client{Timeout: timeout},
	}
}

func (e *GeminiEmbedder) Provider() string {
	return "gemini"
}

func (e *GeminiEmbedder) Model() string {
	return e.config.Model
}

func (e *GeminiEmbedder) Embed(
	ctx context.Context,
	texts []string,
) ([][]float64, error) {

	if len(texts) == 0 {
		return nil, fmt.Errorf("no texts provided")
	}

	if e.config.APIKey == "" {
		return nil, fmt.Errorf("Gemini API key is required")
	}

	type content struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	}

	type embeddingRequest struct {
		Model   string  `json:"model"`
		Content content `json:"content"`
	}

	type batchRequest struct {
		Requests []embeddingRequest `json:"requests"`
	}

	payload := batchRequest{}

	for _, text := range texts {
		item := embeddingRequest{
			Model: "models/" + e.config.Model,
		}

		item.Content.Parts = append(
			item.Content.Parts,
			struct {
				Text string `json:"text"`
			}{Text: text},
		)

		payload.Requests = append(payload.Requests, item)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/" +
		url.PathEscape(e.config.Model) +
		":batchEmbedContents?key=" +
		url.QueryEscape(e.config.APIKey)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Gemini embedding request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return nil, fmt.Errorf(
			"Gemini returned status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	var result struct {
		Embeddings []struct {
			Values []float64 `json:"values"`
		} `json:"embeddings"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Embeddings) != len(texts) {
		return nil, fmt.Errorf("Gemini embedding count mismatch")
	}

	embeddings := make([][]float64, len(texts))

	for i, item := range result.Embeddings {
		if len(item.Values) == 0 {
			return nil, fmt.Errorf("Gemini returned an empty embedding")
		}

		embeddings[i] = item.Values
	}

	return embeddings, nil
}

var _ = strings.TrimSpace
