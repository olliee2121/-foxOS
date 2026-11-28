package vm

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	webUploadLimit = int64(16 << 30)
	webMemoryLimit = int64(16 << 20)
)

type WebAPI struct {
	manager *Manager
	origin  string
	token   string
}

type importedMedia struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Format      string `json:"format"`
	Size        int64  `json:"size"`
	VirtualSize int64  `json:"virtualSize,omitempty"`
	File        string `json:"-"`
}

type createVMRequest struct {
	Name             string `json:"name"`
	CPUs             int    `json:"cpus"`
	MemoryMiB        int    `json:"memoryMiB"`
	DiskGiB          int    `json:"diskGiB"`
	InstallerMediaID string `json:"installerMediaId,omitempty"`
	DiskMediaID      string `json:"diskMediaId,omitempty"`
}

func NewWebAPI(manager *Manager, allowedOrigin string) (*WebAPI, error) {
	if manager == nil {
		return nil, errors.New("VM manager is required")
	}
	u, err := url.Parse(allowedOrigin)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("allowed website origin must be an exact http(s) origin, without a path")
	}
	if u.Scheme == "http" && !isLoopbackHost(u.Host) {
		return nil, errors.New("non-loopback website origins must use HTTPS")
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("create web session token: %w", err)
	}
	return &WebAPI{manager: manager, origin: strings.TrimRight(allowedOrigin, "/"), token: hex.EncodeToString(b)}, nil
}

func isLoopbackHost(value string) bool {
	host := value
	if h, _, err := net.SplitHostPort(value); err == nil {
		host = h
	} else {
		host = strings.Trim(host, "[]")
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (a *WebAPI) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/session", a.session)
	mux.HandleFunc("GET /api/v1/health", a.health)
	mux.HandleFunc("GET /api/v1/media", a.listMedia)
	mux.HandleFunc("POST /api/v1/media", a.importMedia)
	mux.HandleFunc("GET /api/v1/vms", a.listVMs)
	mux.HandleFunc("POST /api/v1/vms", a.createVM)
	mux.HandleFunc("GET /api/v1/vms/{name}/status", a.vmStatus)
	mux.HandleFunc("GET /api/v1/vms/{name}/logs", a.vmLogs)
	mux.HandleFunc("POST /api/v1/vms/{name}/start", a.vmStart)
	mux.HandleFunc("POST /api/v1/vms/{name}/stop", a.vmStop)
	mux.HandleFunc("DELETE /api/v1/vms/{name}", a.vmRemove)
	return a.guard(mux)
}

func (a *WebAPI) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remoteHost, _, err := net.SplitHostPort(r.RemoteAddr)
		remoteIP := net.ParseIP(remoteHost)
		if err != nil || remoteIP == nil || !remoteIP.IsLoopback() {
			http.Error(w, "VM web agent accepts loopback connections only", http.StatusForbidden)
			return
		}
		host := r.Host
		if host == "" || !isLoopbackHost(host) {
			http.Error(w, "loopback Host header required", http.StatusForbidden)
			return
		}
		origin := r.Header.Get("Origin")
		if origin != a.origin {
			http.Error(w, "website origin is not allowed", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", a.origin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Olfox-Request")
		w.Header().Set("Access-Control-Max-Age", "300")
		if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
			w.Header().Set("Access-Control-Allow-Private-Network", "true")
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-Olfox-Request") != a.token {
			http.Error(w, "missing or invalid local request token", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *WebAPI) session(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"request_token": a.token, "agent": "olfox-vm-agent"})
}

func (a *WebAPI) health(w http.ResponseWriter, r *http.Request) {
	qemu, _ := exec.LookPath("qemu-system-x86_64")
	img, _ := exec.LookPath("qemu-img")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "qemu": qemu != "", "qemuImg": img != "", "root": "per-user VM storage", "uploadLimitBytes": webUploadLimit})
}

func mediaDir(root string) (string, error) {
	dir := filepath.Join(root, "media")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("media folder must be a real directory")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return "", err
	}
	return dir, nil
}

func readMediaMeta(root, id string) (importedMedia, error) {
	if len(id) != 32 {
		return importedMedia{}, errors.New("invalid media identifier")
	}
	if _, err := hex.DecodeString(id); err != nil {
		return importedMedia{}, errors.New("invalid media identifier")
	}
	dir, err := mediaDir(root)
	if err != nil {
		return importedMedia{}, err
	}
	p := filepath.Join(dir, id+".json")
	st, err := os.Lstat(p)
	if err != nil {
		return importedMedia{}, err
	}
	if !st.Mode().IsRegular() || st.Size() > 4096 {
		return importedMedia{}, errors.New("media metadata is invalid")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return importedMedia{}, err
	}
	var m importedMedia
	if err := json.Unmarshal(b, &m); err != nil || m.ID != id || (m.Kind != "installer" && m.Kind != "disk") {
		return importedMedia{}, errors.New("media metadata failed validation")
	}
	m.File = filepath.Join(dir, id+filepath.Ext(m.Name))
	fileInfo, err := os.Lstat(m.File)
	if err != nil || !fileInfo.Mode().IsRegular() {
		return importedMedia{}, errors.New("imported media file is missing or unsafe")
	}
	return m, nil
}

