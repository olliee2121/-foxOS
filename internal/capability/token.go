// Package capability models one-use maintenance capabilities for the root-owned
// olfoxOS broker. It is not a broker by itself and does not grant filesystem access.
package capability

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

var allowed = map[string]bool{
	"system.inspect":     true,
	"system.update":      true,
	"system.repair":      true,
	"recovery.rollback":  true,
	"recovery.reinstall": true,
	"apps.install":       true,
	"apps.remove":        true,
	"storage.resize":     true,
}

type grant struct {
	UID     uint32
	Action  string
	Expires time.Time
}
type Manager struct {
	mu     sync.Mutex
	grants map[[32]byte]grant
	now    func() time.Time
}

func NewManager() *Manager { return &Manager{grants: map[[32]byte]grant{}, now: time.Now} }

func (m *Manager) Issue(uid uint32, action string, ttl time.Duration) (string, error) {
	if !allowed[action] {
		return "", fmt.Errorf("maintenance action %q is not permitted", action)
	}
	if ttl <= 0 || ttl > 2*time.Minute {
		return "", errors.New("capability lifetime must be between 1ns and 2 minutes")
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	hash := sha256.Sum256(secret)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pruneLocked()
	m.grants[hash] = grant{UID: uid, Action: action, Expires: m.now().Add(ttl)}
	return hex.EncodeToString(secret), nil
}

// Consume deletes the token before returning, including on a failed binding
// check, so a leaked or misused token cannot be retried against another action.
func (m *Manager) Consume(token string, uid uint32, action string) error {
	b, err := hex.DecodeString(token)
	if err != nil || len(b) != 32 {
		return errors.New("invalid maintenance capability")
	}
	hash := sha256.Sum256(b)
	for i := range b {
		b[i] = 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.grants[hash]
	delete(m.grants, hash)
	if !ok {
		return errors.New("capability is unknown, expired or already used")
	}
	if !m.now().Before(g.Expires) {
		return errors.New("capability expired")
	}
	if g.UID != uid {
		return errors.New("capability belongs to another account")
	}
	if g.Action != action {
		return errors.New("capability does not authorize this action")
	}
	return nil
}

func (m *Manager) pruneLocked() {
	now := m.now()
	for k, v := range m.grants {
		if !now.Before(v.Expires) {
			delete(m.grants, k)
		}
	}
}
