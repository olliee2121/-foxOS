package diag

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var replacements = []*regexp.Regexp{
	regexp.MustCompile(`/home/[^/\s]+`),
	regexp.MustCompile(`/run/user/[0-9]+`),
	regexp.MustCompile(`(?i)(password|passwd|token|secret|api[_-]?key)\s*[:=]\s*[^\s]+`),
	regexp.MustCompile(`(?i)(serial|machine-id|uuid)\s*[:=]\s*[^\s]+`),
}

func Redact(s string) string {
	s = strings.ReplaceAll(s, "\x00", "")
	for i, r := range replacements {
		value := "[REDACTED_PATH]"
		if i >= 2 {
			value = "$1=[REDACTED]"
		}
		s = r.ReplaceAllString(s, value)
	}
	return s
}

func commandOutput(name string, args ...string) string {
	ctx, cancel := contextWithTimeout(6 * time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	b, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("%s failed: %v\n%s", name, err, string(b))
	}
	return string(b)
}

func contextWithTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

func Create(path string) error {
	if filepath.Ext(path) != ".tar.gz" && !strings.HasSuffix(path, ".tgz") {
		return fmt.Errorf("support bundle path must end in .tar.gz or .tgz")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()
	files := map[string]string{
		"README.txt":          "olfoxOS support bundle. Review this archive before sharing it. Paths, tokens and machine identifiers are redacted where detected.\n",
		"os-release.txt":      commandOutput("cat", "/etc/os-release"),
		"kernel.txt":          commandOutput("uname", "-a"),
		"storage-summary.txt": commandOutput("lsblk", "-o", "NAME,TYPE,SIZE,FSTYPE,RO,MOUNTPOINTS"),
		"failed-services.txt": commandOutput("systemctl", "--failed", "--no-legend"),
		"kernel-warnings.txt": commandOutput("journalctl", "-b", "-k", "-p", "warning", "--no-pager", "-n", "250"),
	}
	for name, content := range files {
		b := []byte(Redact(content))
		h := &tar.Header{Name: name, Mode: 0600, Size: int64(len(b)), ModTime: time.Now()}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if _, err := tw.Write(b); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return f.Sync()
}

func CopyFile(dst string, src io.Reader, limit int64) error {
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	n, err := io.Copy(f, io.LimitReader(src, limit+1))
	if err != nil {
		return err
	}
	if n > limit {
		return fmt.Errorf("input exceeds limit")
	}
	return f.Sync()
}
