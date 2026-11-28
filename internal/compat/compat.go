// Package compat chooses native execution or a per-architecture user-mode
// compatibility runtime. It does not promise ABI-perfect compatibility.
package compat

import (
	"debug/elf"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Plan struct {
	Format   string `json:"format"`
	Guest    string `json:"guestArchitecture"`
	Host     string `json:"hostArchitecture"`
	Mode     string `json:"mode"`
	Emulator string `json:"emulator,omitempty"`
	RootFS   string `json:"rootfs,omitempty"`
	Note     string `json:"note"`
}

func hostArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x86_64"
	case "386":
		return "i386"
	case "arm64":
		return "aarch64"
	case "arm":
		return "arm"
	case "riscv64":
		return "riscv64"
	default:
		return runtime.GOARCH
	}
}

func Inspect(path string) (Plan, error) {
	f, err := os.Open(path)
	if err != nil {
		return Plan{}, err
	}
	defer f.Close()
	var head [4]byte
	if _, err := f.Read(head[:]); err != nil {
		return Plan{}, err
	}
	if head[0] == 'M' && head[1] == 'Z' {
		return Plan{Format: "PE", Guest: "windows", Host: hostArch(), Mode: "wine-proton", Emulator: "wine or Proton", Note: "Windows compatibility is per-user and depends on Wine/Proton, required Windows libraries, drivers and app protections."}, nil
	}
	if _, err := f.Seek(0, 0); err != nil {
		return Plan{}, err
	}
	obj, err := elf.NewFile(f)
	if err != nil {
		return Plan{}, fmt.Errorf("unsupported executable format: %w", err)
	}
	guest := "unknown"
	switch obj.Machine {
	case elf.EM_X86_64:
		guest = "x86_64"
	case elf.EM_386:
		guest = "i386"
	case elf.EM_AARCH64:
		guest = "aarch64"
	case elf.EM_ARM:
		guest = "arm"
	case elf.EM_RISCV:
		guest = "riscv64"
	}
	if guest == "unknown" {
		return Plan{}, fmt.Errorf("unsupported ELF machine %s", obj.Machine)
	}
	host := hostArch()
	if guest == host || (guest == "i386" && host == "x86_64") || (guest == "arm" && host == "aarch64") {
		return Plan{Format: "ELF", Guest: guest, Host: host, Mode: "native", Note: "The executable uses the host CPU architecture."}, nil
	}
	p := Plan{Format: "ELF", Guest: guest, Host: host, Mode: "user-mode-emulation", Note: "CPU instructions are translated, but guest libraries, graphics APIs, drivers and application requirements must also be available."}
	switch {
	case (guest == "x86_64" || guest == "i386") && host == "aarch64":
		if fex, e := exec.LookPath("FEXInterpreter"); e == nil {
			p.Emulator = fex
			p.Note += " FEX is preferred for x86/x86-64 on ARM64; configure a matching x86-64 root filesystem in FEX first."
		} else {
			name := "qemu-x86_64"
			if guest == "i386" {
				name = "qemu-i386"
			}
			p.Emulator = findAny(name, name+"-static")
			p.RootFS = guestRootFS(guest)
			if p.Emulator == "" {
				return p, fmt.Errorf("%s is not installed; install QEMU user-mode support or FEX for ARM64", name)
			}
			if p.RootFS == "" {
				return p, errors.New("set OLFOX_ROOTFS_" + strings.ToUpper(guest) + " to a matching guest userspace before launching dynamically linked binaries")
			}
			p.Note += " QEMU user-mode needs a compatible guest root filesystem."
		}
	case (guest == "aarch64" || guest == "arm") && host == "x86_64":
		name := "qemu-aarch64"
		if guest == "arm" {
			name = "qemu-arm"
		}
		p.Emulator = findAny(name, name+"-static")
		p.RootFS = guestRootFS(guest)
		if p.Emulator == "" {
			return p, fmt.Errorf("%s is not installed; install QEMU user-mode support", name)
		}
		if p.RootFS == "" {
			return p, errors.New("set OLFOX_ROOTFS_" + strings.ToUpper(guest) + " to a matching guest userspace before launching dynamically linked binaries")
		}
		p.Note += " QEMU user-mode needs a compatible guest root filesystem."
	default:
		return p, fmt.Errorf("no configured user-mode compatibility runtime for %s on %s", guest, host)
	}
	return p, nil
}

