package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultsValidate(t *testing.T) {
	if err := Validate(Defaults()); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
}
func TestRejectRemoteOllama(t *testing.T) {
	s := Defaults()
	s.OllamaURL = "http://192.0.2.10:11434"
	if err := Validate(s); err == nil {
		t.Fatal("expected remote Ollama URL to be rejected")
	}
}
func TestRejectDuplicateMCPIDs(t *testing.T) {
	s := Defaults()
	s.MCPServers = []MCPServer{{ID: "files", Name: "One", Command: "/usr/bin/node"}, {ID: "files", Name: "Two", Command: "/usr/bin/python3"}}
	if err := Validate(s); err == nil {
		t.Fatal("expected duplicate IDs to be rejected")
	}
}
func TestSaveLoadPrivateConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	s := Defaults()
	s.DefaultModel = "qwen2.5:3b"
	if err := Save(s); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultModel != s.DefaultModel {
		t.Fatalf("got model %q", got.DefaultModel)
	}
	st, err := os.Stat(filepath.Join(dir, "olfoxos", "ai-assistant", FileName))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0600 {
		t.Fatalf("config permissions = %o, want 600", st.Mode().Perm())
	}
}
