package main

import (
	"fmt"
	"github.com/olliee2121/olfoxos/internal/calc"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: fox-calc 'expression'")
		os.Exit(2)
	}
	v, err := calc.Evaluate(strings.Join(os.Args[1:], " "))
	if err != nil {
		fmt.Fprintln(os.Stderr, "fox-calc:", err)
		os.Exit(1)
	}
	fmt.Println(v)
}
