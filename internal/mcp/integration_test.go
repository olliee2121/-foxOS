package mcp

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestModernEchoServerIntegration(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("integration test requires an unprivileged user")
	}
	binary := os.Getenv("OLFOX_MCP_ECHO_BINARY")
	if binary == "" {
		t.Skip("OLFOX_MCP_ECHO_BINARY not set")
	}
	c, err := New(ServerConfig{ID: "echo", Name: "Echo", Command: binary, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	tools, err := c.Tools(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tools) != 1 || tools[0].Name != "echo_text" {
		t.Fatalf("unexpected tools: %#v", tools)
	}
	if _, err := c.Call(context.Background(), "echo_text", map[string]any{"text": "hello"}, false); err == nil || !strings.Contains(err.Error(), "approval") {
		t.Fatalf("expected approval gate, got %v", err)
	}
	result, err := c.Call(context.Background(), "echo_text", map[string]any{"text": "hello from integration"}, true)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(result, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Content) != 1 || payload.Content[0].Text != "Echo: hello from integration" {
		t.Fatalf("unexpected result: %s", result)
	}
}
