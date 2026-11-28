package ai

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

type KeyReader interface {
	Get(provider string) (string, error)
}

type CloudClient struct {
	Keys KeyReader
	HTTP *http.Client
}

func NewCloudClient(k KeyReader) *CloudClient {
	return &CloudClient{Keys: k, HTTP: &http.Client{Timeout: 90 * time.Second}}
}

func (c *CloudClient) Chat(ctx context.Context, provider, model string, messages []Message) (ChatResult, error) {
	if strings.TrimSpace(model) == "" || len(model) > 160 || strings.ContainsAny(model, "\r\n\x00") {
		return ChatResult{}, fmt.Errorf("choose a valid cloud model")
	}
	if err := validateMessages(messages); err != nil {
		return ChatResult{}, err
	}
	if c.Keys == nil {
		return ChatResult{}, fmt.Errorf("cloud key storage is unavailable")
	}
	key, err := c.Keys.Get(provider)
	if err != nil {
		return ChatResult{}, fmt.Errorf("no saved API key for %s: %w", provider, err)
	}
	var endpoint string
	var body any
	switch provider {
	case "openai":
		endpoint = "https://api.openai.com/v1/chat/completions"
		body = map[string]any{"model": model, "messages": messages, "stream": false}
	case "ollama-cloud":
		endpoint = "https://ollama.com/api/chat"
		body = map[string]any{"model": model, "messages": messages, "stream": false}
	case "anthropic":
		endpoint = "https://api.anthropic.com/v1/messages"
		var system strings.Builder
		var turns []map[string]string
		for _, m := range messages {
			if m.Role == "system" {
				system.WriteString(m.Content)
				continue
			}
			role := m.Role
			if role == "assistant" {
				role = "assistant"
			} else {
				role = "user"
			}
			turns = append(turns, map[string]string{"role": role, "content": m.Content})
		}
		body = map[string]any{"model": model, "max_tokens": 2048, "messages": turns, "system": system.String()}
	default:
		return ChatResult{}, fmt.Errorf("unsupported cloud provider")
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return ChatResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if provider == "anthropic" {
		req.Header.Set("x-api-key", key)
		req.Header.Set("anthropic-version", "2023-06-01")
	} else {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return ChatResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return ChatResult{}, fmt.Errorf("cloud provider returned %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	var result ChatResult
	if provider == "anthropic" {
		var out struct {
			Model   string `json:"model"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&out); err != nil {
			return result, err
		}
		result.Model = out.Model
		for _, p := range out.Content {
			if p.Type == "text" {
				result.Content += p.Text
			}
		}
	} else {
		var out struct {
			Model   string `json:"model"`
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&out); err != nil {
			return result, err
		}
		result.Model = out.Model
		if len(out.Choices) > 0 {
			result.Content = out.Choices[0].Message.Content
		} else {
			result.Content = out.Message.Content
		}
	}
	return result, nil
}
