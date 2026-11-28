// Package update verifies signed olfoxOS system-release metadata and image bytes.
// It intentionally does not write system partitions or switch boot slots.
package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const MaxManifestBytes = 1 << 20

var releaseRE = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]{0,63}$`)
var keyIDRE = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,127}$`)
var digestRE = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)

type Manifest struct {
	Schema         int    `json:"schema"`
	Release        string `json:"release"`
	BuildID        string `json:"buildId"`
	Architecture   string `json:"architecture"`
	Channel        string `json:"channel"`
	Image          string `json:"image"`
	ImageSHA256    string `json:"imageSha256"`
	VerityRootHash string `json:"verityRootHash"`
	PublisherKeyID string `json:"publisherKeyId"`
}

type VerifiedRelease struct {
	Manifest Manifest
	Image    string
	Bytes    int64
}

func NormalizeArch(arch string) string {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "amd64", "x86_64", "x64":
		return "x86_64"
	case "arm64", "aarch64":
		return "aarch64"
	case "riscv64", "risc-v64":
		return "riscv64"
	default:
		return ""
	}
}

func CurrentArch() string { return NormalizeArch(runtime.GOARCH) }

func cleanRelative(path string) (string, error) {
	if path == "" || strings.Contains(path, `\`) || strings.HasPrefix(path, "/") || strings.Contains(path, ":") {
		return "", fmt.Errorf("unsafe release image path %q", path)
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("unsafe release image path %q", path)
	}
	return clean, nil
}

func LoadPublicKeys(dir string) (map[string]ed25519.PublicKey, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	keys := make(map[string]ed25519.PublicKey)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".pub") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".pub")
		if !keyIDRE.MatchString(id) {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("update key %s is not a regular file", entry.Name())
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		trimmed := strings.TrimSpace(string(data))
		decoded, err := hex.DecodeString(trimmed)
		if err != nil || len(decoded) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("update key %s is not a hex Ed25519 public key", entry.Name())
		}
		keys[id] = ed25519.PublicKey(decoded)
	}
	return keys, nil
}

func VerifyManifest(manifestBytes, signatureBytes []byte, keys map[string]ed25519.PublicKey, expectedArch string) (Manifest, error) {
	if len(manifestBytes) == 0 || len(manifestBytes) > MaxManifestBytes {
		return Manifest{}, fmt.Errorf("manifest must be between 1 byte and %d bytes", MaxManifestBytes)
	}
	if len(signatureBytes) > 4096 {
		return Manifest{}, errors.New("manifest signature is too large")
	}
	var m Manifest
	dec := json.NewDecoder(strings.NewReader(string(manifestBytes)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("parse update manifest: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return Manifest{}, errors.New("manifest contains trailing JSON values")
		}
		return Manifest{}, fmt.Errorf("trailing update manifest data: %w", err)
	}
	if m.Schema != 1 {
		return Manifest{}, fmt.Errorf("unsupported update manifest schema %d", m.Schema)
	}
	if !releaseRE.MatchString(m.Release) || strings.TrimSpace(m.BuildID) == "" {
		return Manifest{}, errors.New("release and buildId are required")
	}
	if m.Channel != "stable" && m.Channel != "preview" && m.Channel != "testing" {
		return Manifest{}, fmt.Errorf("unsupported update channel %q", m.Channel)
	}
	if arch := NormalizeArch(m.Architecture); arch == "" || arch != NormalizeArch(expectedArch) {
		return Manifest{}, fmt.Errorf("release architecture %q does not match this device %q", m.Architecture, expectedArch)
	} else {
		m.Architecture = arch
	}
	image, err := cleanRelative(m.Image)
	if err != nil || image != m.Image {
		return Manifest{}, errors.New("image must be a clean relative path")
	}
	if !digestRE.MatchString(m.ImageSHA256) || !digestRE.MatchString(m.VerityRootHash) {
		return Manifest{}, errors.New("imageSha256 and verityRootHash must be 32-byte hexadecimal digests")
	}
	if !keyIDRE.MatchString(m.PublisherKeyID) {
		return Manifest{}, errors.New("invalid publisherKeyId")
	}
	pub, ok := keys[m.PublisherKeyID]
	if !ok {
		return Manifest{}, fmt.Errorf("release publisher %q is not trusted", m.PublisherKeyID)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(signatureBytes)))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Manifest{}, errors.New("invalid release manifest signature")
	}
	if !ed25519.Verify(pub, manifestBytes, sig) {
		return Manifest{}, errors.New("release manifest signature verification failed")
	}
	return m, nil
}

func VerifyImage(imagePath, expectedSHA256 string) (int64, error) {
	if !digestRE.MatchString(expectedSHA256) {
		return 0, errors.New("expected SHA-256 must be 64 hexadecimal characters")
	}
	info, err := os.Lstat(imagePath)
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, errors.New("update image must be a regular file, not a symlink or special file")
	}
	f, err := os.Open(imagePath)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return 0, err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), expectedSHA256) {
		return 0, errors.New("update image SHA-256 mismatch")
	}
	return n, nil
}

func VerifyRelease(manifestPath, signaturePath, imageRoot string, keys map[string]ed25519.PublicKey, expectedArch string) (VerifiedRelease, error) {
	manifestInfo, err := os.Lstat(manifestPath)
	if err != nil {
		return VerifiedRelease{}, err
	}
	if !manifestInfo.Mode().IsRegular() || manifestInfo.Size() > MaxManifestBytes {
		return VerifiedRelease{}, errors.New("manifest must be a regular file within the size limit")
	}
	sigInfo, err := os.Lstat(signaturePath)
	if err != nil {
		return VerifiedRelease{}, err
	}
	if !sigInfo.Mode().IsRegular() || sigInfo.Size() > 4096 {
		return VerifiedRelease{}, errors.New("signature must be a regular file within the size limit")
	}
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return VerifiedRelease{}, err
	}
	signatureBytes, err := os.ReadFile(signaturePath)
	if err != nil {
		return VerifiedRelease{}, err
	}
	m, err := VerifyManifest(manifestBytes, signatureBytes, keys, expectedArch)
	if err != nil {
		return VerifiedRelease{}, err
	}
	rootAbs, err := filepath.Abs(imageRoot)
	if err != nil {
		return VerifiedRelease{}, err
	}
	rootReal, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return VerifiedRelease{}, fmt.Errorf("resolve image repository: %w", err)
	}
	imagePath := filepath.Join(rootReal, filepath.FromSlash(m.Image))
	imageReal, err := filepath.EvalSymlinks(imagePath)
	if err != nil {
		return VerifiedRelease{}, fmt.Errorf("resolve release image: %w", err)
	}
	rel, err := filepath.Rel(rootReal, imageReal)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return VerifiedRelease{}, errors.New("image path escapes the image repository")
	}
	bytes, err := VerifyImage(imageReal, m.ImageSHA256)
	if err != nil {
		return VerifiedRelease{}, err
	}
	return VerifiedRelease{Manifest: m, Image: imageReal, Bytes: bytes}, nil
}
