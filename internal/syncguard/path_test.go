package syncguard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOnlyHomeOrPrivateSharedFolder(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home", "alice")
	_ = os.MkdirAll(home, 0700)
	doc := filepath.Join(home, "Documents")
	_ = os.Mkdir(doc, 0700)
	if _, err := ValidateLocal(home, doc, true); err != nil {
		t.Fatal(err)
	}
	sys := filepath.Join(root, "system")
	_ = os.Mkdir(sys, 0700)
	if _, err := ValidateLocal(home, sys, true); err == nil {
		t.Fatal("external directory allowed")
	}
}
func TestLocalRootOutsideHomeIsRejected(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home", "alice")
	_ = os.MkdirAll(home, 0700)
	system := filepath.Join(root, "system")
	_ = os.Mkdir(system, 0700)
	if _, err := ValidateLocal(home, system, true); err == nil {
		t.Fatal("system directory outside home accepted")
	}
}
func TestEncryptedRemoteRequired(t *testing.T) {
	if ValidateRemote("gdrive:backup") == nil {
		t.Fatal("unencrypted remote accepted")
	}
	if ValidateRemote("olfoxcrypt:backup") != nil {
		t.Fatal("encrypted remote rejected")
	}
}
func TestRejectRemoteTraversal(t *testing.T) {
	if ValidateRemote("olfoxcrypt:../system") == nil {
		t.Fatal("traversal accepted")
	}
}
