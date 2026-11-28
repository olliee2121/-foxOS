package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validApp() Entry {
	return Entry{ID: "org.example.viewer", Name: "Viewer", Version: "1.0", Kind: "flatpak", Reference: "org.example.Viewer", Publisher: "Example", Description: "Test app", Permissions: []string{"network.access"}}
}
func TestCatalogueStrictValidation(t *testing.T) {
	c := Catalog{Schema: 1, Name: "test", Apps: []Entry{validApp()}}
	b, _ := os.CreateTemp(t.TempDir(), "catalog-*.json")
	defer b.Close()
	if _, err := b.WriteString(`{"schema":1,"name":"test","apps":[{"id":"org.example.viewer","name":"Viewer","version":"1","kind":"flatpak","reference":"org.example.Viewer","publisher":"Example","description":"Test","permissions":["network.access"]}]}`); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(b.Name()); err != nil {
		t.Fatal(err)
	}
	_ = c
}

func TestMixedCaseFlatpakIDsAreAccepted(t *testing.T) {
	e := validApp()
	e.ID = "org.libreoffice.LibreOffice"
	e.Reference = "org.libreoffice.LibreOffice"
	if err := ValidateEntry(e); err != nil {
		t.Fatalf("official mixed-case Flatpak ID rejected: %v", err)
	}
}

func TestThirdPartyCannotRequestSystemPermission(t *testing.T) {
	e := validApp()
	e.Permissions = []string{"system.webview.launch"}
	if err := ValidateEntry(e); err == nil {
		t.Fatal("system permission accepted")
	}
}
func TestOlfoxCannotBeReplacedByStore(t *testing.T) {
	e := validApp()
	e.ID = "olfox"
	if err := ValidateEntry(e); err == nil {
		t.Fatal("store entry replaced built-in Olfox")
	}
}
func TestRemotePackagesRequireHTTPSAndDigest(t *testing.T) {
	e := validApp()
	e.Kind = "appimage"
	e.URL = "http://example.test/a.AppImage"
	e.SHA256 = strings.Repeat("a", 64)
	if err := ValidateEntry(e); err == nil {
		t.Fatal("HTTP download accepted")
	}
	e.URL = "https://example.test/a.AppImage"
	e.SHA256 = "bad"
	if err := ValidateEntry(e); err == nil {
		t.Fatal("bad digest accepted")
	}
}
func TestLocalDigestVerification(t *testing.T) {
	p := filepath.Join(t.TempDir(), "app.AppImage")
	data := []byte("test app")
	if err := os.WriteFile(p, data, 0600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if err := verifyFile(p, hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(p, strings.Repeat("0", 64)); err == nil {
		t.Fatal("wrong digest accepted")
	}
}