func (a *WebAPI) listMedia(w http.ResponseWriter, r *http.Request) {
	dir, err := mediaDir(a.manager.Root)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	out := make([]importedMedia, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		m, err := readMediaMeta(a.manager.Root, id)
		if err == nil {
			m.File = ""
			out = append(out, m)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"media": out})
}

func (a *WebAPI) importMedia(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, webUploadLimit+(2<<20))
	if err := r.ParseMultipartForm(webMemoryLimit); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("read upload: %w", err))
		return
	}
	kind := r.FormValue("kind")
	if kind != "installer" && kind != "disk" {
		writeError(w, http.StatusBadRequest, errors.New("kind must be installer or disk"))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("select a file to import"))
		return
	}
	defer file.Close()
	name := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	ext := strings.ToLower(filepath.Ext(name))
	name = strings.TrimSuffix(name, filepath.Ext(name)) + ext
	if name == "." || name == "" || len(name) > 180 {
		writeError(w, http.StatusBadRequest, errors.New("invalid file name"))
		return
	}
	if kind == "installer" && ext != ".iso" {
		writeError(w, http.StatusBadRequest, errors.New("installer media must use the .iso extension"))
		return
	}
	allowedDisk := map[string]bool{".img": true, ".raw": true, ".qcow2": true, ".vdi": true, ".vhd": true, ".vhdx": true, ".vmdk": true}
	if kind == "disk" && !allowedDisk[ext] {
		writeError(w, http.StatusBadRequest, errors.New("disk image must be IMG, RAW, QCOW2, VDI, VHD, VHDX or VMDK"))
		return
	}
	dir, err := mediaDir(a.manager.Root)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if header.Size <= 0 || header.Size > webUploadLimit {
		writeError(w, http.StatusBadRequest, errors.New("file is empty or exceeds the 16 GiB upload limit"))
		return
	}
	var diskSpace syscall.Statfs_t
	if err := syscall.Statfs(dir, &diskSpace); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("check VM media storage: %w", err))
		return
	}
	available := int64(diskSpace.Bavail) * int64(diskSpace.Bsize)
	if available < header.Size || available-header.Size < 512<<20 {
		writeError(w, http.StatusInsufficientStorage, errors.New("not enough free space for this upload while preserving a 512 MiB reserve"))
		return
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	id := hex.EncodeToString(random)
	tmp, err := os.CreateTemp(dir, ".upload-*.part")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	size, err := io.Copy(tmp, io.LimitReader(file, webUploadLimit+1))
	if err != nil {
		tmp.Close()
		writeError(w, http.StatusBadRequest, fmt.Errorf("save upload: %w", err))
		return
	}
	if size == 0 || size > webUploadLimit {
		tmp.Close()
		writeError(w, http.StatusBadRequest, errors.New("file is empty or exceeds the 16 GiB upload limit"))
		return
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if err := tmp.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	format, virtualSize, err := inspectMedia(tmpPath, name, kind)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	finalPath := filepath.Join(dir, id+ext)
	if err := os.Rename(tmpPath, finalPath); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	meta := importedMedia{ID: id, Name: name, Kind: kind, Format: format, Size: size, VirtualSize: virtualSize}
	b, _ := json.Marshal(meta)
	if err := writeAtomic(filepath.Join(dir, id+".json"), b, 0600); err != nil {
		_ = os.Remove(finalPath)
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	meta.File = ""
	writeJSON(w, http.StatusCreated, meta)
}

func inspectMedia(path, name, kind string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	if kind == "installer" {
		if _, err := f.Seek(32769, io.SeekStart); err != nil {
			return "", 0, errors.New("installer image is too small to be an ISO-9660 image")
		}
		magic := make([]byte, 5)
		if _, err := io.ReadFull(f, magic); err != nil || string(magic) != "CD001" {
			return "", 0, errors.New("installer image failed ISO-9660 signature validation")
		}
		return "iso9660", 0, nil
	}
	qemuImg, err := exec.LookPath("qemu-img")
	if err != nil {
		return "", 0, errors.New("qemu-img is required to validate imported disk images")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, qemuImg, "info", "--output=json", path).Output()
	if err != nil {
		return "", 0, fmt.Errorf("qemu-img could not inspect the disk image: %w", err)
	}
	var info struct {
		Format      string `json:"format"`
		VirtualSize int64  `json:"virtual-size"`
		BackingFile string `json:"backing-filename"`
	}
	if err := json.Unmarshal(out, &info); err != nil {
		return "", 0, errors.New("qemu-img returned invalid image metadata")
	}
	allowed := map[string]bool{"raw": true, "qcow2": true, "vdi": true, "vpc": true, "vhdx": true, "vmdk": true}
	if !allowed[info.Format] || info.VirtualSize <= 0 || info.BackingFile != "" {
		return "", 0, errors.New("unsupported, empty or backing-file-dependent virtual disk image")
	}
	if info.VirtualSize > int64(256<<30) {
		return "", 0, errors.New("virtual disk exceeds the 256 GiB supported limit")
	}
	return info.Format, info.VirtualSize, nil
}

func (a *WebAPI) listVMs(w http.ResponseWriter, r *http.Request) {
	items, err := a.manager.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	type row struct {
		Config Config `json:"config"`
		Run    bool   `json:"running"`
	}
	out := make([]row, 0, len(items))
	for _, item := range items {
		running, _ := a.manager.Status(item.Name)
		item.ISO = "" // Never expose local media paths to the website.
		out = append(out, row{Config: item, Run: running})
	}
	writeJSON(w, http.StatusOK, map[string]any{"vms": out})
}

func (a *WebAPI) createVM(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req createVMRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid VM configuration"))
		return
	}
	cfg := Config{Name: req.Name, CPUs: req.CPUs, MemoryMiB: req.MemoryMiB, DiskGiB: req.DiskGiB}
	var disk importedMedia
	diskMinimum := 0
	if req.InstallerMediaID != "" {
		m, err := readMediaMeta(a.manager.Root, req.InstallerMediaID)
		if err != nil || m.Kind != "installer" {
			writeError(w, http.StatusBadRequest, errors.New("selected installer media is missing or is not an ISO"))
			return
		}
		cfg.ISO = m.File
	}
	if req.DiskMediaID != "" {
		m, err := readMediaMeta(a.manager.Root, req.DiskMediaID)
		if err != nil || m.Kind != "disk" {
			writeError(w, http.StatusBadRequest, errors.New("selected disk image is missing or has the wrong type"))
			return
		}
		disk = m
		diskMinimum = int((m.VirtualSize + (1 << 30) - 1) >> 30)
		if diskMinimum < 8 {
			diskMinimum = 8
		}
		if cfg.DiskGiB == 0 {
			cfg.DiskGiB = diskMinimum
		}
		if cfg.DiskGiB < diskMinimum {
			writeError(w, http.StatusBadRequest, fmt.Errorf("disk size must be at least %d GiB for this imported image", diskMinimum))
			return
		}
	}
	if err := a.manager.Create(cfg); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if disk.ID != "" {
		dir, err := a.manager.dir(cfg.Name)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		destination := filepath.Join(dir, "disk.qcow2")
		if err := os.Remove(destination); err != nil {
			_ = os.RemoveAll(dir)
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		qemuImg, err := exec.LookPath("qemu-img")
		if err == nil {
			ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
			cmd := exec.CommandContext(ctx, qemuImg, "convert", "-p", "-O", "qcow2", disk.File, destination)
			var output strings.Builder
			cmd.Stdout, cmd.Stderr = &output, &output
			err = cmd.Run()
			cancel()
			if err == nil && cfg.DiskGiB > diskMinimum {
				resize := exec.CommandContext(r.Context(), qemuImg, "resize", destination, strconv.Itoa(cfg.DiskGiB)+"G")
				var resizeOutput strings.Builder
				resize.Stdout, resize.Stderr = &resizeOutput, &resizeOutput
				err = resize.Run()
				if err != nil {
					output.WriteString("\nresize: ")
					output.WriteString(resizeOutput.String())
				}
			}
			if err != nil {
				_ = os.RemoveAll(dir)
				writeError(w, http.StatusInternalServerError, fmt.Errorf("convert imported disk image: %w: %s", err, output.String()))
				return
			}
		} else {
			_ = os.RemoveAll(dir)
			writeError(w, http.StatusInternalServerError, errors.New("qemu-img is required to import a virtual disk"))
			return
		}
	}
	writeJSON(w, http.StatusCreated, map[string]any{"created": true, "name": cfg.Name})
}

func (a *WebAPI) vmStatus(w http.ResponseWriter, r *http.Request) {
	running, err := a.manager.Status(r.PathValue("name"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"running": running})
}
func (a *WebAPI) vmLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := a.manager.Logs(r.PathValue("name"), 256*1024)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"logs": logs})
}
func (a *WebAPI) vmStart(w http.ResponseWriter, r *http.Request) {
	if err := a.manager.Start(r.PathValue("name")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"started": true})
}
func (a *WebAPI) vmStop(w http.ResponseWriter, r *http.Request) {
	if err := a.manager.Stop(r.PathValue("name")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"stopped": true})
}
func (a *WebAPI) vmRemove(w http.ResponseWriter, r *http.Request) {
	if err := a.manager.Remove(r.PathValue("name")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"removed": true})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
