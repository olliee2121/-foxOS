package mcp

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestNotesMCPIntegration(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("integration test requires an unprivileged user")
	}
	binary := os.Getenv("OLFOX_MCP_NOTES_BINARY")
	if binary == "" {
		t.Skip("OLFOX_MCP_NOTES_BINARY not set")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	c, err := New(ServerConfig{ID: "notes", Name: "Notes", Command: binary, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	tools, err := c.Tools(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tools) != 3 {
		t.Fatalf("expected 3 notes tools, got %d", len(tools))
	}
	if _, err := c.Call(context.Background(), "create_note", map[string]any{"title": "Integration", "content": "first note"}, false); err == nil || !strings.Contains(err.Error(), "approval") {
		t.Fatalf("expected approval requirement, got %v", err)
	}
	createdRaw, err := c.Call(context.Background(), "create_note", map[string]any{"title": "Integration", "content": "first note"}, true)
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(createdRaw, &created); err != nil {
		t.Fatal(err)
	}
	if len(created.Content) != 1 {
		t.Fatalf("unexpected create result: %s", createdRaw)
	}
	var createdData struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(created.Content[0].Text), &createdData); err != nil {
		t.Fatal(err)
	}
	if createdData.ID == "" {
		t.Fatal("create result omitted note ID")
	}
	listRaw, err := c.Call(context.Background(), "list_notes", map[string]any{}, true)
	if err != nil {
		t.Fatal(err)
	}
	var listed struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(listRaw, &listed); err != nil {
		t.Fatal(err)
	}
	var listedData struct {
		Notes []struct {
			ID string `json:"id"`
		} `json:"notes"`
	}
	if len(listed.Content) != 1 {
		t.Fatalf("unexpected list result: %s", listRaw)
	}
	if err := json.Unmarshal([]byte(listed.Content[0].Text), &listedData); err != nil {
		t.Fatal(err)
	}
	if len(listedData.Notes) != 1 || listedData.Notes[0].ID != createdData.ID {
		t.Fatalf("note missing from listing: %s", listRaw)
	}
	readRaw, err := c.Call(context.Background(), "read_note", map[string]any{"id": createdData.ID}, true)
	if err != nil {
		t.Fatal(err)
	}
	var read struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(readRaw, &read); err != nil {
		t.Fatal(err)
	}
	if len(read.Content) != 1 || !strings.Contains(read.Content[0].Text, "first note") {
		t.Fatalf("unexpected read result: %s", readRaw)
	}
}
