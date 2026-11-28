package permissions

import (
	"os"
	"path/filepath"
	"testing"
)

func TestThirdPartySystemPermissionsAlwaysDenied(t *testing.T) {
	for _, p := range []string{"system.webview.launch", "system.update", "kernel.modules", "account.admin", "storage.format", "shell.unrestricted"} {
		if err := Validate("sample.app", []string{p}); err == nil {
			t.Fatalf("%s unexpectedly allowed", p)
		}
	}
}

func TestMixedCaseApplicationIDsCanHaveUserPermissions(t *testing.T) {
	if err := Validate("org.libreoffice.LibreOffice", []string{"files.read-selected"}); err != nil {
		t.Fatalf("valid mixed-case app ID rejected: %v", err)
	}
}

func TestOnlyOlfoxGetsNarrowSystemIntegration(t *testing.T) {
	if err := Validate("olfox", []string{"system.webview.launch", "system.external-links.open"}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"system.root", "system.update", "system.filesystem.write"} {
		if err := Validate("olfox", []string{p}); err == nil {
			t.Fatalf("dangerous capability %s allowed", p)
		}
	}
}
func TestPerAccountGrantAndAppSpace(t *testing.T) {
	home := t.TempDir()
	s, err := NewStore(home)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set("writer.app", "files.write-selected", true); err != nil {
		t.Fatal(err)
	}
	grants, err := s.List("writer.app")
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 1 || !grants[0].Granted {
		t.Fatalf("bad grants: %+v", grants)
	}
	space, err := EnsureAppSpace(home, "writer.app")
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(space)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0700 {
		t.Fatalf("app data mode is %o", st.Mode().Perm())
	}
	if filepath.Base(space) != "integration" {
		t.Fatalf("unexpected app path %s", space)
	}
}
func TestPermissionStoreRejectsSystemGrant(t *testing.T) {
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set("olfox", "system.webview.launch", true); err == nil {
		t.Fatal("system integration must not be a user grant")
	}
}
