package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const FileName = "settings.json"

type MCPServer struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
	Enabled bool     `json:"enabled"`
}

type Settings struct {
	SchemaVersion   int         `json:"schema_version"`
	DefaultProvider string      `json:"default_provider"`
	DefaultModel    string      `json:"default_model"`
	OllamaURL       string      `json:"ollama_url"`
	Theme           string      `json:"theme"`
	MCPServers      []MCPServer `json:"mcp_servers"`
}

func Defaults() Settings {
	return Settings{SchemaVersion: 1, DefaultProvider: "local", OllamaURL: "http://127.0.0.1:11434", Theme: "system", MCPServers: []MCPServer{}}
}

func ConfigDir() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	if !filepath.IsAbs(base) {
		return "", fmt.Errorf("XDG_CONFIG_HOME must be absolute")
	}
	return filepath.Join(base, "olfoxos", "ai-assistant"), nil
}

func Load() (Settings, error) {
	dir, err := ConfigDir()
	if err != nil {
		return Settings{}, err
	}
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(b, &s); err != nil {
		return Settings{}, fmt.Errorf("parse settings: %w", err)
	}
	if s.SchemaVersion != 1 {
		return Settings{}, fmt.Errorf("unsupported settings schema %d", s.SchemaVersion)
	}
	if s.OllamaURL == "" {
		s.OllamaURL = "http://127.0.0.1:11434"
	}
	if err := Validate(s); err != nil {
		return Settings{}, err
	}
	return s, nil
}

func Save(s Settings) error {
	if err := Validate(s); err != nil {
		return err
	}
	dir, err := ConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, FileName)
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(b); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err = f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err = os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func Validate(s Settings) error {
	if s.SchemaVersion != 1 {
		return fmt.Errorf("schema_version must be 1")
	}
	if s.DefaultProvider != "local" && s.DefaultProvider != "openai" && s.DefaultProvider != "anthropic" && s.DefaultProvider != "ollama-cloud" {
		return fmt.Errorf("unsupported default_provider")
	}
	if s.DefaultModel != "" && (len(s.DefaultModel) > 160 || strings.ContainsAny(s.DefaultModel, "\r\n\x00")) {
		return fmt.Errorf("invalid default_model")
	}
	u, err := url.Parse(s.OllamaURL)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return fmt.Errorf("Ollama must use a plain loopback HTTP URL")
	}
	host := strings.ToLower(u.Hostname())
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return fmt.Errorf("Ollama must use a loopback URL")
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("Ollama URL must include a valid port")
	}
	if s.Theme != "system" && s.Theme != "light" && s.Theme != "dark" {
		return fmt.Errorf("theme must be system, light or dark")
	}
	if len(s.MCPServers) > 16 {
		return fmt.Errorf("at most 16 MCP servers may be configured")
	}
	seen := map[string]bool{}
	for _, m := range s.MCPServers {
		if m.ID == "" || len(m.ID) > 48 || strings.ContainsAny(m.ID, "/\\\r\n\x00") {
			return fmt.Errorf("invalid MCP server id")
		}
		if seen[m.ID] {
			return fmt.Errorf("duplicate MCP server id %q", m.ID)
		}
		seen[m.ID] = true
		if m.Name == "" || len(m.Name) > 100 || strings.ContainsAny(m.Name, "\r\n\x00") {
			return fmt.Errorf("invalid MCP server name")
		}
		if !filepath.IsAbs(m.Command) || strings.ContainsAny(m.Command, "\r\n\x00") {
			return fmt.Errorf("MCP command must be an absolute executable path")
		}
		if len(m.Args) > 32 {
			return fmt.Errorf("too many MCP arguments")
		}
		for _, a := range m.Args {
			if len(a) > 1024 || strings.ContainsRune(a, 0) {
				return fmt.Errorf("invalid MCP argument")
			}
		}
	}
	return nil
}
