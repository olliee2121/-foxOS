package vm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateConfig(t *testing.T) {
	base := Config{Name: "dev-box", CPUs: 2, MemoryMiB: 2048, DiskGiB: 32}
	if err := validateConfig(base); err != nil {
		t.Fatal(err)
	}
	cases := []Config{
		{Name: "../escape", CPUs: 2, MemoryMiB: 2048, DiskGiB: 32},
		{Name: "x", CPUs: 2, MemoryMiB: 2048, DiskGiB: 32},
		{Name: "dev-box", CPUs: 0, MemoryMiB: 2048, DiskGiB: 32},
		{Name: "dev-box", CPUs: 2, MemoryMiB: 128, DiskGiB: 32},
		{Name: "dev-box", CPUs: 2, MemoryMiB: 2048, DiskGiB: 4},
	}
	for _, cfg := range cases {
		if err := validateConfig(cfg); err == nil {
			t.Fatalf("invalid config accepted: %+v", cfg)
		}
	}
}

func TestManagerListsOnlyValidVMDirectories(t *testing.T) {
	root := t.TempDir()
	m, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "dev-box")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Name: "dev-box", CPUs: 2, MemoryMiB: 2048, DiskGiB: 32}
	b, _ := json.Marshal(cfg)
	if err := os.WriteFile(filepath.Join(dir, "vm.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "disk.qcow2"), []byte("placeholder disk for list test"), 0600); err != nil {
		t.Fatal(err)
	}
	items, err := m.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "dev-box" {
		t.Fatalf("unexpected VM list: %+v", items)
	}
}

func TestRejectSymlinkVMConfig(t *testing.T) {
	root := t.TempDir()
	m, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "dev-box")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "outside.json")
	if err := os.WriteFile(outside, []byte(`{"name":"dev-box","cpus":2,"memoryMiB":2048,"diskGiB":32}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "vm.json")); err != nil {
		t.Skip(err)
	}
	if _, _, err := m.read("dev-box"); err == nil {
		t.Fatal("symlink VM config accepted")
	}
}

func TestRejectSymlinkManagerRoot(t *testing.T) {
	parent := t.TempDir()
	real := filepath.Join(parent, "real")
	if err := os.Mkdir(real, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(parent, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	if _, err := New(link); err == nil {
		t.Fatal("symlink VM root accepted")
	}
}
