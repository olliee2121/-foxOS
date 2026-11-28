// Package backup provides bounded, authenticated, encrypted user-data snapshots.
// The v1 format deliberately backs up one selected data tree; it never includes
// system images, boot metadata or partition tables.
package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	Magic             = "OLFOXBACKUP1\n"
	SaltSize          = 16
	NonceSize         = 12
	KeySize           = 32
	PBKDF2Iterations  = 250000
	MaxSnapshotBytes  = int64(512 * 1024 * 1024)
	MaxSnapshotFiles  = 100000
	MaxSnapshotFile   = int64(128 * 1024 * 1024)
	MaxArchiveEntries = 100000
)

type Info struct {
	Format    string    `json:"format"`
	CreatedAt time.Time `json:"createdAt"`
	Cipher    string    `json:"cipher"`
	KDF       string    `json:"kdf"`
	KDFRounds int       `json:"kdfRounds"`
	MaxBytes  int64     `json:"maxBytes"`
	DataOnly  bool      `json:"dataOnly"`
}

func derive(password, salt []byte) []byte { return pbkdf2(password, salt, PBKDF2Iterations, KeySize) }

// pbkdf2 implements PBKDF2-HMAC-SHA256 using only the Go standard library.
func pbkdf2(password, salt []byte, rounds, keyLen int) []byte {
	hLen := sha256.Size
	blocks := (keyLen + hLen - 1) / hLen
	out := make([]byte, 0, blocks*hLen)
	for block := 1; block <= blocks; block++ {
		msg := make([]byte, len(salt)+4)
		copy(msg, salt)
		binary.BigEndian.PutUint32(msg[len(salt):], uint32(block))
		mac := hmac.New(sha256.New, password)
		_, _ = mac.Write(msg)
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < rounds; i++ {
			mac = hmac.New(sha256.New, password)
			_, _ = mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

func validPassword(password string) error {
	if len(password) < 12 {
		return errors.New("backup passphrase must contain at least 12 bytes")
	}
	if len(password) > 1024 {
		return errors.New("backup passphrase is too long")
	}
	return nil
}

func safeRel(rel string) (string, error) {
	// POSIX tar conventionally appends one slash to directory names.
	if strings.HasSuffix(rel, "/") {
		rel = strings.TrimSuffix(rel, "/")
	}
	if rel == "" || filepath.IsAbs(rel) || strings.ContainsRune(rel, '\\') || strings.Contains(rel, ":") {
		return "", fmt.Errorf("unsafe archive path %q", rel)
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("unsafe archive path %q", rel)
		}
	}
	clean := filepath.Clean(rel)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("unsafe archive path %q", rel)
	}
	return clean, nil
}

func Create(source, destination, password string) error {
	if err := validPassword(password); err != nil {
		return err
	}
	root, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	if forbiddenSource(root) {
		return errors.New("system and recovery paths cannot be backed up as user data")
	}
	rootInfo, err := os.Lstat(root)
	if err != nil {
		return err
	}
	if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return errors.New("backup source must be a real directory")
	}

	var plain bytes.Buffer
	gz := gzip.NewWriter(&plain)
	tarw := tar.NewWriter(gz)
	count := 0
	var total int64
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root {
			return nil
		}
		if count >= MaxSnapshotFiles {
			return errors.New("backup contains too many files")
		}
		count++
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symbolic links are not followed: %s", path)
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("special file is not supported: %s", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel, err = safeRel(rel)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		mode := info.Mode().Perm() & 0755
		if info.IsDir() {
			mode = 0700
		}
		h := &tar.Header{Name: name, Mode: int64(mode), ModTime: info.ModTime().UTC(), Typeflag: tar.TypeReg, Format: tar.FormatPAX}
		if info.IsDir() {
			h.Typeflag = tar.TypeDir
			h.Name += "/"
			h.Size = 0
			return tarw.WriteHeader(h)
		}
		if info.Size() < 0 || info.Size() > MaxSnapshotFile {
			return fmt.Errorf("file exceeds backup limit: %s", name)
		}
		if total > MaxSnapshotBytes-info.Size() {
			return errors.New("backup exceeds the 512 MiB v1 snapshot limit")
		}
		h.Size = info.Size()
		if err := tarw.WriteHeader(h); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		written, copyErr := io.CopyN(tarw, f, info.Size())
		closeErr := f.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		if written != info.Size() {
			return io.ErrUnexpectedEOF
		}
		total += written
		return nil
	})
	if walkErr != nil {
		_ = tarw.Close()
		_ = gz.Close()
		return walkErr
	}
	if err := tarw.Close(); err != nil {
		_ = gz.Close()
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	if plain.Len() > int(MaxSnapshotBytes) {
		return errors.New("compressed backup exceeds size limit")
	}

	salt := make([]byte, SaltSize)
	nonce := make([]byte, NonceSize)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	key := derive([]byte(password), salt)
	defer zero(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	aad := []byte(Magic)
	ciphertext := gcm.Seal(nil, nonce, plain.Bytes(), aad)

	if _, err := os.Lstat(destination); err == nil {
		return errors.New("backup destination already exists; choose a new filename to avoid overwriting data")
	} else if !os.IsNotExist(err) {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(destination), ".olfox-backup-*")
	if err != nil {
		return err
	}
	tmp := out.Name()
	ok := false
	defer func() {
		_ = out.Close()
		if !ok {
			_ = os.Remove(tmp)
		}
	}()
	if err := out.Chmod(0600); err != nil {
		return err
	}
	if _, err := out.Write([]byte(Magic)); err != nil {
		return err
	}
	if _, err := out.Write(salt); err != nil {
		return err
	}
	if _, err := out.Write(nonce); err != nil {
		return err
	}
	if _, err := out.Write(ciphertext); err != nil {
		return err
	}
	if err := out.Sync(); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, destination); err != nil {
		return err
	}
	ok = true
	return nil
}

