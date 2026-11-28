package main

import (
	"flag"
	"fmt"
	"github.com/olliee2121/olfoxos/internal/syncguard"
	"os"
	"os/exec"
	"path/filepath"
)

func fatal(err error) { fmt.Fprintln(os.Stderr, "fox-sync:", err); os.Exit(1) }
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: fox-sync push|pull --local DIR --remote olfoxcrypt:path")
		os.Exit(2)
	}
	if os.Args[1] != "push" && os.Args[1] != "pull" {
		fmt.Fprintln(os.Stderr, "unknown command:", os.Args[1])
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	local := fs.String("local", "", "local data directory")
	remote := fs.String("remote", "", "rclone crypt remote path")
	_ = fs.Parse(os.Args[2:])
	if *local == "" || *remote == "" {
		fatal(fmt.Errorf("--local and --remote are required"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fatal(err)
	}
	src, err := syncguard.ValidateLocal(home, *local, os.Args[1] == "push")
	if err != nil {
		fatal(err)
	}
	if err := syncguard.ValidateRemote(*remote); err != nil {
		fatal(err)
	}
	rclone, err := exec.LookPath("rclone")
	if err != nil {
		fatal(fmt.Errorf("rclone is not installed"))
	}
	args := []string{"copy"}
	if os.Args[1] == "push" {
		args = append(args, src, *remote)
	} else {
		if err := os.MkdirAll(src, 0700); err != nil {
			fatal(err)
		}
		args = append(args, *remote, src)
	}
	args = append(args, "--progress", "--create-empty-src-dirs", "--transfers", "2", "--checkers", "4")
	cmd := exec.Command(rclone, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fatal(err)
	}
	fmt.Println("Cloud data copy completed. The operation did not delete remote or local files.")
	_ = filepath.Separator
}
