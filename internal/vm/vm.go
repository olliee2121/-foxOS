// Package vm provides a per-user QEMU manager. It never uses a shell and
// keeps VM disks, configuration and logs inside the current user's data tree.
package vm

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var namePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{1,31}$`)

type Config struct {
	Name      string `json:"name"`
	CPUs      int    `json:"cpus"`
	MemoryMiB int    `json:"memoryMiB"`
	DiskGiB   int    `json:"diskGiB"`
	ISO       string `json:"iso,omitempty"`
}

type Manager struct {
	Root string
}

func New(root string) (*Manager, error) {
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		root = filepath.Join(home, ".local", "share", "om", "vms")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("VM storage root must be a real directory")
	}
	if err := os.Chmod(abs, 0700); err != nil {
		return nil, fmt.Errorf("protect VM storage root: %w", err)
	}
	return &Manager{Root: abs}, nil
}

func validateConfig(c Config) error {
	if !namePattern.MatchString(c.Name) {
		return errors.New("VM name must be 2-32 letters, digits, underscores or hyphens")
	}
	if c.CPUs < 1 || c.CPUs > 16 {
		return errors.New("CPU count must be between 1 and 16")
	}
	if c.MemoryMiB < 512 || c.MemoryMiB > 8192 {
		return errors.New("memory must be between 512 and 8192 MiB")
	}
	if c.DiskGiB < 8 || c.DiskGiB > 256 {
		return errors.New("disk size must be between 8 and 256 GiB")
	}
	if c.ISO != "" {
		info, err := os.Stat(c.ISO)
		if err != nil {
			return fmt.Errorf("inspect ISO: %w", err)
		}
		if !info.Mode().IsRegular() {
			return errors.New("ISO must be a regular file")
		}
	}
	return nil
}

func (m *Manager) dir(name string) (string, error) {
	if !namePattern.MatchString(name) {
		return "", errors.New("invalid VM name")
	}
	p := filepath.Join(m.Root, name)
	rel, err := filepath.Rel(m.Root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", errors.New("VM path escapes storage root")
	}
	return p, nil
}

func (m *Manager) Create(c Config) error {
	if err := validateConfig(c); err != nil {
		return err
	}
	dir, err := m.dir(c.Name)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(dir); err == nil {
		return errors.New("a VM with that name already exists")
	} else if !os.IsNotExist(err) {
		return err
	}
	qemuImg, err := exec.LookPath("qemu-img")
	if err != nil {
		return errors.New("qemu-img is not installed")
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(dir)
		}
	}()
	disk := filepath.Join(dir, "disk.qcow2")
	cmd := exec.Command(qemuImg, "create", "-f", "qcow2", "-o", "lazy_refcounts=on", disk, strconv.Itoa(c.DiskGiB)+"G")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("create VM disk: %w: %s", err, strings.TrimSpace(string(out)))
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "vm.json"), b, 0600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "README.txt"), []byte("olfoxOS virtual machine\n\nDisk: disk.qcow2\nQEMU log: qemu.log\nSerial output: serial.log\nThe VM runs with user-mode NAT networking by default.\n"), 0600); err != nil {
		return err
	}
	ok = true
	return nil
}

func (m *Manager) read(name string) (Config, string, error) {
	dir, err := m.dir(name)
	if err != nil {
		return Config{}, "", err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return Config{}, "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return Config{}, "", errors.New("VM directory is not a real directory")
	}
	configPath := filepath.Join(dir, "vm.json")
	st, err := os.Lstat(configPath)
	if err != nil {
		return Config{}, "", err
	}
	if !st.Mode().IsRegular() || st.Size() > 64*1024 {
		return Config{}, "", errors.New("VM configuration is invalid")
	}
	b, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, "", err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return Config{}, "", err
	}
	if err := validateConfig(c); err != nil {
		return Config{}, "", err
	}
	if c.Name != name {
		return Config{}, "", errors.New("VM configuration name does not match directory")
	}
	diskInfo, err := os.Lstat(filepath.Join(dir, "disk.qcow2"))
	if err != nil {
		return Config{}, "", fmt.Errorf("VM disk is missing: %w", err)
	}
	if !diskInfo.Mode().IsRegular() {
		return Config{}, "", errors.New("VM disk must be a regular file")
	}
	return c, dir, nil
}

func (m *Manager) List() ([]Config, error) {
	entries, err := os.ReadDir(m.Root)
	if err != nil {
		return nil, err
	}
	out := make([]Config, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || !namePattern.MatchString(entry.Name()) {
			continue
		}
		c, _, err := m.read(entry.Name())
		if err != nil {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func monitorPath(name string) (string, error) {
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		return "", errors.New("XDG_RUNTIME_DIR is not set; launch from a logged-in desktop session")
	}
	if st, err := os.Stat(runtimeDir); err != nil || !st.IsDir() {
		return "", errors.New("XDG_RUNTIME_DIR is invalid")
	}
	return filepath.Join(runtimeDir, "om-vm-"+name+".sock"), nil
}

func (m *Manager) Start(name string) error {
	c, dir, err := m.read(name)
	if err != nil {
		return err
	}
	if m.running(dir) {
		return errors.New("VM is already running")
	}
	qemu, err := exec.LookPath("qemu-system-x86_64")
	if err != nil {
		return errors.New("qemu-system-x86_64 is not installed")
	}
	monitor, err := monitorPath(name)
	if err != nil {
		return err
	}
	_ = os.Remove(monitor)
	args := []string{"-name", name, "-machine", "q35", "-m", strconv.Itoa(c.MemoryMiB), "-smp", strconv.Itoa(c.CPUs), "-drive", "file=" + filepath.Join(dir, "disk.qcow2") + ",if=virtio,format=qcow2", "-device", "virtio-vga", "-display", "gtk,gl=off", "-nic", "user,model=virtio-net-pci", "-monitor", "unix:" + monitor + ",server=on,wait=off", "-serial", "file:" + filepath.Join(dir, "serial.log"), "-D", filepath.Join(dir, "qemu.log"), "-no-reboot"}
	if _, err := os.Stat("/dev/kvm"); err == nil {
		if f, err := os.OpenFile("/dev/kvm", os.O_RDWR, 0); err == nil {
			f.Close()
			args = append(args, "-enable-kvm", "-cpu", "host")
		}
	} else {
		args = append(args, "-cpu", "max")
	}
	if c.ISO != "" {
		args = append(args, "-cdrom", c.ISO, "-boot", "order=d")
	}
	logPath := filepath.Join(dir, "launcher.log")
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	cmd := exec.Command(qemu, args...)
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		log.Close()
		return fmt.Errorf("start QEMU: %w", err)
	}
	_ = log.Close()
	pid := strconv.Itoa(cmd.Process.Pid)
	if err := writeAtomic(filepath.Join(dir, "qemu.pid"), []byte(pid+"\n"), 0600); err != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		_ = cmd.Process.Release()
		return err
	}
	_ = cmd.Process.Release()
	return nil
}

func (m *Manager) running(dir string) bool {
	b, err := os.ReadFile(filepath.Join(dir, "qemu.pid"))
	if err != nil {
		return false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 1 {
		return false
	}
	cmdline, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "cmdline"))
	if err != nil {
		_ = os.Remove(filepath.Join(dir, "qemu.pid"))
		return false
	}
	text := strings.ToLower(string(cmdline))
	return strings.Contains(text, "qemu-system-x86_64") && strings.Contains(text, strings.ToLower(filepath.Join(dir, "disk.qcow2")))
}

func (m *Manager) Stop(name string) error {
	_, dir, err := m.read(name)
	if err != nil {
		return err
	}
	pidPath := filepath.Join(dir, "qemu.pid")
	b, err := os.ReadFile(pidPath)
	if err != nil {
		return errors.New("VM is not running")
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 1 {
		return errors.New("VM PID state is invalid")
	}
	if !m.running(dir) {
		_ = os.Remove(pidPath)
		return errors.New("VM process is no longer running; stale state cleared")
	}
	monitor, err := monitorPath(name)
	if err != nil {
		return err
	}
	conn, err := net.DialTimeout("unix", monitor, 2*time.Second)
	if err != nil {
		return fmt.Errorf("could not reach QEMU monitor; VM was left running: %w", err)
	}
	_, writeErr := conn.Write([]byte("system_powerdown\n"))
	_ = conn.Close()
	if writeErr != nil {
		return fmt.Errorf("could not request guest shutdown; VM was left running: %w", writeErr)
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join("/proc", strconv.Itoa(pid))); os.IsNotExist(err) {
			_ = os.Remove(pidPath)
			_ = os.Remove(monitor)
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return errors.New("guest did not power off within 30 seconds; it remains running. Shut it down from inside the guest to avoid data loss")
}

func (m *Manager) Status(name string) (bool, error) {
	_, dir, err := m.read(name)
	if err != nil {
		return false, err
	}
	return m.running(dir), nil
}

func (m *Manager) Logs(name string, maxBytes int64) (string, error) {
	_, dir, err := m.read(name)
	if err != nil {
		return "", err
	}
	if maxBytes < 1024 || maxBytes > 1024*1024 {
		maxBytes = 64 * 1024
	}
	path := filepath.Join(dir, "qemu.log")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		path = filepath.Join(dir, "launcher.log")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if int64(len(b)) > maxBytes {
		b = b[len(b)-int(maxBytes):]
	}
	return string(b), nil
}

func (m *Manager) Remove(name string) error {
	_, dir, err := m.read(name)
	if err != nil {
		return err
	}
	if m.running(dir) {
		return errors.New("stop the VM before removing it")
	}
	return os.RemoveAll(dir)
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".vm-state-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if err := f.Chmod(mode); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
