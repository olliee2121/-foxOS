package compat

import (
	"debug/elf"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeELF(t *testing.T, path string, machine elf.Machine) {
	t.Helper()
	b := make([]byte, 64)
	copy(b[:4], []byte{0x7f, 'E', 'L', 'F'})
	b[4] = 2
	b[5] = 1
	b[6] = 1
	binary.LittleEndian.PutUint16(b[16:18], uint16(elf.ET_EXEC))
	binary.LittleEndian.PutUint16(b[18:20], uint16(machine))
	binary.LittleEndian.PutUint32(b[20:24], uint32(elf.EV_CURRENT))
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
}
func TestInspectNativeELF(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("fixture represents amd64")
	}
	p := filepath.Join(t.TempDir(), "native")
	writeELF(t, p, elf.EM_X86_64)
	plan, err := Inspect(p)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Mode != "native" {
		t.Fatalf("unexpected plan: %+v", plan)
	}
}
func TestDetectWindowsPE(t *testing.T) {
	p := filepath.Join(t.TempDir(), "setup.exe")
	if err := os.WriteFile(p, []byte{'M', 'Z', 0, 0}, 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := Inspect(p)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Format != "PE" || plan.Mode != "wine-proton" {
		t.Fatalf("unexpected plan: %+v", plan)
	}
}

func TestGuestRootFSUsesPrivateDefault(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("OLFOX_ROOTFS_AARCH64", "")
	root := filepath.Join(home, ".local", "share", "olfoxos", "compat", "rootfs", "aarch64")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if got := guestRootFS("aarch64"); got != root {
		t.Fatalf("got %q, want %q", got, root)
	}
}

func TestGuestRootFSRejectsSymlink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("OLFOX_ROOTFS_AARCH64", "")
	outside := t.TempDir()
	root := filepath.Join(home, ".local", "share", "olfoxos", "compat", "rootfs")
	if err := os.MkdirAll(filepath.Dir(root), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, root); err != nil {
		t.Fatal(err)
	}
	if got := guestRootFS("aarch64"); got != "" {
		t.Fatalf("symlink rootfs accepted: %q", got)
	}
}
