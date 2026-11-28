// Package permissions defines app-facing user permissions and the exceptional,
// narrowly-scoped Olfox system integration capabilities. No app can request an
// administrator, root, kernel, system-write or unrestricted-shell permission.
package permissions

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var idRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]{2,127}$`)
var userPermissions = map[string]bool{
	"files.read-selected":  true,
	"files.write-selected": true,
	"network.access":       true,
	"notifications.send":   true,
	"clipboard.read":       true,
	"clipboard.write":      true,
	"camera.use":           true,
	"microphone.use":       true,
	"screen.capture":       true,
	"gamepad.use":          true,
	"bluetooth.use":        true,
	"usb.device-selected":  true,
	"location.approximate": true,
}
var olfoxIntegration = map[string]bool{
	"system.web.default-handler":      true,
	"system.webview.launch":           true,
	"system.external-links.open":      true,
	"system.search-provider.register": true,
	"system.cloud-sync.configure":     true,
	"system.app-launcher.register":    true,
}

// Validate checks a package's requested permissions. Olfox's additional
// capabilities are only valid for the built-in, immutable olfox package ID.
func Validate(appID string, requested []string) error {
	if !idRE.MatchString(appID) {
		return fmt.Errorf("invalid app id %q", appID)
	}
	seen := map[string]bool{}
	for _, p := range requested {
		if seen[p] {
			return fmt.Errorf("duplicate permission %q", p)
		}
		seen[p] = true
		if userPermissions[p] {
			continue
		}
		if strings.HasPrefix(p, "system.") && appID == "olfox" && olfoxIntegration[p] {
			continue
		}
		if strings.HasPrefix(p, "system.") || strings.HasPrefix(p, "kernel.") || strings.Contains(p, "admin") || strings.Contains(p, "root") || p == "shell.unrestricted" || p == "storage.format" || p == "repository.manage" {
			return fmt.Errorf("permission %q is reserved and cannot be granted to third-party apps", p)
		}
		return fmt.Errorf("unknown permission %q", p)
	}
	return nil
}

func UserPermissionNames() []string {
	out := make([]string, 0, len(userPermissions))
	for p := range userPermissions {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

type Grant struct {
	AppID      string    `json:"appId"`
	Permission string    `json:"permission"`
	Granted    bool      `json:"granted"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
type Store struct{ Path string }

type state struct {
	Schema int     `json:"schema"`
	Grants []Grant `json:"grants"`
}

func NewStore(home string) (*Store, error) {
	if home == "" {
		return nil, errors.New("home directory is required")
	}
	root := filepath.Join(home, ".local", "share", "olfoxos", "permissions")
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	if err := os.Chmod(root, 0700); err != nil {
		return nil, err
	}
	return &Store{Path: filepath.Join(root, "grants.json")}, nil
}
func (s *Store) read() (state, error) {
	b, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		return state{Schema: 1, Grants: []Grant{}}, nil
	}
	if err != nil {
		return state{}, err
	}
	if len(b) > 2*1024*1024 {
		return state{}, errors.New("permission store is too large")
	}
	var v state
	if err := json.Unmarshal(b, &v); err != nil {
		return state{}, err
	}
	if v.Schema != 1 {
		return state{}, fmt.Errorf("unsupported permission store schema %d", v.Schema)
	}
	return v, nil
}
func (s *Store) write(v state) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.Path + ".new"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	f, err := os.OpenFile(tmp, os.O_WRONLY, 0)
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, s.Path)
}
func (s *Store) Set(appID, permission string, granted bool) error {
	if err := Validate(appID, []string{permission}); err != nil {
		return err
	}
	if strings.HasPrefix(permission, "system.") {
		return errors.New("Olfox system integrations are built-in policy, not user-toggleable app permissions")
	}
	v, err := s.read()
	if err != nil {
		return err
	}
	found := false
	for i := range v.Grants {
		if v.Grants[i].AppID == appID && v.Grants[i].Permission == permission {
			v.Grants[i].Granted = granted
			v.Grants[i].UpdatedAt = time.Now().UTC()
			found = true
			break
		}
	}
	if !found {
		v.Grants = append(v.Grants, Grant{AppID: appID, Permission: permission, Granted: granted, UpdatedAt: time.Now().UTC()})
	}
	return s.write(v)
}
func (s *Store) List(appID string) ([]Grant, error) {
	v, err := s.read()
	if err != nil {
		return nil, err
	}
	out := make([]Grant, 0, len(v.Grants))
	for _, g := range v.Grants {
		if appID == "" || g.AppID == appID {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].AppID == out[j].AppID {
			return out[i].Permission < out[j].Permission
		}
		return out[i].AppID < out[j].AppID
	})
	return out, nil
}

// EnsureAppSpace creates a private writable compatibility directory for one
// application inside one account. It is not a system-permission grant.
func EnsureAppSpace(home, appID string) (string, error) {
	if !idRE.MatchString(appID) {
		return "", fmt.Errorf("invalid app id %q", appID)
	}
	root := filepath.Join(home, ".local", "share", "olfoxos", "apps", appID, "integration")
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	if err := os.Chmod(root, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("app integration folder is not a real directory")
	}
	return root, nil
}
