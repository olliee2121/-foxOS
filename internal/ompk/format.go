package ompk

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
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
	"sort"
	"strings"

	"github.com/olliee2121/olfoxos/internal/permissions"
)

const (
	SchemaVersion  = 2
	MaxPackageSize = int64(1024 * 1024 * 1024)
	MaxEntries     = 10000
)

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,127}$`)
var permissionPattern = regexp.MustCompile(`^[a-z][a-z0-9._-]{1,63}$`)

type Manifest struct {
	Schema         int               `json:"schema"`
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Version        string            `json:"version"`
	Runtime        string            `json:"runtime"`
	Entry          string            `json:"entry"`
	Publisher      string            `json:"publisher"`
	PublisherKeyID string            `json:"publisherKeyId"`
	Permissions    []string          `json:"permissions"`
	Files          map[string]string `json:"files"`
}

type VerifiedPackage struct {
	Manifest Manifest
	Path     string
	Size     int64
}

func ValidateID(id string) error {
	if !idPattern.MatchString(id) {
		return fmt.Errorf("invalid package id %q", id)
	}
	return nil
}

func cleanRelative(p string) (string, error) {
	if p == "" || strings.ContainsRune(p, '\\') || strings.HasPrefix(p, "/") || strings.Contains(p, ":") {
		return "", fmt.Errorf("unsafe package path %q", p)
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(p)))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("unsafe package path %q", p)
	}
	return clean, nil
}

func LoadPublicKey(path string) (ed25519.PublicKey, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) == ed25519.PublicKeySize {
		return ed25519.PublicKey(append([]byte(nil), trimmed...)), nil
	}
	if decoded, e := hex.DecodeString(string(trimmed)); e == nil && len(decoded) == ed25519.PublicKeySize {
		return ed25519.PublicKey(decoded), nil
	}
	if decoded, e := base64.StdEncoding.DecodeString(string(trimmed)); e == nil && len(decoded) == ed25519.PublicKeySize {
		return ed25519.PublicKey(decoded), nil
	}
	return nil, fmt.Errorf("%s is not a valid Ed25519 public key", path)
}

func GenerateKeyPair(privatePath, publicPath string) error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(privatePath), 0700); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(publicPath), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(privatePath, []byte(hex.EncodeToString(priv)+"\n"), 0600); err != nil {
		return err
	}
	if err := os.WriteFile(publicPath, []byte(hex.EncodeToString(pub)+"\n"), 0644); err != nil {
		return err
	}
	return nil
}

func LoadPrivateKey(path string) (ed25519.PrivateKey, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.Mode().Perm()&0077 != 0 && os.Geteuid() == 0 {
		return nil, fmt.Errorf("private key permissions are too broad: %o", st.Mode().Perm())
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	decoded, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(decoded) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("%s is not a valid Ed25519 private key", path)
	}
	return ed25519.PrivateKey(decoded), nil
}

func LoadKeyring(dir string) (map[string]ed25519.PublicKey, error) {
	out := map[string]ed25519.PublicKey{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".pub") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".pub")
		if err := ValidateID(id); err != nil {
			continue
		}
		key, err := LoadPublicKey(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out[id] = key
	}
	return out, nil
}

func readZip(path string) (*zip.ReadCloser, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("package must be a regular file")
	}
	if st.Size() <= 0 || st.Size() > MaxPackageSize {
		return nil, fmt.Errorf("package size must be between 1 byte and %d bytes", MaxPackageSize)
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("open package: %w", err)
	}
	if len(zr.File) > MaxEntries {
		zr.Close()
		return nil, fmt.Errorf("package contains too many entries")
	}
	seen := map[string]bool{}
	var expanded uint64
	for _, f := range zr.File {
		name, e := cleanRelative(f.Name)
		if e != nil {
			zr.Close()
			return nil, e
		}
		if seen[name] {
			zr.Close()
			return nil, fmt.Errorf("duplicate archive entry %q", name)
		}
		seen[name] = true
		mode := f.Mode()
		if mode&os.ModeSymlink != 0 || (mode.Type() != 0 && !mode.IsDir()) {
			zr.Close()
			return nil, fmt.Errorf("non-regular archive entry %q is not allowed", name)
		}
		if f.UncompressedSize64 > uint64(MaxPackageSize) {
			zr.Close()
			return nil, fmt.Errorf("entry %q is too large", name)
		}
		if ^uint64(0)-expanded < f.UncompressedSize64 || expanded+f.UncompressedSize64 > uint64(MaxPackageSize) {
			zr.Close()
			return nil, fmt.Errorf("expanded package exceeds %d bytes", MaxPackageSize)
		}
		expanded += f.UncompressedSize64
	}
	return zr, nil
}

func readEntry(f *zip.File, limit int64) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("archive entry %q exceeds the %d-byte limit", f.Name, limit)
	}
	return data, nil
}

func Verify(path string, keyring map[string]ed25519.PublicKey) (VerifiedPackage, error) {
	zr, err := readZip(path)
	if err != nil {
		return VerifiedPackage{}, err
	}
	defer zr.Close()
	entries := map[string]*zip.File{}
	for _, f := range zr.File {
		entries[f.Name] = f
	}
	mf, ok := entries["manifest.json"]
	if !ok {
		return VerifiedPackage{}, errors.New("manifest.json is missing")
	}
	sf, ok := entries["manifest.sig"]
	if !ok {
		return VerifiedPackage{}, errors.New("manifest.sig is missing")
	}
	manifestBytes, err := readEntry(mf, 4*1024*1024)
	if err != nil {
		return VerifiedPackage{}, err
	}
	sigBytes, err := readEntry(sf, 4096)
	if err != nil {
		return VerifiedPackage{}, err
	}
	var m Manifest
	if err := json.Unmarshal(manifestBytes, &m); err != nil {
		return VerifiedPackage{}, fmt.Errorf("parse manifest: %w", err)
	}
	if m.Schema != SchemaVersion {
		return VerifiedPackage{}, fmt.Errorf("unsupported OMPK schema %d", m.Schema)
	}
	if err := ValidateID(m.ID); err != nil {
		return VerifiedPackage{}, err
	}
	if m.ID == "olfox" {
		return VerifiedPackage{}, errors.New("Olfox is a built-in immutable system component and cannot be replaced by an app package")
	}
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Version) == "" || strings.TrimSpace(m.Publisher) == "" {
		return VerifiedPackage{}, errors.New("manifest name, version and publisher are required")
	}
	if m.Runtime != "native" && m.Runtime != "web" && m.Runtime != "cli" {
		return VerifiedPackage{}, fmt.Errorf("unsupported runtime %q", m.Runtime)
	}
	entry, err := cleanRelative(m.Entry)
	if err != nil {
		return VerifiedPackage{}, fmt.Errorf("entry: %w", err)
	}
	if _, ok := m.Files[entry]; !ok {
		return VerifiedPackage{}, errors.New("entry is not listed in manifest files")
	}
	pub, ok := keyring[m.PublisherKeyID]
	if !ok {
		return VerifiedPackage{}, fmt.Errorf("publisher key %q is not trusted", m.PublisherKeyID)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigBytes)))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return VerifiedPackage{}, errors.New("invalid Ed25519 package signature")
	}
	if !ed25519.Verify(pub, manifestBytes, sig) {
		return VerifiedPackage{}, errors.New("package signature verification failed")
	}
	if err := permissions.Validate(m.ID, m.Permissions); err != nil {
		return VerifiedPackage{}, fmt.Errorf("package permission policy: %w", err)
	}
	if len(m.Files) == 0 || len(m.Files) > MaxEntries-2 {
		return VerifiedPackage{}, errors.New("invalid payload file count")
	}
	want := map[string]bool{"manifest.json": true, "manifest.sig": true}
	for name, digest := range m.Files {
		clean, e := cleanRelative(name)
		if e != nil || clean != name {
			return VerifiedPackage{}, fmt.Errorf("invalid payload name %q", name)
		}
		if len(digest) != sha256.Size*2 {
			return VerifiedPackage{}, fmt.Errorf("invalid SHA-256 for %q", name)
		}
		if _, e := hex.DecodeString(digest); e != nil {
			return VerifiedPackage{}, fmt.Errorf("invalid SHA-256 for %q", name)
		}
		archiveName := "payload/" + name
		f, exists := entries[archiveName]
		if !exists {
			return VerifiedPackage{}, fmt.Errorf("payload file %q is missing", name)
		}
		data, e := readEntry(f, MaxPackageSize)
		if e != nil {
			return VerifiedPackage{}, e
		}
		sum := sha256.Sum256(data)
		if !strings.EqualFold(hex.EncodeToString(sum[:]), digest) {
			return VerifiedPackage{}, fmt.Errorf("SHA-256 mismatch for %q", name)
		}
		want[archiveName] = true
	}
	for name := range entries {
		if !want[name] {
			return VerifiedPackage{}, fmt.Errorf("unlisted archive entry %q", name)
		}
	}
	st, _ := os.Stat(path)
	return VerifiedPackage{Manifest: m, Path: path, Size: st.Size()}, nil
}

func Build(sourceDir, outPath, keyID, privateKeyPath string) error {
	priv, err := LoadPrivateKey(privateKeyPath)
	if err != nil {
		return err
	}
	manifestPath := filepath.Join(sourceDir, "manifest.json")
	manifestInfo, err := os.Lstat(manifestPath)
	if err != nil {
		return fmt.Errorf("inspect manifest.json: %w", err)
	}
	if !manifestInfo.Mode().IsRegular() {
		return errors.New("manifest.json must be a regular file, not a symlink or special file")
	}
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest.json: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(manifestBytes, &m); err != nil {
		return err
	}
	if m.Schema != SchemaVersion {
		return fmt.Errorf("manifest schema must be %d", SchemaVersion)
	}
	if err := ValidateID(m.ID); err != nil {
		return err
	}
	if m.ID == "olfox" {
		return errors.New("Olfox is a built-in immutable system component and cannot be packaged as a third-party app")
	}
	if err := permissions.Validate(m.ID, m.Permissions); err != nil {
		return fmt.Errorf("package permission policy: %w", err)
	}
	m.PublisherKeyID = keyID
	m.Files = map[string]string{}
	payload := filepath.Join(sourceDir, "payload")
	payloadInfo, err := os.Lstat(payload)
	if err != nil {
		return fmt.Errorf("inspect payload directory: %w", err)
	}
	if !payloadInfo.IsDir() || payloadInfo.Mode()&os.ModeSymlink != 0 {
		return errors.New("payload must be a real directory")
	}
	err = filepath.WalkDir(payload, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("payload entry %s is not a regular file", p)
		}
		rel, e := filepath.Rel(payload, p)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		if _, e := cleanRelative(rel); e != nil {
			return e
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if int64(len(b)) > MaxPackageSize {
			return fmt.Errorf("payload entry %s too large", rel)
		}
		sum := sha256.Sum256(b)
		m.Files[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		return fmt.Errorf("scan payload: %w", err)
	}
	if len(m.Files) == 0 {
		return errors.New("payload directory is empty")
	}
	if _, ok := m.Files[m.Entry]; !ok {
		return errors.New("manifest entry does not exist in payload")
	}
	m.PublisherKeyID = keyID
	manifestBytes, err = json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	sig := ed25519.Sign(priv, manifestBytes)
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(outPath), ".ompk-build-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if err := f.Chmod(0644); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	zw := zip.NewWriter(f)
	write := func(name string, data []byte, mode os.FileMode) error {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(mode)
		w, e := zw.CreateHeader(h)
		if e != nil {
			return e
		}
		_, e = w.Write(data)
		return e
	}
	err = write("manifest.json", manifestBytes, 0644)
	if err == nil {
		err = write("manifest.sig", []byte(base64.StdEncoding.EncodeToString(sig)+"\n"), 0644)
	}
	if err == nil {
		names := make([]string, 0, len(m.Files))
		for name := range m.Files {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			b, e := os.ReadFile(filepath.Join(payload, filepath.FromSlash(name)))
			if e != nil {
				err = e
				break
			}
			if e = write("payload/"+name, b, 0644); e != nil {
				err = e
				break
			}
		}
	}
	closeErr := zw.Close()
	if err == nil {
		err = f.Sync()
	}
	fileErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = fileErr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, outPath); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func Install(packagePath, appsDir string, keyring map[string]ed25519.PublicKey) (VerifiedPackage, error) {
	v, err := Verify(packagePath, keyring)
	if err != nil {
		return VerifiedPackage{}, err
	}
	if err := os.MkdirAll(appsDir, 0755); err != nil {
		return VerifiedPackage{}, err
	}
	dest := filepath.Join(appsDir, v.Manifest.ID+".ompk")
	out, err := os.CreateTemp(appsDir, ".ompk-install-*")
	if err != nil {
		return VerifiedPackage{}, err
	}
	tmp := out.Name()
	in, err := os.Open(packagePath)
	if err != nil {
		return VerifiedPackage{}, err
	}
	defer in.Close()
	if err := out.Chmod(0644); err != nil {
		out.Close()
		os.Remove(tmp)
		return VerifiedPackage{}, err
	}
	_, copyErr := io.Copy(out, io.LimitReader(in, MaxPackageSize+1))
	syncErr := out.Sync()
	closeErr := out.Close()
	if copyErr != nil {
		os.Remove(tmp)
		return VerifiedPackage{}, copyErr
	}
	if syncErr != nil {
		os.Remove(tmp)
		return VerifiedPackage{}, syncErr
	}
	if closeErr != nil {
		os.Remove(tmp)
		return VerifiedPackage{}, closeErr
	}
	if err := os.Rename(tmp, dest); err != nil {
		os.Remove(tmp)
		return VerifiedPackage{}, err
	}
	return v, nil
}

func Remove(id, appsDir string) error {
	if err := ValidateID(id); err != nil {
		return err
	}
	p := filepath.Join(appsDir, id+".ompk")
	if err := os.Remove(p); err != nil {
		return err
	}
	return nil
}

func UserDataDir(home, id string) (string, error) {
	if err := ValidateID(id); err != nil {
		return "", err
	}
	if home == "" {
		return "", errors.New("home directory is empty")
	}
	root := filepath.Join(home, ".local", "share", "om", "apps")
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(absRoot, id)
	if err := os.MkdirAll(dest, 0700); err != nil {
		return "", err
	}
	if err := os.Chmod(dest, 0700); err != nil {
		return "", err
	}
	return dest, nil
}

func UserConfigDir(home, id string) (string, error) {
	if err := ValidateID(id); err != nil {
		return "", err
	}
	if home == "" {
		return "", errors.New("home directory is empty")
	}
	root := filepath.Join(home, ".config", "om", "apps")
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(absRoot, id)
	if err := os.MkdirAll(dest, 0700); err != nil {
		return "", err
	}
	if err := os.Chmod(dest, 0700); err != nil {
		return "", err
	}
	return dest, nil
}

func ReadManifest(path string) (Manifest, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return Manifest{}, err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "manifest.json" {
			b, err := readEntry(f, 4*1024*1024)
			if err != nil {
				return Manifest{}, err
			}
			var m Manifest
			if err := json.Unmarshal(b, &m); err != nil {
				return Manifest{}, err
			}
			if err := ValidateID(m.ID); err != nil {
				return Manifest{}, err
			}
			return m, nil
		}
	}
	return Manifest{}, errors.New("manifest.json is missing")
}
