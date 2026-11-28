package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/olliee2121/olfoxos/internal/compat"
	"os"
)

func fatal(err error) { fmt.Fprintln(os.Stderr, "fox-compat:", err); os.Exit(1) }
func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: fox-compat inspect FILE | run [--app ID] FILE [ARGS...]")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "inspect":
		p, err := compat.Inspect(os.Args[2])
		if err != nil {
			fatal(err)
		}
		b, _ := json.MarshalIndent(p, "", "  ")
		fmt.Println(string(b))
	case "run":
		fs := flag.NewFlagSet("run", flag.ExitOnError)
		app := fs.String("app", "", "application id for the private Wine prefix")
		_ = fs.Parse(os.Args[2:])
		args := fs.Args()
		if len(args) == 0 {
			fatal(fmt.Errorf("executable path is required"))
		}
		if err := compat.Run(args[0], args[1:], *app); err != nil {
			fatal(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", os.Args[1])
		os.Exit(2)
	}
}
