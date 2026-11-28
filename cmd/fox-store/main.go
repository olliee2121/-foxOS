package main

import (
	"flag"
	"fmt"
	"github.com/olliee2121/olfoxos/internal/catalog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func fatal(err error) { fmt.Fprintln(os.Stderr, "fox-store:", err); os.Exit(1) }
func defaultCatalog() string {
	if p := os.Getenv("OLFOX_CATALOG"); p != "" {
		return p
	}
	return "/usr/share/olfoxos/catalog.json"
}
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: fox-store list|validate|install|open-playstore|install-apk")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "list", "validate", "install":
		fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
		path := fs.String("catalog", defaultCatalog(), "catalogue JSON")
		id := fs.String("id", "", "app id")
		file := fs.String("file", "", "already downloaded package")
		_ = fs.Parse(os.Args[2:])
		c, err := catalog.Load(*path)
		if err != nil {
			fatal(err)
		}
		if os.Args[1] == "validate" {
			fmt.Printf("Validated %s: %d entries\n", c.Name, len(c.Apps))
			return
		}
		if os.Args[1] == "list" {
			for _, e := range c.Apps {
				fmt.Printf("%-28s %-10s %-16s %s\n", e.ID, e.Kind, e.Version, e.Name)
			}
			return
		}
		if *id == "" {
			fatal(fmt.Errorf("--id is required"))
		}
		e, err := catalog.Find(c, *id)
		if err != nil {
			fatal(err)
		}
		home, err := os.UserHomeDir()
		if err != nil {
			fatal(err)
		}
		local := *file
		if e.Kind != "flatpak" && local == "" {
			cache := filepath.Join(home, ".cache", "olfoxos", "downloads")
			if err := os.MkdirAll(cache, 0700); err != nil {
				fatal(err)
			}
			local = filepath.Join(cache, e.ID+"-"+e.Version+".download")
			if err := catalog.Download(e, local); err != nil {
				fatal(err)
			}
		}
		out, err := catalog.Install(e, local, home)
		if err != nil {
			if out != "" {
				fmt.Fprintln(os.Stderr, out)
			}
			fatal(err)
		}
		fmt.Println(out)
	case "open-playstore":
		olfox, err := exec.LookPath("olfox")
		if err != nil {
			fatal(fmt.Errorf("Olfox browser integration is not installed"))
		}
		cmd := exec.Command(olfox, "--webapp", "https://play.google.com/store/apps")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			fatal(err)
		}
		fmt.Println("Opened Google Play Store website in Olfox. Android installation uses the local Waydroid APK installer, not a Play Store website download.")
	case "install-apk":
		fs := flag.NewFlagSet("install-apk", flag.ExitOnError)
		file := fs.String("file", "", "local APK file")
		_ = fs.Parse(os.Args[2:])
		if *file == "" {
			fatal(fmt.Errorf("--file is required"))
		}
		st, err := os.Lstat(*file)
		if err != nil {
			fatal(err)
		}
		if !st.Mode().IsRegular() || st.Mode()&os.ModeSymlink != 0 || st.Size() <= 0 || st.Size() > 1024*1024*1024 {
			fatal(fmt.Errorf("APK must be a regular file no larger than 1 GiB"))
		}
		waydroid, err := exec.LookPath("waydroid")
		if err != nil {
			fatal(fmt.Errorf("Waydroid is not available on this kernel/session"))
		}
		cmd := exec.Command(waydroid, "app", "install", *file)
		out, err := cmd.CombinedOutput()
		if err != nil {
			fatal(fmt.Errorf("Waydroid install failed: %w: %s", err, strings.TrimSpace(string(out))))
		}
		fmt.Print(string(out))
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", os.Args[1])
		os.Exit(2)
	}
}
