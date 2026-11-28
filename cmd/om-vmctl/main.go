package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/olliee2121/olfoxos/internal/vm"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	manager, err := vm.New("")
	if err != nil {
		fatal(err)
	}
	switch os.Args[1] {
	case "list":
		items, err := manager.List()
		if err != nil {
			fatal(err)
		}
		if len(items) == 0 {
			fmt.Println("No virtual machines created yet.")
			return
		}
		for _, item := range items {
			running, _ := manager.Status(item.Name)
			fmt.Printf("%-24s %2d CPU  %4d MiB  %3d GiB  %s\n", item.Name, item.CPUs, item.MemoryMiB, item.DiskGiB, map[bool]string{true: "running", false: "stopped"}[running])
		}
	case "create":
		fs := flag.NewFlagSet("create", flag.ExitOnError)
		name := fs.String("name", "", "VM name")
		cpus := fs.Int("cpus", 2, "virtual CPU count (1-16)")
		memory := fs.Int("memory", 2048, "memory in MiB (512-8192)")
		disk := fs.Int("disk", 32, "disk size in GiB (8-256)")
		iso := fs.String("iso", "", "optional ISO image path")
		_ = fs.Parse(os.Args[2:])
		if *name == "" {
			usage()
		}
		cfg := vm.Config{Name: *name, CPUs: *cpus, MemoryMiB: *memory, DiskGiB: *disk, ISO: *iso}
		if err := manager.Create(cfg); err != nil {
			fatal(err)
		}
		fmt.Printf("Created VM %s in the current account's private VM folder.\n", *name)
	case "start":
		if len(os.Args) != 3 {
			usage()
		}
		if err := manager.Start(os.Args[2]); err != nil {
			fatal(err)
		}
		fmt.Println("QEMU started. The guest display opens in its own window; logs are in the VM folder.")
	case "stop":
		if len(os.Args) != 3 {
			usage()
		}
		if err := manager.Stop(os.Args[2]); err != nil {
			fatal(err)
		}
		fmt.Println("Stop signal sent to the selected olfoxOS VM.")
	case "status":
		if len(os.Args) != 3 {
			usage()
		}
		running, err := manager.Status(os.Args[2])
		if err != nil {
			fatal(err)
		}
		if running {
			fmt.Println("running")
		} else {
			fmt.Println("stopped")
		}
	case "logs":
		if len(os.Args) != 3 {
			usage()
		}
		text, err := manager.Logs(os.Args[2], 64*1024)
		if err != nil {
			fatal(err)
		}
		fmt.Print(text)
	case "remove":
		if len(os.Args) != 3 {
			usage()
		}
		if err := manager.Remove(os.Args[2]); err != nil {
			fatal(err)
		}
		fmt.Println("Removed the stopped VM and its local files.")
	default:
		usage()
	}
}

func fatal(err error) { fmt.Fprintln(os.Stderr, "fox-vmctl:", err); os.Exit(1) }
func usage() {
	fmt.Fprintln(os.Stderr, "usage: fox-vmctl list | create --name NAME [--cpus 2] [--memory 2048] [--disk 32] [--iso FILE] | start NAME | stop NAME | status NAME | logs NAME | remove NAME")
	os.Exit(2)
}
