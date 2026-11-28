package update

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func makeRelease(t *testing.T, arch string) ([]byte, []byte, map[string]ed25519.PublicKey, []byte) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	image := []byte("signed deployment test image")
	h := sha256.Sum256(image)
	m := Manifest{Schema: 1, Release: "0.3.1", BuildID: "test-build-001", Architecture: arch, Channel: "stable", Image: "images/om-system.erofs", ImageSHA256: hex.EncodeToString(h[:]), VerityRootHash: hex.EncodeToString(h[:]), PublisherKeyID: "test-release"}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	sig := []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, b)))
	return b, sig, map[string]ed25519.PublicKey{"test-release": pub}, image
}

func TestVerifySignedManifest(t *testing.T) {
	b, sig, keys, _ := makeRelease(t, "amd64")
	m, err := VerifyManifest(b, sig, keys, "x86_64")
	if err != nil {
		t.Fatal(err)
	}
	if m.Architecture != "x86_64" || m.Release != "0.3.1" {
		t.Fatalf("unexpected metadata: %+v", m)
	}
}

func TestRejectTamperedManifest(t *testing.T) {
	b, sig, keys, _ := makeRelease(t, "x86_64")
	b[len(b)-2] ^= 1
	if _, err := VerifyManifest(b, sig, keys, "x86_64"); err == nil {
		t.Fatal("tampered manifest accepted")
	}
}

func TestRejectWrongArchitecture(t *testing.T) {
	b, sig, keys, _ := makeRelease(t, "aarch64")
	if _, err := VerifyManifest(b, sig, keys, "x86_64"); err == nil {
		t.Fatal("wrong architecture accepted")
	}
}

func TestRejectImageTraversal(t *testing.T) {
	b, sig, keys, _ := makeRelease(t, "x86_64")
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m.Image = "../outside.erofs"
	b, _ = json.Marshal(m)
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sig = []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, b)))
	keys["test-release"] = pub
	if _, err := VerifyManifest(b, sig, keys, "x86_64"); err == nil {
		t.Fatal("path traversal accepted")
	}
}

func TestVerifyReleaseFiles(t *testing.T) {
	b, sig, keys, image := makeRelease(t, "x86_64")
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "images"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "images", "om-system.erofs"), image, 0644); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, "release.json")
	signature := filepath.Join(root, "release.sig")
	if err := os.WriteFile(manifest, b, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(signature, sig, 0644); err != nil {
		t.Fatal(err)
	}
	v, err := VerifyRelease(manifest, signature, root, keys, "x86_64")
	if err != nil {
		t.Fatal(err)
	}
	if v.Bytes != int64(len(image)) {
		t.Fatalf("unexpected image bytes %d", v.Bytes)
	}
}

func TestRejectSymlinkImage(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.WriteFile(target, []byte("abc"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	h := sha256.Sum256([]byte("abc"))
	if _, err := VerifyImage(link, hex.EncodeToString(h[:])); err == nil {
		t.Fatal("symlink image accepted")
	}
}

func TestRejectTrailingJSON(t *testing.T) {
	b, sig, keys, _ := makeRelease(t, "x86_64")
	b = append(b, []byte(" {}")...)
	// Re-signing the malformed document cannot make its trailing value valid.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keys["test-release"] = pub
	sig = []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, b)))
	if _, err := VerifyManifest(b, sig, keys, "x86_64"); err == nil {
		t.Fatal("trailing JSON value accepted")
	}
}

func TestRejectSymlinkParentEscapingRepository(t *testing.T) {
	b, sig, keys, image := makeRelease(t, "x86_64")
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "om-system.erofs"), image, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "images")); err != nil {
		t.Skip(err)
	}
	manifest := filepath.Join(root, "release.json")
	signature := filepath.Join(root, "release.sig")
	if err := os.WriteFile(manifest, b, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(signature, sig, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyRelease(manifest, signature, root, keys, "x86_64"); err == nil {
		t.Fatal("symlink escaping repository accepted")
	}
}
