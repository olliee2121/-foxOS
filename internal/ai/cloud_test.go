package ai

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fakeKeys struct{ value string }

func (f fakeKeys) Get(provider string) (string, error) {
	if f.value == "" {
		return "", io.EOF
	}
	return f.value, nil
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCloudOpenAIRequestUsesStoredKey(t *testing.T) {
	c := NewCloudClient(fakeKeys{value: "test-secret"})
	c.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://api.openai.com/v1/chat/completions" {
			t.Fatalf("unexpected endpoint %s", r.URL)
		}
		if r.Header.Get("Authorization") != "Bearer test-secret" {
			t.Fatal("authorization header missing")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"model":"test-model","choices":[{"message":{"content":"cloud response"}}]}`)), Header: make(http.Header)}, nil
	})
	got, err := c.Chat(context.Background(), "openai", "test-model", []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "cloud response" {
		t.Fatalf("got %q", got.Content)
	}
}
func TestCloudAnthropicResponse(t *testing.T) {
	c := NewCloudClient(fakeKeys{value: "test-secret"})
	c.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("x-api-key") != "test-secret" {
			t.Fatal("anthropic key header missing")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"model":"claude-test","content":[{"type":"text","text":"hello"}]}`)), Header: make(http.Header)}, nil
	})
	got, err := c.Chat(context.Background(), "anthropic", "claude-test", []Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "hello" {
		t.Fatalf("got %q", got.Content)
	}
}
func TestCloudMissingKeyDoesNotRequest(t *testing.T) {
	c := NewCloudClient(fakeKeys{})
	c.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Fatal("request should not be sent without a key")
		return nil, nil
	})
	if _, err := c.Chat(context.Background(), "openai", "x", []Message{{Role: "user", Content: "hi"}}); err == nil {
		t.Fatal("expected missing key error")
	}
}
