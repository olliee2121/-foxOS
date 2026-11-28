package main

import (
	"flag"
	"fmt"
	"github.com/olliee2121/olfoxos/internal/diag"
	"os"
	"path/filepath"
	"time"
)

func main() {
	out := flag.String("out", "", "support bundle path (.tar.gz)")
	flag.Parse()
	if *out == "" {
		*out = filepath.Join(os.TempDir(), fmt.Sprintf("olfoxOS-support-%s.tar.gz", time.Now().Format("20060102-150405")))
	}
	if err := diag.Create(*out); err != nil {
		fmt.Fprintln(os.Stderr, "fox-doctor:", err)
		os.Exit(1)
	}
	fmt.Println("Support bundle created:", *out)
	fmt.Println("Review it before sharing; automatic redaction cannot detect every private value.")
}
