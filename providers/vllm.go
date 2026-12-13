package providers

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

// VLLMProvider represents a self-hosted vLLM provider.
type VLLMProvider struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

// VLLMRequest represents the chat completion request.
type VLLMRequest struct {
	Model    string         `json:"model"`
	Messages []VLLMMessage  `json:"messages"`
	Stream   bool           `json:"stream"`
}

// VLLMMessage represents a chat message.
type VLLMMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// VLLMResponse represents the API response.
type VLLMResponse struct {
	Choices []struct {
		Message VLLMMessage `json:"message"`
	} `json:"choices"`
}

// NewVLLMProvider creates a new vLLM provider.
func NewVLLMProvider(baseURL, apiKey string) *VLLMProvider {
	return &VLLMProvider{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Client: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// Generate sends a prompt to the vLLM server.
func (p *VLLMProvider) Generate(
	ctx context.Context,
	model string,
	prompt string,
) (string, error) {

	if strings.TrimSpace(model) == "" {
		return "", fmt.Errorf("model cannot be empty")
	}

	if strings.TrimSpace(prompt) == "" {
		return "", fmt.Errorf("prompt cannot be empty")
	}

	if p.BaseURL == "" {
		return "", fmt.Errorf("vLLM base URL is missing")
	}

	payload := VLLMRequest{
		Model: model,
		Messages: []VLLMMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Stream: false,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		p.BaseURL+"/chat/completions",
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	if p.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.APIKey)
	}

	resp, err := p.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("vLLM connection failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errorBody, _ := io.ReadAll(
			io.LimitReader(resp.Body, 4096),
		)

		return "", fmt.Errorf(
			"vLLM API error: status %d: %s",
			resp.StatusCode,
			string(errorBody),
		)
	}

	var result VLLMResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode vLLM response: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("vLLM returned no response choices")
	}

	return result.Choices[0].Message.Content, nil
}
