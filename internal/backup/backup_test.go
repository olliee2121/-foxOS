package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptedRoundTrip(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.Mkdir(source, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(source, "Documents"), 0700); err != nil {
		t.Fatal(err)
	}
	want := []byte("private user data\n")
	if err := os.WriteFile(filepath.Join(source, "Documents", "notes.txt"), want, 0600); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "snapshot.foxbackup")
	if err := Create(source, archive, "a-long-test-passphrase"); err != nil {
		t.Fatal(err)
	}
	info, err := Inspect(archive)
	if err != nil {
		t.Fatal(err)
	}
	if info.Cipher != "AES-256-GCM" || !info.DataOnly {
		t.Fatalf("unexpected metadata: %+v", info)
	}
	dest := filepath.Join(root, "restored")
	if err := Restore(archive, dest, "a-long-test-passphrase"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "Documents", "notes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("restored content mismatch: %q", got)
	}
}

func TestWrongPasswordDoesNotCreateRestoreDirectory(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.Mkdir(source, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "x"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "snapshot.foxbackup")
	if err := Create(source, archive, "a-long-test-passphrase"); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "restored")
	if err := Restore(archive, dest, "this-is-the-wrong-passphrase"); err == nil {
		t.Fatal("expected authentication failure")
	}
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		t.Fatalf("restore destination should not exist: %v", err)
	}
}

func TestRejectsSymlinkInSource(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.Mkdir(source, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root, filepath.Join(source, "link")); err != nil {
		t.Skip(err)
	}
	if err := Create(source, filepath.Join(root, "x.foxbackup"), "a-long-test-passphrase"); err == nil {
		t.Fatal("expected symlink rejection")
	}
}

func TestPasswordLength(t *testing.T) {
	if validPassword("tiny") == nil {
		t.Fatal("short passphrase accepted")
	}
}

func TestRejectExistingDestination(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "data")
	if err := os.Mkdir(source, 0700); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "existing.foxbackup")
	if err := os.WriteFile(dest, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Create(source, dest, "correct horse battery"); err == nil {
		t.Fatal("expected existing destination to be protected")
	}
	b, err := os.ReadFile(dest)
	if err != nil || string(b) != "keep" {
		t.Fatalf("existing file changed: %q, %v", b, err)
	}
}

func TestRejectSystemSource(t *testing.T) {
	if !forbiddenSource("/etc/olfoxos") || !forbiddenSource("/boot/efi") || forbiddenSource("/home/user/Documents") {
		t.Fatal("system source path policy did not behave as expected")
	}
}

func TestRejectPathWithInternalTraversal(t *testing.T) {
	if _, err := safeRel("folder/../secret"); err == nil {
		t.Fatal("expected internal traversal to be rejected")
	}
}
