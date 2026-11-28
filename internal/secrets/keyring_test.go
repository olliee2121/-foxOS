package secrets

import "testing"

func TestMemoryKeyStore(t *testing.T) {
	m := &Memory{}
	if err := m.Store("openai", "secret-value"); err != nil {
		t.Fatal(err)
	}
	got, err := m.Get("openai")
	if err != nil || got != "secret-value" {
		t.Fatalf("get = %q, %v", got, err)
	}
	if !m.Has("openai") {
		t.Fatal("expected key")
	}
	if err := m.Delete("openai"); err != nil {
		t.Fatal(err)
	}
	if m.Has("openai") {
		t.Fatal("key should be removed")
	}
}
func TestRejectUnsupportedProvider(t *testing.T) {
	m := &Memory{}
	if err := m.Store("custom", "secret"); err == nil {
		t.Fatal("expected provider rejection")
	}
}
