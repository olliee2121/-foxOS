// fox-updatectl verifies release metadata locally and dispatches to a privileged
// update agent only when that separately packaged service is installed.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"

	"github.com/olliee2121/olfoxos/internal/update"
)

const (
	agent       = "/usr/libexec/olfoxos/olfox-update-agent"
	defaultKeys = "/usr/share/olfoxos/update-keys"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "status":
		if _, err := os.Stat(agent); err == nil {
			fmt.Println("Update agent is installed; query it through Settings.")
			return
		}
		fmt.Println("System updates: backend not installed in this development image.")
		fmt.Println("The Store does not manage operating-system updates.")
	case "verify":
		verify(os.Args[2:])
	case "check", "apply", "rollback":
		dispatch(os.Args[1])
	default:
		usage()
	}
}

func verify(args []string) {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	manifest := fs.String("manifest", "", "signed release manifest JSON")
	signature := fs.String("signature", "", "detached Ed25519 signature")
	keysDir := fs.String("keys", defaultKeys, "trusted release-key directory")
	imageRoot := fs.String("image-root", ".", "repository directory containing the image path")
	arch := fs.String("arch", update.CurrentArch(), "expected target architecture")
	_ = fs.Parse(args)
	if *manifest == "" || *signature == "" {
		fmt.Fprintln(os.Stderr, "fox-updatectl verify: --manifest and --signature are required")
		os.Exit(2)
	}
	keys, err := update.LoadPublicKeys(*keysDir)
	if err != nil {
		fatal(err)
	}
	result, err := update.VerifyRelease(*manifest, *signature, *imageRoot, keys, *arch)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("Verified signed olfoxOS release %s (%s, %s)\n", result.Manifest.Release, result.Manifest.Channel, result.Manifest.Architecture)
	fmt.Printf("Image: %s (%d bytes)\n", result.Image, result.Bytes)
	fmt.Printf("Verity root hash: %s\n", result.Manifest.VerityRootHash)
	fmt.Println("Verification only. No partition, boot entry or system file was changed.")
}

func dispatch(action string) {
	if _, err := os.Stat(agent); err != nil {
		fmt.Fprintf(os.Stderr, "fox-updatectl: signed A/B update service is not installed; refusing %s and changing no system files\n", action)
		os.Exit(3)
	}
	cmd := exec.Command(agent, action)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "fox-updatectl:", err)
	os.Exit(1)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, "  fox-updatectl status")
	fmt.Fprintln(os.Stderr, "  fox-updatectl verify --manifest FILE --signature FILE [--keys DIR] [--image-root DIR] [--arch x86_64]")
	fmt.Fprintln(os.Stderr, "  fox-updatectl check|apply|rollback")
	os.Exit(2)
}
