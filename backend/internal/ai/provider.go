package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type LLMProvider interface {
	Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

type OpenAICompatibleProvider struct {
	APIKey  string
	Model   string
	BaseURL string
	Client  *http.Client
}

func NewProvider(apiKey, model string) LLMProvider {
	if apiKey == "" {
		return &FallbackProvider{}
	}
	if model == "" {
		model = "llama-3.3-70b-versatile"
	}
	return &OpenAICompatibleProvider{
		APIKey:  apiKey,
		Model:   model,
		BaseURL: "https://api.groq.com/openai/v1/chat/completions",
		Client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (p *OpenAICompatibleProvider) Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	payload := map[string]any{
		"model": p.Model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"temperature": 0.4,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+p.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("groq error (%d): %s", resp.StatusCode, parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("empty LLM response (status %d)", resp.StatusCode)
	}
	return parsed.Choices[0].Message.Content, nil
}

type FallbackProvider struct{}

func (f *FallbackProvider) Complete(_ context.Context, _ string, userPrompt string) (string, error) {
	return "AI response generated in offline/structured mode for: " + userPrompt, nil
}