func Inspect(path string) (Info, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return Info{}, err
	}
	if !st.Mode().IsRegular() || st.Mode()&os.ModeSymlink != 0 {
		return Info{}, errors.New("backup must be a regular, non-symlink file")
	}
	f, err := os.Open(path)
	if err != nil {
		return Info{}, err
	}
	defer f.Close()
	buf := make([]byte, len(Magic))
	if _, err := io.ReadFull(f, buf); err != nil {
		return Info{}, err
	}
	if string(buf) != Magic {
		return Info{}, errors.New("not an olfoxOS backup or unsupported format")
	}
	if st.Size() < int64(len(Magic)+SaltSize+NonceSize+16) || st.Size() > MaxSnapshotBytes+int64(len(Magic)+SaltSize+NonceSize+32) {
		return Info{}, errors.New("backup size is outside supported bounds")
	}
	return Info{Format: "olfoxOS backup v1", Cipher: "AES-256-GCM", KDF: "PBKDF2-HMAC-SHA256", KDFRounds: PBKDF2Iterations, MaxBytes: MaxSnapshotBytes, DataOnly: true}, nil
}

func forbiddenSource(path string) bool {
	for _, root := range []string{"/", "/etc", "/usr", "/boot", "/recovery", "/var/lib/olfoxos", "/var/lib/flatpak", "/data"} {
		if path == root || strings.HasPrefix(path, root+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

func Restore(path, destination, password string) error {
	if err := validPassword(password); err != nil {
		return err
	}
	if _, err := Inspect(path); err != nil {
		return err
	}
	if _, err := os.Lstat(destination); err == nil {
		return errors.New("restore destination already exists; choose a new empty folder to protect existing data")
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	magic := make([]byte, len(Magic))
	if _, err := io.ReadFull(f, magic); err != nil {
		return err
	}
	salt := make([]byte, SaltSize)
	if _, err := io.ReadFull(f, salt); err != nil {
		return err
	}
	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(f, nonce); err != nil {
		return err
	}
	ciphertext, err := io.ReadAll(io.LimitReader(f, MaxSnapshotBytes+64))
	if err != nil {
		return err
	}
	if int64(len(ciphertext)) > MaxSnapshotBytes+64 {
		return errors.New("encrypted backup exceeds size limit")
	}
	key := derive([]byte(password), salt)
	defer zero(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, []byte(Magic))
	if err != nil {
		return errors.New("backup authentication failed: incorrect passphrase or damaged file")
	}
	if int64(len(plain)) > MaxSnapshotBytes {
		return errors.New("decrypted snapshot exceeds size limit")
	}
	return extract(plain, destination)
}

func extract(plain []byte, destination string) error {
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".olfox-restore-*")
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.RemoveAll(stage)
		}
	}()
	gz, err := gzip.NewReader(bytes.NewReader(plain))
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	seen := map[string]bool{}
	var total int64
	count := 0
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			_ = gz.Close()
			return err
		}
		count++
		if count > MaxArchiveEntries {
			_ = gz.Close()
			return errors.New("snapshot has too many archive entries")
		}
		name, err := safeRel(filepath.FromSlash(h.Name))
		if err != nil {
			_ = gz.Close()
			return err
		}
		if seen[name] {
			_ = gz.Close()
			return fmt.Errorf("duplicate archive path %q", name)
		}
		seen[name] = true
		target := filepath.Join(stage, name)
		rel, err := filepath.Rel(stage, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			_ = gz.Close()
			return errors.New("archive path escapes restore directory")
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0700); err != nil {
				_ = gz.Close()
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if h.Size < 0 || h.Size > MaxSnapshotFile || total > MaxSnapshotBytes-h.Size {
				_ = gz.Close()
				return errors.New("archive file exceeds restore limits")
			}
			if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
				_ = gz.Close()
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				_ = gz.Close()
				return err
			}
			written, copyErr := io.CopyN(out, tr, h.Size)
			closeErr := out.Close()
			if copyErr != nil {
				_ = gz.Close()
				return copyErr
			}
			if closeErr != nil {
				_ = gz.Close()
				return closeErr
			}
			if written != h.Size {
				_ = gz.Close()
				return io.ErrUnexpectedEOF
			}
			mode := os.FileMode(h.Mode) & 0644
			if mode == 0 {
				mode = 0600
			}
			if err := os.Chmod(target, mode); err != nil {
				_ = gz.Close()
				return err
			}
			total += written
		default:
			_ = gz.Close()
			return fmt.Errorf("unsupported archive object type %d", h.Typeflag)
		}
	}
	if err := gz.Close(); err != nil {
		return err
	}
	if err := os.Rename(stage, destination); err != nil {
		return err
	}
	committed = true
	return nil
}

func zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
