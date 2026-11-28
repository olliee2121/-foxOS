package notes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateListRead(t *testing.T) {
	s, err := NewAt(filepath.Join(t.TempDir(), "notes"))
	if err != nil {
		t.Fatal(err)
	}
	n, err := s.Create("Build notes", "Keep the first release focused.")
	if err != nil {
		t.Fatal(err)
	}
	if !idPattern.MatchString(n.ID) {
		t.Fatalf("unsafe id %q", n.ID)
	}
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Content != "" {
		t.Fatalf("unexpected list: %#v", list)
	}
	got, err := s.Read(n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != n.Title || got.Content != n.Content {
		t.Fatalf("unexpected note: %#v", got)
	}
	info, err := os.Stat(filepath.Join(s.root, n.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("note mode %o; want 0600", info.Mode().Perm())
	}
}

func TestRejectsTraversalAndOversize(t *testing.T) {
	s, err := NewAt(filepath.Join(t.TempDir(), "notes"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Read("../../etc/passwd"); err == nil {
		t.Fatal("path traversal accepted")
	}
	if _, err := s.Create("bad\ntitle", "content"); err == nil {
		t.Fatal("newline title accepted")
	}
	if _, err := s.Create("large", strings.Repeat("x", maxContentBytes+1)); err == nil {
		t.Fatal("oversized content accepted")
	}
}

func TestRejectsSymlinkNote(t *testing.T) {
	s, err := NewAt(filepath.Join(t.TempDir(), "notes"))
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(outside, []byte(`{"id":"fake","title":"Outside","content":"no","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`), 0600); err != nil {
		t.Fatal(err)
	}
	id := "20260101t000000000000000z-fake"
	if err := os.Symlink(outside, filepath.Join(s.root, id+".json")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Read(id); err == nil {
		t.Fatal("symlink note accepted")
	}
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("symlink leaked into listing: %#v", list)
	}
}
