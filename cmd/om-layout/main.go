package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/olliee2121/olfoxos/internal/layout"
	"os"
)

func main() {
	size := flag.Uint64("disk-gib", 0, "target whole-disk size in GiB")
	jsonOut := flag.Bool("json", false, "print JSON")
	flag.Parse()
	if *size == 0 {
		fmt.Fprintln(os.Stderr, "usage: fox-layout --disk-gib 128 [--json]")
		os.Exit(2)
	}
	p, err := layout.Build(*size * layout.GiB)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *jsonOut {
		b, _ := json.MarshalIndent(p, "", "  ")
		fmt.Println(string(b))
		return
	}
	fmt.Printf("olfoxOS GPT layout for %.1f GiB\n", float64(p.DiskBytes)/float64(layout.GiB))
	for _, part := range p.Partitions {
		fmt.Printf("%d  %-14s %-10s %6.1f GiB  fs=%-12s encrypted=%t\n", part.Number, part.Name, part.Role, float64(part.SizeBytes)/float64(layout.GiB), part.Filesystem, part.Encrypted)
	}
	fmt.Println(p.Note)
}
