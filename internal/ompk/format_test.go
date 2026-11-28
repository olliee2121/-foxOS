package ompk

import (
	"archive/zip"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) (string, map[string]ed25519.PublicKey, string, string) {
	t.Helper()
	root := t.TempDir()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keyDir := filepath.Join(root, "keys")
	if err := os.MkdirAll(keyDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(keyDir, "test.pub"), []byte(hex.EncodeToString(pub)), 0644); err != nil {
		t.Fatal(err)
	}
	privPath := filepath.Join(root, "test.key")
	if err := os.WriteFile(privPath, []byte(hex.EncodeToString(priv)), 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "source")
	if err := os.MkdirAll(filepath.Join(source, "payload", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "payload", "bin", "demo"), []byte("demo executable"), 0644); err != nil {
		t.Fatal(err)
	}
	m := Manifest{Schema: SchemaVersion, ID: "io.olfoxos.demo", Name: "Demo", Version: "1.0.0", Runtime: "cli", Entry: "bin/demo", Publisher: "olfoxOS Test", PublisherKeyID: "test"}
	b, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(source, "manifest.json"), b, 0644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "demo.ompk")
	if err := Build(source, out, "test", privPath); err != nil {
		t.Fatal(err)
	}
	return out, map[string]ed25519.PublicKey{"test": pub}, root, privPath
}

func readEntries(t *testing.T, path string) map[string][]byte {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	contents := map[string][]byte{}
	for _, f := range zr.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		contents[f.Name] = b
	}
	return contents
}

func writeEntries(t *testing.T, path string, contents map[string][]byte) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, data := range contents {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestBuildVerifyInstall(t *testing.T) {
	pkg, keys, root, _ := fixture(t)
	v, err := Verify(pkg, keys)
	if err != nil {
		t.Fatal(err)
	}
	if v.Manifest.ID != "io.olfoxos.demo" {
		t.Fatalf("unexpected id %q", v.Manifest.ID)
	}
	apps := filepath.Join(root, "data", "apps")
	if _, err := Install(pkg, apps, keys); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(apps, "io.olfoxos.demo.ompk")); err != nil {
		t.Fatal(err)
	}
}

func TestRejectUntrustedPublisher(t *testing.T) {
	pkg, _, _, _ := fixture(t)
	if _, err := Verify(pkg, map[string]ed25519.PublicKey{}); err == nil {
		t.Fatal("expected untrusted publisher to fail")
	}
}

func TestRejectTamperedPayload(t *testing.T) {
	pkg, keys, _, _ := fixture(t)
	contents := readEntries(t, pkg)
	contents["payload/bin/demo"] = []byte("tampered")
	out := pkg + ".tampered"
	writeEntries(t, out, contents)
	if _, err := Verify(out, keys); err == nil {
		t.Fatal("expected tampered payload to fail")
	}
}

func TestRejectReservedPermissions(t *testing.T) {
	pkg, keys, _, privPath := fixture(t)
	contents := readEntries(t, pkg)
	var m Manifest
	if err := json.Unmarshal(contents["manifest.json"], &m); err != nil {
		t.Fatal(err)
	}
	m.Permissions = []string{"system.root"}
	manifestBytes, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	priv, err := LoadPrivateKey(privPath)
	if err != nil {
		t.Fatal(err)
	}
	contents["manifest.json"] = manifestBytes
	contents["manifest.sig"] = []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, manifestBytes)))
	out := pkg + ".reserved"
	writeEntries(t, out, contents)
	if _, err := Verify(out, keys); err == nil {
		t.Fatal("expected reserved permission to be rejected")
	}
}

func TestRejectOlfoxReplacementPackage(t *testing.T) {
	_, keys, root, privPath := fixture(t)
	source := filepath.Join(root, "source")
	manifestPath := filepath.Join(source, "manifest.json")
	var m Manifest
	b, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m.ID = "olfox"
	b, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, b, 0644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "olfox.ompk")
	if err := Build(source, out, "test", privPath); err == nil {
		t.Fatal("expected build to reject an app package that attempts to replace Olfox")
	}
	_ = keys
}

func TestRejectUnknownPermissionDuringBuild(t *testing.T) {
	_, _, root, privPath := fixture(t)
	source := filepath.Join(root, "source")
	manifestPath := filepath.Join(source, "manifest.json")
	var m Manifest
	b, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m.Permissions = []string{"system.unrestricted"}
	b, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, b, 0644); err != nil {
		t.Fatal(err)
	}
	if err := Build(source, filepath.Join(root, "bad.ompk"), "test", privPath); err == nil {
		t.Fatal("expected package builder to reject system permissions")
	}
}

func TestRejectTraversal(t *testing.T) {
	pkg, keys, _, _ := fixture(t)
	contents := readEntries(t, pkg)
	contents["../escape"] = []byte("bad")
	out := pkg + ".traversal"
	writeEntries(t, out, contents)
	if _, err := Verify(out, keys); err == nil {
		t.Fatal("expected traversal entry to be rejected")
	}
}

func TestUserDataIsPerAccount(t *testing.T) {
	home := t.TempDir()
	a, err := UserDataDir(home, "io.olfoxos.demo")
	if err != nil {
		t.Fatal(err)
	}
	b, err := UserDataDir(home, "io.olfoxos.other")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("different apps share a data directory")
	}
	st, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0700 {
		t.Fatalf("expected 0700, got %o", st.Mode().Perm())
	}
}

func TestUserConfigIsPerAccount(t *testing.T) {
	home := t.TempDir()
	a, err := UserConfigDir(home, "io.olfoxos.demo")
	if err != nil {
		t.Fatal(err)
	}
	b, err := UserConfigDir(home, "io.olfoxos.other")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("different apps share a config directory")
	}
	st, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0700 {
		t.Fatalf("expected private config permissions, got %o", st.Mode().Perm())
	}
}
