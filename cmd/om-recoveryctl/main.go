// fox-recoveryctl exposes safe image inspection only. It never writes block devices.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "status":
		fmt.Println("olfoxOS Recovery status")
		fmt.Println("Recovery image writer: not installed")
		fmt.Println("A/B deployment switcher: not installed")
		fmt.Println("Data reset service: not installed")
		fmt.Println("No disk or partition was modified.")
	case "verify-image":
		if len(os.Args) != 4 {
			usage()
		}
		f, err := os.Open(os.Args[2])
		if err != nil {
			fail(err)
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			fail(err)
		}
		got := hex.EncodeToString(h.Sum(nil))
		want := strings.ToLower(strings.TrimSpace(os.Args[3]))
		if len(want) != 64 || got != want {
			fmt.Fprintln(os.Stderr, "image checksum mismatch")
			os.Exit(1)
		}
		fmt.Println("Image SHA-256 matches the supplied digest.")
	case "rollback", "reinstall-system", "reset-data":
		fmt.Fprintf(os.Stderr, "fox-recoveryctl: %s service is not installed; refusing to alter the disk\n", os.Args[1])
		os.Exit(3)
	default:
		usage()
	}
}
func usage() {
	fmt.Fprintln(os.Stderr, "usage: fox-recoveryctl status | verify-image FILE SHA256 | rollback | reinstall-system | reset-data")
	os.Exit(2)
}
func fail(err error) { fmt.Fprintln(os.Stderr, "fox-recoveryctl:", err); os.Exit(1) }
