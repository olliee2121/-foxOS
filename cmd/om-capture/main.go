package main

import (
	"fmt"
	"os"

	"github.com/olliee2121/olfoxos/internal/capture"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: fox-capture screenshot|record-start|record-stop")
		os.Exit(2)
	}
	var value string
	var err error
	switch os.Args[1] {
	case "screenshot":
		value, err = capture.Screenshot()
	case "record-start":
		value, err = capture.StartRecording()
	case "record-stop":
		err = capture.StopRecording()
	default:
		fmt.Fprintln(os.Stderr, "unknown capture action:", os.Args[1])
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fox-capture:", err)
		os.Exit(1)
	}
	if value != "" {
		fmt.Println(value)
	} else {
		fmt.Println("Screen recording stopped.")
	}
}
