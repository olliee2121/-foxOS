package capability

import (
	"testing"
	"time"
)

func TestOneUseCapability(t *testing.T) {
	m := NewManager()
	token, err := m.Issue(1000, "system.inspect", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Consume(token, 1000, "system.inspect"); err != nil {
		t.Fatal(err)
	}
	if err := m.Consume(token, 1000, "system.inspect"); err == nil {
		t.Fatal("token was accepted twice")
	}
}
func TestCapabilityBindingAndBurnOnMismatch(t *testing.T) {
	m := NewManager()
	token, err := m.Issue(1000, "system.repair", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Consume(token, 1001, "system.repair"); err == nil {
		t.Fatal("wrong uid accepted")
	}
	if err := m.Consume(token, 1000, "system.repair"); err == nil {
		t.Fatal("mismatched token was not burned")
	}
}
func TestCapabilityLifetime(t *testing.T) {
	m := NewManager()
	if _, err := m.Issue(1, "system.inspect", 3*time.Minute); err == nil {
		t.Fatal("long lifetime accepted")
	}
	if _, err := m.Issue(1, "storage.format", time.Minute); err == nil {
		t.Fatal("unapproved action accepted")
	}
}