func findAny(names ...string) string {
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

// guestRootFS locates an explicitly installed guest userspace. A translated
// executable still needs matching guest libraries; the host never downloads
// or extracts a root filesystem automatically.
func guestRootFS(guest string) string {
	key := "OLFOX_ROOTFS_" + strings.ToUpper(guest)
	candidates := []string{os.Getenv(key)}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".local", "share", "olfoxos", "compat", "rootfs", guest))
	}
	candidates = append(candidates, filepath.Join("/usr/share/olfoxos/rootfs", guest))
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		info, err := os.Lstat(candidate)
		if err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
			return candidate
		}
	}
	return ""
}

func findProton() string {
	if custom := os.Getenv("OLFOX_PROTON"); custom != "" {
		if info, err := os.Stat(custom); err == nil && info.Mode().IsRegular() {
			return custom
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	patterns := []string{
		filepath.Join(home, ".local/share/Steam/steamapps/common/Proton*/proton"),
		filepath.Join(home, ".steam/root/steamapps/common/Proton*/proton"),
		filepath.Join(home, ".local/share/Steam/compatibilitytools.d/Proton*/proton"),
		"/usr/share/steam/compatibilitytools.d/Proton*/proton",
	}
	for _, pattern := range patterns {
		matches, _ := filepath.Glob(pattern)
		for i := len(matches) - 1; i >= 0; i-- {
			if info, statErr := os.Stat(matches[i]); statErr == nil && info.Mode().IsRegular() {
				return matches[i]
			}
		}
	}
	return ""
}

func Run(path string, args []string, appID string) error {
	p, err := Inspect(path)
	if err != nil {
		return err
	}
	var cmd *exec.Cmd
	switch p.Mode {
	case "native":
		cmd = exec.Command(path, args...)
	case "user-mode-emulation":
		if p.Emulator == "" {
			return errors.New("no emulator selected")
		}
		if strings.Contains(filepath.Base(p.Emulator), "FEXInterpreter") {
			cmd = exec.Command(p.Emulator, append([]string{path}, args...)...)
		} else {
			cmd = exec.Command(p.Emulator, append([]string{"-L", p.RootFS, path}, args...)...)
		}
	case "wine-proton":
		prefix := os.Getenv("WINEPREFIX")
		if prefix == "" {
			if appID == "" {
				return errors.New("provide --app to create an isolated per-app Wine prefix")
			}
			if !regexpAppID(appID) {
				return errors.New("invalid app id")
			}
			home, e := os.UserHomeDir()
			if e != nil {
				return e
			}
			prefix = filepath.Join(home, ".local", "share", "olfoxos", "apps", appID, "wine-prefix")
		}
		if err := os.MkdirAll(prefix, 0700); err != nil {
			return err
		}
		if proton := findProton(); proton != "" {
			cmd = exec.Command(proton, append([]string{"run", path}, args...)...)
			cmd.Env = append(os.Environ(), "STEAM_COMPAT_DATA_PATH="+prefix, "WINEPREFIX="+filepath.Join(prefix, "pfx"))
		} else if wine, e := exec.LookPath("wine"); e == nil {
			cmd = exec.Command(wine, append([]string{path}, args...)...)
			cmd.Env = append(os.Environ(), "WINEPREFIX="+prefix)
		} else {
			return errors.New("Wine or a Steam Proton installation is not installed")
		}
	default:
		return fmt.Errorf("unknown compatibility mode %q", p.Mode)
	}
	if cmd.Env == nil {
		cmd.Env = os.Environ()
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
func regexpAppID(id string) bool {
	if len(id) < 3 || len(id) > 128 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	return id[0] >= 'a' && id[0] <= 'z' || id[0] >= '0' && id[0] <= '9'
}
