package main

import (
	"bufio"
	"flag"
	"fmt"
	"github.com/olliee2121/olfoxos/internal/backup"
	"io"
	"os"
	"strings"
)

func fatal(err error) { fmt.Fprintln(os.Stderr, "fox-backup:", err); os.Exit(1) }
func passphrase(file string, stdin bool) (string, error) {
	if file != "" {
		st, err := os.Lstat(file)
		if err != nil {
			return "", err
		}
		if !st.Mode().IsRegular() || st.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("passphrase file must be a regular non-symlink file")
		}
		if st.Mode().Perm()&0077 != 0 {
			return "", fmt.Errorf("passphrase file permissions must be 0600 or stricter")
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		return strings.TrimRight(string(b), "\r\n"), nil
	}
	if stdin {
		r := bufio.NewReader(io.LimitReader(os.Stdin, 2048))
		line, err := r.ReadString('\n')
		if err != nil && err != io.EOF {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	return "", fmt.Errorf("provide --passphrase-file or --password-stdin; passphrases are never accepted as command-line arguments")
}
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: fox-backup create|restore|info")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "create":
		fs := flag.NewFlagSet("create", flag.ExitOnError)
		src := fs.String("source", "", "user data folder to snapshot")
		out := fs.String("out", "", "output .foxbackup file")
		pf := fs.String("passphrase-file", "", "private passphrase file")
		ps := fs.Bool("password-stdin", false, "read passphrase from stdin")
		_ = fs.Parse(os.Args[2:])
		if *src == "" || *out == "" {
			fatal(fmt.Errorf("--source and --out are required"))
		}
		pw, err := passphrase(*pf, *ps)
		if err != nil {
			fatal(err)
		}
		if err := backup.Create(*src, *out, pw); err != nil {
			fatal(err)
		}
		fmt.Println("Encrypted data snapshot created:", *out)
	case "restore":
		fs := flag.NewFlagSet("restore", flag.ExitOnError)
		file := fs.String("file", "", "backup file")
		dest := fs.String("destination", "", "new destination directory")
		pf := fs.String("passphrase-file", "", "private passphrase file")
		ps := fs.Bool("password-stdin", false, "read passphrase from stdin")
		_ = fs.Parse(os.Args[2:])
		if *file == "" || *dest == "" {
			fatal(fmt.Errorf("--file and --destination are required"))
		}
		pw, err := passphrase(*pf, *ps)
		if err != nil {
			fatal(err)
		}
		if err := backup.Restore(*file, *dest, pw); err != nil {
			fatal(err)
		}
		fmt.Println("Restored into a new directory:", *dest)
	case "info":
		fs := flag.NewFlagSet("info", flag.ExitOnError)
		file := fs.String("file", "", "backup file")
		_ = fs.Parse(os.Args[2:])
		if *file == "" {
			fatal(fmt.Errorf("--file is required"))
		}
		i, err := backup.Inspect(*file)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("%s\nCipher: %s\nKDF: %s (%d rounds)\nMax snapshot: %d bytes\nSystem image included: no\n", i.Format, i.Cipher, i.KDF, i.KDFRounds, i.MaxBytes)
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", os.Args[1])
		os.Exit(2)
	}
}
