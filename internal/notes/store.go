// Package notes provides a narrowly scoped per-user store for the optional
// olfoxOS Notes MCP server. It never accepts arbitrary filesystem paths.
package notes

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

const maxContentBytes = 20 * 1024

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,119}$`)

type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Store struct{ root string }

func New() (*Store, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		base = filepath.Join(home, ".local", "share")
	}
	if !filepath.IsAbs(base) {
		return nil, fmt.Errorf("XDG_DATA_HOME must be absolute")
	}
	return NewAt(filepath.Join(base, "olfoxos", "ai-notes"))
}

func NewAt(root string) (*Store, error) {
	if !filepath.IsAbs(root) {
		return nil, fmt.Errorf("notes directory must be absolute")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("notes location must be a real directory")
	}
	if err := os.Chmod(root, 0700); err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

func slug(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case (r == ' ' || r == '-' || r == '_' || r == '.') && !lastDash && b.Len() > 0:
			b.WriteByte('-')
			lastDash = true
		}
		if b.Len() >= 48 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

func validTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" || len(title) > 120 || strings.ContainsAny(title, "\r\n\x00") {
		return fmt.Errorf("title must contain 1 to 120 bytes and no line breaks")
	}
	return nil
}

func (s *Store) Create(title, content string) (Note, error) {
	title = strings.TrimSpace(title)
	if err := validTitle(title); err != nil {
		return Note{}, err
	}
	if len(content) > maxContentBytes || strings.ContainsRune(content, 0) {
		return Note{}, fmt.Errorf("note content exceeds 20 KiB or contains invalid data")
	}
	now := time.Now().UTC()
	prefix := slug(title)
	if prefix == "" {
		prefix = "note"
	}
	id := now.Format("20060102t150405000000000z") + "-" + prefix
	n := Note{ID: id, Title: title, Content: content, CreatedAt: now, UpdatedAt: now}
	b, err := json.MarshalIndent(n, "", "  ")
	if err != nil {
		return Note{}, err
	}
	path := filepath.Join(s.root, id+".json")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return Note{}, fmt.Errorf("a note with this generated identifier already exists; retry")
		}
		return Note{}, err
	}
	if _, err = f.Write(b); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return Note{}, err
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return Note{}, err
	}
	if err = f.Close(); err != nil {
		_ = os.Remove(path)
		return Note{}, err
	}
	return n, nil
}

func (s *Store) List() ([]Note, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return nil, err
	}
	out := make([]Note, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		if !idPattern.MatchString(id) {
			continue
		}
		n, err := s.read(id)
		if err != nil {
			continue
		}
		n.Content = ""
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

func (s *Store) Read(id string) (Note, error) {
	if !idPattern.MatchString(id) {
		return Note{}, fmt.Errorf("invalid note identifier")
	}
	return s.read(id)
}

func (s *Store) read(id string) (Note, error) {
	path := filepath.Join(s.root, id+".json")
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return Note{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Note{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxContentBytes+4096 {
		return Note{}, fmt.Errorf("note file is not a valid regular note")
	}
	var n Note
	if err := json.NewDecoder(io.LimitReader(f, maxContentBytes+4096)).Decode(&n); err != nil {
		return Note{}, err
	}
	if n.ID != id || validTitle(n.Title) != nil || len(n.Content) > maxContentBytes {
		return Note{}, fmt.Errorf("note file failed validation")
	}
	return n, nil
}
