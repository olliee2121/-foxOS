package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClientRequiresLoopback(t *testing.T) {
	for _, bad := range []string{"https://127.0.0.1:11434", "http://example.com:11434", "http://user@127.0.0.1:11434", "http://127.0.0.1:11434?x=1"} {
		if _, err := NewClient(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
	if _, err := NewClient("http://127.0.0.1:11434"); err != nil {
		t.Fatalf("loopback URL rejected: %v", err)
	}
}
func TestOllamaChat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req["stream"] != false {
			t.Fatal("expected non-streaming request")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"tiny","message":{"content":"hello from model"}}`))
	}))
	defer server.Close()
	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.Chat(context.Background(), "tiny", []Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "hello from model" {
		t.Fatalf("unexpected response %q", got.Content)
	}
}
func TestValidateMessagesRejectsUnknownRole(t *testing.T) {
	if err := validateMessages([]Message{{Role: "tool", Content: "bad"}}); err == nil {
		t.Fatal("expected invalid role")
	}
}
func TestPullProgress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/pull" {
			t.Fatal(r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		_, _ = w.Write([]byte("{\"status\":\"downloading\",\"total\":100,\"completed\":50}\n{\"status\":\"success\"}\n"))
	}))
	defer server.Close()
	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	err = client.Pull(context.Background(), "tiny", func(p PullProgress) {
		count++
		if strings.TrimSpace(p.Status) == "" {
			t.Error("empty status")
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("got %d updates", count)
	}
}
