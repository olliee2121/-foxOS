package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/olliee2121/olfoxos/internal/greetd"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: fox-greeter-bridge USERNAME")
		os.Exit(2)
	}
	// The username is not secret. Authentication responses are read from stdin.
	if err := greetd.Run(os.Getenv("GREETD_SOCK"), os.Args[1], bufio.NewReader(os.Stdin), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
