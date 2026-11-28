// Package nasagent exposes a narrowly scoped, rootless web API for NAS management.
// It intentionally has no desktop UI and never accepts arbitrary shell commands.
package nasagent

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"
)

const MaxUploadBytes int64 = 4 << 30

var (
	nameRE = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{1,39}$`)
	unitRE = regexp.MustCompile(`^[A-Za-z0-9_.@:-]+\.service$`)
)

type Config struct {
	NASID         string            `json:"nasId"`
	Name          string            `json:"name"`
	AllowedOrigin string            `json:"allowedOrigin"`
	TokenSHA256   string            `json:"tokenSha256"`
	Shares        map[string]string `json:"shares"`
	Services      map[string]string `json:"services"`
}

type Agent struct {
	config  Config
	started time.Time
}

type shareInfo struct {
	Name      string `json:"name"`
	Total     uint64 `json:"totalBytes"`
	Available uint64 `json:"availableBytes"`
	Used      uint64 `json:"usedBytes"`
}

type entry struct {
	Name      string `json:"name"`
	Directory bool   `json:"directory"`
	Size      int64  `json:"size"`
	Modified  string `json:"modified"`
}

func ValidateConfig(c Config) error {
	if len(c.NASID) != 32 {
		return errors.New("NAS ID must be 32 hexadecimal characters")
	}
	if _, err := hex.DecodeString(c.NASID); err != nil {
		return errors.New("NAS ID is not valid hexadecimal")
	}
	if !nameRE.MatchString(c.Name) {
		return errors.New("NAS name must be 2-40 letters, digits, underscores or hyphens")
	}
	u, err := url.Parse(c.AllowedOrigin)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("allowedOrigin must be one exact http(s) origin, without a path")
	}
	if u.Scheme == "http" && !isLoopbackHost(u.Host) {
		return errors.New("non-loopback website origins must use HTTPS")
	}
	if len(c.TokenSHA256) != 64 {
		return errors.New("tokenSha256 must contain a SHA-256 digest")
	}
	if _, err := hex.DecodeString(c.TokenSHA256); err != nil {
		return errors.New("tokenSha256 is invalid hexadecimal")
	}
	if len(c.Shares) == 0 {
		return errors.New("configure at least one share root")
	}
	for name, root := range c.Shares {
		if !nameRE.MatchString(name) || !filepath.IsAbs(root) {
			return fmt.Errorf("invalid share mapping %q", name)
		}
		st, err := os.Lstat(root)
		if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("share %q must point to an existing, real directory", name)
		}
	}
	for name, unit := range c.Services {
		if !nameRE.MatchString(name) || !unitRE.MatchString(unit) {
			return fmt.Errorf("invalid user service allowlist entry %q", name)
		}
	}
	return nil
}

func New(c Config) (*Agent, error) {
	if err := ValidateConfig(c); err != nil {
		return nil, err
	}
	return &Agent{config: c, started: time.Now()}, nil
}

func (a *Agent) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/info", a.info)
	mux.HandleFunc("GET /v1/status", a.status)
	mux.HandleFunc("GET /v1/shares", a.shares)
	mux.HandleFunc("GET /v1/shares/{share}/files", a.listFiles)
	mux.HandleFunc("POST /v1/shares/{share}/upload", a.upload)
	mux.HandleFunc("GET /v1/shares/{share}/download", a.download)
	mux.HandleFunc("GET /v1/services", a.services)
	mux.HandleFunc("POST /v1/services/{service}/start", a.startService)
	mux.HandleFunc("POST /v1/services/{service}/stop", a.stopService)
	return a.middleware(mux)
}

func (a *Agent) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != a.config.AllowedOrigin {
			http.Error(w, "website origin is not allowed", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Origin", a.config.AllowedOrigin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "300")
			if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
				w.Header().Set("Access-Control-Allow-Private-Network", "true")
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		digest := sha256.Sum256([]byte(provided))
		expected, _ := hex.DecodeString(a.config.TokenSHA256)
		if provided == "" || len(expected) != len(digest) || subtle.ConstantTimeCompare(digest[:], expected) != 1 {
			http.Error(w, "invalid NAS pairing token", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", a.config.AllowedOrigin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func (a *Agent) info(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"nasId": a.config.NASID, "name": a.config.Name, "agent": "olfox-nas-agent", "apiVersion": 1, "features": []string{"health", "storage", "file-browser", "upload-download", "allowlisted-user-services"}})
}

func (a *Agent) status(w http.ResponseWriter, r *http.Request) {
	host, _ := os.Hostname()
	var memTotal, memAvailable uint64
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == "MemTotal:" {
				memTotal, _ = parseKiB(fields[1])
			}
			if len(fields) >= 2 && fields[0] == "MemAvailable:" {
				memAvailable, _ = parseKiB(fields[1])
			}
		}
	}
	var uptimeSeconds float64
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		fields := strings.Fields(string(b))
		if len(fields) > 0 {
			_, _ = fmt.Sscanf(fields[0], "%f", &uptimeSeconds)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"hostname": host, "os": runtime.GOOS, "architecture": runtime.GOARCH, "uptimeSeconds": uptimeSeconds, "memoryTotalKiB": memTotal, "memoryAvailableKiB": memAvailable, "agentUptimeSeconds": int64(time.Since(a.started).Seconds())})
}
func parseKiB(s string) (uint64, error) { var n uint64; _, err := fmt.Sscan(s, &n); return n, err }

func (a *Agent) shares(w http.ResponseWriter, r *http.Request) {
	out := make([]shareInfo, 0, len(a.config.Shares))
	for name, root := range a.config.Shares {
		var st syscall.Statfs_t
		if err := syscall.Statfs(root, &st); err != nil {
			continue
		}
		total := st.Blocks * uint64(st.Bsize)
		free := st.Bavail * uint64(st.Bsize)
		out = append(out, shareInfo{Name: name, Total: total, Available: free, Used: total - (st.Bfree * uint64(st.Bsize))})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	writeJSON(w, http.StatusOK, map[string]any{"shares": out})
}

func (a *Agent) shareRoot(name string) (string, error) {
	root, ok := a.config.Shares[name]
	if !ok {
		return "", errors.New("share is not configured")
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	st, err := os.Lstat(root)
	if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("share root is unsafe")
	}
	return real, nil
}

// resolvePath rejects traversal and symlinks in every existing component. Missing
// final paths are allowed only for a new upload and must have an existing parent.
func resolvePath(root, requested string, allowMissing bool) (string, error) {
	requested = strings.ReplaceAll(requested, "\\", "/")
	if strings.ContainsRune(requested, 0) || strings.HasPrefix(requested, "/") {
		return "", errors.New("absolute or invalid paths are not allowed")
	}
	clean := filepath.Clean(filepath.FromSlash(requested))
	if clean == "." {
		return root, nil
	}
	if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", errors.New("path escapes the share")
	}
	full := filepath.Join(root, clean)
	rel, err := filepath.Rel(root, full)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", errors.New("path escapes the share")
	}
	parts := strings.Split(rel, string(os.PathSeparator))
	current := root
	for i, part := range parts {
		current = filepath.Join(current, part)
		st, err := os.Lstat(current)
		if os.IsNotExist(err) && allowMissing && i == len(parts)-1 {
			return current, nil
		}
		if err != nil {
			return "", err
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("symlink traversal is blocked")
		}
		if i < len(parts)-1 && !st.IsDir() {
			return "", errors.New("path component is not a directory")
		}
	}
	return current, nil
}

func (a *Agent) listFiles(w http.ResponseWriter, r *http.Request) {
	root, err := a.shareRoot(r.PathValue("share"))
	if err != nil {
		writeError(w, 404, err)
		return
	}
	p, err := resolvePath(root, r.URL.Query().Get("path"), false)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	items, err := os.ReadDir(p)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	out := make([]entry, 0, len(items))
	for _, item := range items {
		if item.Type()&os.ModeSymlink != 0 {
			continue
		}
		info, err := item.Info()
		if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
			continue
		}
		out = append(out, entry{Name: item.Name(), Directory: info.IsDir(), Size: info.Size(), Modified: info.ModTime().UTC().Format(time.RFC3339)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Directory != out[j].Directory {
			return out[i].Directory
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	writeJSON(w, 200, map[string]any{"path": r.URL.Query().Get("path"), "entries": out})
}

func (a *Agent) upload(w http.ResponseWriter, r *http.Request) {
	root, err := a.shareRoot(r.PathValue("share"))
	if err != nil {
		writeError(w, 404, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadBytes+(2<<20))
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeError(w, 400, fmt.Errorf("read upload: %w", err))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, 400, errors.New("choose a file"))
		return
	}
	defer file.Close()
	name := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	if header.Size <= 0 || header.Size > MaxUploadBytes {
		writeError(w, 400, errors.New("file is empty or exceeds the 4 GiB limit"))
		return
	}
	if name == "." || name == "" || strings.ContainsAny(name, "\r\n") || len(name) > 180 {
		writeError(w, 400, errors.New("invalid file name"))
		return
	}
	dirPath, err := resolvePath(root, r.FormValue("path"), false)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	info, err := os.Stat(dirPath)
	if err != nil || !info.IsDir() {
		writeError(w, 400, errors.New("upload destination must be an existing directory"))
		return
	}
	var diskSpace syscall.Statfs_t
	if err := syscall.Statfs(dirPath, &diskSpace); err != nil {
		writeError(w, 500, fmt.Errorf("check NAS share storage: %w", err))
		return
	}
	available := int64(diskSpace.Bavail) * int64(diskSpace.Bsize)
	if available < header.Size || available-header.Size < 128<<20 {
		writeError(w, http.StatusInsufficientStorage, errors.New("not enough share space for this upload while preserving a 128 MiB reserve"))
		return
	}
	dest, err := resolvePath(root, filepath.ToSlash(filepath.Join(r.FormValue("path"), name)), true)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	if _, err := os.Lstat(dest); err == nil {
		writeError(w, 409, errors.New("a file with that name already exists; overwrite is disabled"))
		return
	} else if !os.IsNotExist(err) {
		writeError(w, 400, err)
		return
	}
	tmp, err := os.CreateTemp(dirPath, ".olfox-upload-*.part")
	if err != nil {
		writeError(w, 500, err)
		return
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0640); err != nil {
		tmp.Close()
		writeError(w, 500, err)
		return
	}
	n, err := io.Copy(tmp, io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		tmp.Close()
		writeError(w, 400, err)
		return
	}
	if n == 0 || n > MaxUploadBytes {
		tmp.Close()
		writeError(w, 400, errors.New("file is empty or exceeds the 4 GiB limit"))
		return
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		writeError(w, 500, err)
		return
	}
	if err := tmp.Close(); err != nil {
		writeError(w, 500, err)
		return
	}
	if err := os.Link(tmp.Name(), dest); err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 201, map[string]any{"uploaded": true, "name": name, "size": n, "contentType": mime.TypeByExtension(filepath.Ext(name))})
}

func (a *Agent) download(w http.ResponseWriter, r *http.Request) {
	root, err := a.shareRoot(r.PathValue("share"))
	if err != nil {
		writeError(w, 404, err)
		return
	}
	p, err := resolvePath(root, r.URL.Query().Get("path"), false)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	st, err := os.Stat(p)
	if err != nil || !st.Mode().IsRegular() {
		writeError(w, 400, errors.New("download target must be a regular file"))
		return
	}
	f, err := os.Open(p)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(p)))
	http.ServeContent(w, r, filepath.Base(p), st.ModTime(), f)
}

func (a *Agent) services(w http.ResponseWriter, r *http.Request) {
	out := make([]map[string]string, 0, len(a.config.Services))
	for name, unit := range a.config.Services {
		state := serviceState(unit)
		out = append(out, map[string]string{"id": name, "unit": unit, "state": state})
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["id"] < out[j]["id"] })
	writeJSON(w, 200, map[string]any{"services": out})
}
func serviceState(unit string) string {
	ctx, cancel := contextTimeout(3 * time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "systemctl", "--user", "is-active", unit).CombinedOutput()
	if err != nil {
		state := strings.TrimSpace(string(out))
		if state == "" {
			return "unavailable"
		}
		return state
	}
	return "active"
}
func contextTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}
func (a *Agent) serviceAction(w http.ResponseWriter, r *http.Request, action string) {
	unit, ok := a.config.Services[r.PathValue("service")]
	if !ok {
		writeError(w, 404, errors.New("service is not allowlisted"))
		return
	}
	ctx, cancel := contextTimeout(15 * time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "systemctl", "--user", action, unit).CombinedOutput()
	if err != nil {
		writeError(w, 400, fmt.Errorf("user service %s failed: %s", action, strings.TrimSpace(string(out))))
		return
	}
	writeJSON(w, 200, map[string]any{"service": r.PathValue("service"), "state": map[string]string{"start": "active", "stop": "inactive"}[action]})
}
func (a *Agent) startService(w http.ResponseWriter, r *http.Request) { a.serviceAction(w, r, "start") }
func (a *Agent) stopService(w http.ResponseWriter, r *http.Request)  { a.serviceAction(w, r, "stop") }

func isLoopbackHost(value string) bool {
	host := value
	if h, _, err := net.SplitHostPort(value); err == nil {
		host = h
	} else {
		host = strings.Trim(value, "[]")
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}
