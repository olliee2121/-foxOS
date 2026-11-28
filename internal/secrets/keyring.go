package secrets

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var ErrUnavailable = errors.New("Secret Service is unavailable; install and unlock a compatible desktop keyring")
var providers = map[string]bool{"openai": true, "anthropic": true, "ollama-cloud": true}

type Keyring struct{ Binary string }

func New() (*Keyring, error) {
	p, err := exec.LookPath("secret-tool")
	if err != nil {
		return nil, ErrUnavailable
	}
	return &Keyring{Binary: p}, nil
}

func validProvider(p string) bool { return providers[p] }

func (k *Keyring) Store(provider, key string) error {
	if !validProvider(provider) {
		return fmt.Errorf("unsupported provider")
	}
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 8192 || strings.ContainsAny(key, "\r\n\x00") {
		return fmt.Errorf("API key is empty, too long or contains invalid characters")
	}
	cmd := exec.Command(k.Binary, "store", "--label=olfoxOS AI provider key", "service", "olfoxos-ai", "provider", provider)
	cmd.Stdin = strings.NewReader(key)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("could not store key in desktop keyring: %w", err)
	}
	return nil
}

func (k *Keyring) Get(provider string) (string, error) {
	if !validProvider(provider) {
		return "", fmt.Errorf("unsupported provider")
	}
	cmd := exec.Command(k.Binary, "lookup", "service", "olfoxos-ai", "provider", provider)
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("key not found or keyring locked")
	}
	v := strings.TrimSpace(out.String())
	if v == "" {
		return "", fmt.Errorf("key not found")
	}
	return v, nil
}

func (k *Keyring) Delete(provider string) error {
	if !validProvider(provider) {
		return fmt.Errorf("unsupported provider")
	}
	cmd := exec.Command(k.Binary, "clear", "service", "olfoxos-ai", "provider", provider)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("could not remove key from desktop keyring: %w", err)
	}
	return nil
}

func (k *Keyring) Has(provider string) bool { _, err := k.Get(provider); return err == nil }

// Memory is used only by tests. Production uses the desktop Secret Service.
type Memory struct{ Values map[string]string }

func (m *Memory) Store(p, v string) error {
	if !validProvider(p) {
		return fmt.Errorf("unsupported provider")
	}
	if m.Values == nil {
		m.Values = map[string]string{}
	}
	m.Values[p] = v
	return nil
}
func (m *Memory) Get(p string) (string, error) {
	if !validProvider(p) {
		return "", fmt.Errorf("unsupported provider")
	}
	v, ok := m.Values[p]
	if !ok {
		return "", fmt.Errorf("key not found")
	}
	return v, nil
}
func (m *Memory) Delete(p string) error { delete(m.Values, p); return nil }
func (m *Memory) Has(p string) bool     { _, ok := m.Values[p]; return ok }
