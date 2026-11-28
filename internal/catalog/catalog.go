// Package catalog validates the unified olfoxOS app catalogue. Catalogue
// entries describe user-space installs; none can request system privileges.
package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/olliee2121/olfoxos/internal/permissions"
)

const MaxCatalogBytes = 8 * 1024 * 1024
const MaxDownloadBytes = int64(1024 * 1024 * 1024)

var idRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]{2,127}$`)
var shaRE = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)

type Entry struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Kind        string   `json:"kind"`
	Reference   string   `json:"reference,omitempty"`
	URL         string   `json:"url,omitempty"`
	SHA256      string   `json:"sha256,omitempty"`
	Description string   `json:"description"`
	Publisher   string   `json:"publisher"`
	License     string   `json:"license,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}
type Catalog struct {
	Schema      int     `json:"schema"`
	Name        string  `json:"name"`
	GeneratedAt string  `json:"generatedAt,omitempty"`
	Apps        []Entry `json:"apps"`
}

func ValidateEntry(e Entry) error {
	if !idRE.MatchString(e.ID) {
		return fmt.Errorf("invalid app id %q", e.ID)
	}
	if e.ID == "olfox" {
		return errors.New("olfox is a built-in trusted component and cannot be replaced by a store entry")
	}
	if strings.TrimSpace(e.Name) == "" || strings.TrimSpace(e.Version) == "" || strings.TrimSpace(e.Publisher) == "" {
		return errors.New("app name, version and publisher are required")
	}
	if len(e.Permissions) > 32 {
		return errors.New("too many requested permissions")
	}
	if err := permissions.Validate(e.ID, e.Permissions); err != nil {
		return err
	}
	switch e.Kind {
	case "flatpak":
		if !strings.Contains(e.Reference, ".") || strings.ContainsAny(e.Reference, " \t\r\n") {
			return errors.New("Flatpak reference must be an application ID or full ref")
		}
	case "ompk", "appimage", "windows", "android":
		u, err := url.Parse(e.URL)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
			return errors.New("package URL must be a valid HTTPS URL")
		}
		if !shaRE.MatchString(e.SHA256) {
			return errors.New("downloaded package must have a pinned SHA-256 digest")
		}
	default:
		return fmt.Errorf("unsupported app kind %q", e.Kind)
	}
	return nil
}

func Load(path string) (Catalog, error) {
	f, err := os.Open(path)
	if err != nil {
		return Catalog{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, MaxCatalogBytes+1))
	if err != nil {
		return Catalog{}, err
	}
	if len(b) > MaxCatalogBytes {
		return Catalog{}, errors.New("catalogue exceeds size limit")
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	var c Catalog
	if err := dec.Decode(&c); err != nil {
		return Catalog{}, fmt.Errorf("parse catalogue: %w", err)
	}
	if c.Schema != 1 {
		return Catalog{}, fmt.Errorf("unsupported catalogue schema %d", c.Schema)
	}
	if strings.TrimSpace(c.Name) == "" {
		return Catalog{}, errors.New("catalogue name is required")
	}
	if len(c.Apps) > 10000 {
		return Catalog{}, errors.New("catalogue has too many apps")
	}
	seen := map[string]bool{}
	for _, e := range c.Apps {
		if seen[e.ID] {
			return Catalog{}, fmt.Errorf("duplicate app id %q", e.ID)
		}
		seen[e.ID] = true
		if err := ValidateEntry(e); err != nil {
			return Catalog{}, fmt.Errorf("%s: %w", e.ID, err)
		}
	}
	return c, nil
}

func Find(c Catalog, id string) (Entry, error) {
	for _, e := range c.Apps {
		if e.ID == id {
			return e, nil
		}
	}
	return Entry{}, fmt.Errorf("app %q is not in this catalogue", id)
}

func Download(e Entry, destination string) error {
	if err := ValidateEntry(e); err != nil {
		return err
	}
	if e.Kind == "flatpak" {
		return errors.New("Flatpak apps are installed from the pinned Flatpak remote, not downloaded as files")
	}
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		if req.URL.Scheme != "https" {
			return errors.New("refusing HTTPS download redirect to non-HTTPS URL")
		}
		return nil
	}}
	req, err := http.NewRequest(http.MethodGet, e.URL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: HTTP %s", resp.Status)
	}
	if resp.ContentLength > MaxDownloadBytes {
		return errors.New("download exceeds 1 GiB limit")
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(destination), ".fox-download-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	success := false
	defer func() {
		_ = f.Close()
		if !success {
			_ = os.Remove(tmp)
		}
	}()
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, MaxDownloadBytes+1))
	if copyErr != nil {
		return copyErr
	}
	if n > MaxDownloadBytes {
		return errors.New("download exceeds 1 GiB limit")
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), e.SHA256) {
		return errors.New("download SHA-256 does not match signed catalogue metadata")
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, destination); err != nil {
		return err
	}
	success = true
	return nil
}

