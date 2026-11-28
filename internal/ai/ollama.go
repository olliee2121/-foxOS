package ai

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

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Model struct {
	Name       string `json:"name"`
	ModifiedAt string `json:"modified_at,omitempty"`
	Size       int64  `json:"size,omitempty"`
}

type ChatResult struct {
	Content string `json:"content"`
	Model   string `json:"model"`
}

type PullProgress struct {
	Status    string `json:"status"`
	Digest    string `json:"digest,omitempty"`
	Total     int64  `json:"total,omitempty"`
	Completed int64  `json:"completed,omitempty"`
}

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func NewClient(base string) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("Ollama must use a plain loopback HTTP URL")
	}
	host := strings.ToLower(u.Hostname())
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return nil, fmt.Errorf("Ollama endpoint must be loopback-only")
	}
	if u.Port() == "" {
		return nil, fmt.Errorf("Ollama URL must include an explicit port")
	}
	return &Client{BaseURL: strings.TrimRight(base, "/"), HTTP: &http.Client{Timeout: 4 * time.Minute}}, nil
}

func (c *Client) Models(ctx context.Context) ([]Model, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Ollama returned %s", resp.Status)
	}
	var out struct {
		Models []Model `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return nil, err
	}
	if len(out.Models) > 500 {
		return nil, fmt.Errorf("Ollama returned an unreasonable number of models")
	}
	return out.Models, nil
}

func validateMessages(messages []Message) error {
	if len(messages) == 0 || len(messages) > 80 {
		return fmt.Errorf("message history must contain 1 to 80 messages")
	}
	for _, m := range messages {
		if m.Role != "user" && m.Role != "assistant" && m.Role != "system" {
			return fmt.Errorf("unsupported message role")
		}
		if len(m.Content) > 32000 {
			return fmt.Errorf("message is too long")
		}
	}
	return nil
}

func (c *Client) Chat(ctx context.Context, model string, messages []Message) (ChatResult, error) {
	if strings.TrimSpace(model) == "" {
		return ChatResult{}, fmt.Errorf("select an installed model first")
	}
	if len(model) > 160 || strings.ContainsAny(model, "\r\n\x00") {
		return ChatResult{}, fmt.Errorf("invalid model name")
	}
	if err := validateMessages(messages); err != nil {
		return ChatResult{}, err
	}
	payload := map[string]any{"model": model, "messages": messages, "stream": false}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/chat", bytes.NewReader(b))
	if err != nil {
		return ChatResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return ChatResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return ChatResult{}, fmt.Errorf("Ollama chat failed: %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	var out struct {
		Model   string `json:"model"`
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&out); err != nil {
		return ChatResult{}, err
	}
	return ChatResult{Content: out.Message.Content, Model: out.Model}, nil
}

// Pull downloads a model using Ollama's newline-delimited progress response.
// A caller should supply a long-lived context and report progress to the user.
func (c *Client) Pull(ctx context.Context, model string, progress func(PullProgress)) error {
	model = strings.TrimSpace(model)
	if model == "" || len(model) > 160 || strings.ContainsAny(model, "\r\n\x00") {
		return fmt.Errorf("invalid model name")
	}
	b, _ := json.Marshal(map[string]any{"model": model, "stream": true})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/pull", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("Ollama pull failed: %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	dec := json.NewDecoder(io.LimitReader(resp.Body, 32<<20))
	for {
		var p PullProgress
		if err := dec.Decode(&p); err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("read Ollama pull progress: %w", err)
		}
		if progress != nil {
			progress(p)
		}
	}
}
