// fox-appctl is a deliberately small privileged package-management endpoint.
// It accepts only signature-verified OMPK files and a fixed Flathub remote/ref.
// It never executes application payloads or gives an installed app system access.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/olliee2121/olfoxos/internal/ompk"
)

const (
	sharedApps = "/data/apps"
	keyring    = "/usr/share/olfoxos/repository-keys"
	flathub    = "https://dl.flathub.org/repo/flathub.flatpakrepo"
)

var flatpakRef = regexp.MustCompile(`^(org|com|io)\.[A-Za-z0-9._-]+$`)

func fail(err error) { fmt.Fprintln(os.Stderr, "fox-appctl:", err); os.Exit(1) }
func rootOnly() {
	if os.Geteuid() != 0 {
		fail(fmt.Errorf("this operation must be started by the system authorization service"))
	}
}
func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s failed: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	if len(out) > 0 {
		fmt.Print(string(out))
	}
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fail(fmt.Errorf("usage: fox-appctl flatpak-install --ref REF | ompk-install --file FILE | ompk-remove --id ID"))
	}
	rootOnly()
	switch os.Args[1] {
	case "flatpak-install":
		fs := flag.NewFlagSet("flatpak-install", flag.ExitOnError)
		ref := fs.String("ref", "", "application ID from the trusted Flathub remote")
		_ = fs.Parse(os.Args[2:])
		if !flatpakRef.MatchString(*ref) {
			fail(fmt.Errorf("invalid Flatpak application ID"))
		}
		if err := run("flatpak", "remote-add", "--if-not-exists", "--system", "flathub", flathub); err != nil {
			fail(err)
		}
		if err := run("flatpak", "install", "--system", "--noninteractive", "flathub", *ref); err != nil {
			fail(err)
		}
		fmt.Println("Installed into the shared Flatpak store. Application data remains per user.")
	case "flatpak-remove":
		fs := flag.NewFlagSet("flatpak-remove", flag.ExitOnError)
		ref := fs.String("ref", "", "application ID")
		_ = fs.Parse(os.Args[2:])
		if !flatpakRef.MatchString(*ref) {
			fail(fmt.Errorf("invalid Flatpak application ID"))
		}
		if err := run("flatpak", "uninstall", "--system", "--noninteractive", *ref); err != nil {
			fail(err)
		}
	case "ompk-install":
		fs := flag.NewFlagSet("ompk-install", flag.ExitOnError)
		file := fs.String("file", "", "signed package file")
		_ = fs.Parse(os.Args[2:])
		if *file == "" {
			fail(fmt.Errorf("--file is required"))
		}
		st, err := os.Lstat(*file)
		if err != nil {
			fail(err)
		}
		if !st.Mode().IsRegular() || st.Mode()&os.ModeSymlink != 0 {
			fail(fmt.Errorf("package must be a regular non-symlink file"))
		}
		ring, err := ompk.LoadKeyring(keyring)
		if err != nil {
			fail(err)
		}
		v, err := ompk.Install(*file, sharedApps, ring)
		if err != nil {
			fail(err)
		}
		fmt.Printf("Installed shared package archive %s %s. Payload execution is not enabled by OMPK v2.\n", v.Manifest.Name, v.Manifest.Version)
	case "ompk-remove":
		fs := flag.NewFlagSet("ompk-remove", flag.ExitOnError)
		id := fs.String("id", "", "package ID")
		_ = fs.Parse(os.Args[2:])
		if *id == "olfox" {
			fail(fmt.Errorf("the built-in Olfox component cannot be removed"))
		}
		if err := ompk.Remove(*id, sharedApps); err != nil {
			fail(err)
		}
		fmt.Println("Removed the shared package archive. Per-user data was preserved.")
	default:
		fail(fmt.Errorf("unsupported privileged package action %q", os.Args[1]))
	}
}