// Install delegates shared-store changes to the fixed-action fox-appctl helper.
// The installed application process never receives the helper permission.
func Install(e Entry, file, home string) (string, error) {
	if err := ValidateEntry(e); err != nil {
		return "", err
	}
	if home == "" {
		return "", errors.New("home directory is required")
	}
	appRoot := filepath.Join(home, ".local", "share", "olfoxos", "apps", e.ID)
	if err := os.MkdirAll(appRoot, 0700); err != nil {
		return "", err
	}
	switch e.Kind {
	case "flatpak":
		if _, err := exec.LookPath("pkexec"); err != nil {
			return "", errors.New("the system authorization service is unavailable")
		}
		cmd := exec.Command("pkexec", "fox-appctl", "flatpak-install", "--ref", e.Reference)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("shared Flatpak installation failed or was cancelled: %w", err)
		}
		return strings.TrimSpace(string(out)), nil
	case "ompk", "appimage", "windows", "android":
		if file == "" {
			return "", errors.New("a downloaded package file is required")
		}
		if err := verifyFile(file, e.SHA256); err != nil {
			return "", err
		}
		base := filepath.Base(file)
		if e.Kind == "ompk" {
			cmd := exec.Command("pkexec", "fox-appctl", "ompk-install", "--file", file)
			out, err := cmd.CombinedOutput()
			if err != nil {
				return string(out), fmt.Errorf("shared OMPK installation failed or was cancelled: %w", err)
			}
			return strings.TrimSpace(string(out)), nil
		}
		dest := filepath.Join(appRoot, base)
		if err := copyAtomic(file, dest, 0600); err != nil {
			return "", err
		}
		switch e.Kind {
		case "appimage":
			if err := os.Chmod(dest, 0500); err != nil {
				return "", err
			}
			return "AppImage stored in the account's private app folder. It has not been granted system permissions.", nil
		case "windows":
			prefix := filepath.Join(appRoot, "wine-prefix")
			if err := os.MkdirAll(prefix, 0700); err != nil {
				return "", err
			}
			wine, err := exec.LookPath("wine")
			if err != nil {
				return "", errors.New("Wine is not installed")
			}
			cmd := exec.Command(wine, dest)
			cmd.Env = append(os.Environ(), "WINEPREFIX="+prefix)
			out, err := cmd.CombinedOutput()
			if err != nil {
				return string(out), fmt.Errorf("Windows installer did not complete: %w", err)
			}
			return strings.TrimSpace(string(out)), nil
		case "android":
			waydroid, err := exec.LookPath("waydroid")
			if err != nil {
				return "", errors.New("Waydroid is not installed or this kernel does not support it")
			}
			cmd := exec.Command(waydroid, "app", "install", dest)
			out, err := cmd.CombinedOutput()
			if err != nil {
				return string(out), fmt.Errorf("Android app install failed: %w", err)
			}
			return strings.TrimSpace(string(out)), nil
		}
	}
	return "", errors.New("unsupported package type")
}

func verifyFile(path, want string) error {
	if !shaRE.MatchString(want) {
		return errors.New("catalogue SHA-256 is missing or invalid")
	}
	pre, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if pre.Mode()&os.ModeSymlink != 0 || !pre.Mode().IsRegular() || pre.Size() <= 0 || pre.Size() > MaxDownloadBytes {
		return errors.New("package must be a non-empty regular non-symlink file no larger than 1 GiB")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > MaxDownloadBytes {
		return errors.New("package must be a non-empty regular file no larger than 1 GiB")
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, MaxDownloadBytes+1)); err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return errors.New("local package SHA-256 mismatch")
	}
	return nil
}
func copyAtomic(src, dest string, mode os.FileMode) error {
	st, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 || !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > MaxDownloadBytes {
		return errors.New("copy source must be a bounded regular non-symlink file")
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(dest), ".fox-install-*")
	if err != nil {
		return err
	}
	tmp := out.Name()
	ok := false
	defer func() {
		_ = out.Close()
		if !ok {
			_ = os.Remove(tmp)
		}
	}()
	if err := out.Chmod(mode); err != nil {
		return err
	}
	if _, err := io.Copy(out, io.LimitReader(in, MaxDownloadBytes+1)); err != nil {
		return err
	}
	if err := out.Sync(); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return err
	}
	ok = true
	return nil
}
