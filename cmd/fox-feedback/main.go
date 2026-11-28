package main

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
)

func main() {
	title := flag.String("title", "olfoxOS feedback", "issue title")
	body := flag.String("body", "Describe what happened, what you expected and the steps to reproduce it. Remove any private information before submitting.", "issue body")
	kind := flag.String("type", "bug", "bug or feature")
	flag.Parse()
	if *kind != "bug" && *kind != "feature" {
		fmt.Fprintln(os.Stderr, "fox-feedback: --type must be bug or feature")
		os.Exit(2)
	}
	values := url.Values{}
	values.Set("title", *title)
	values.Set("body", *body)
	urlText := "https://github.com/olliee2121/-foxOS/issues/new?" + values.Encode()
	browser, err := exec.LookPath("olfox")
	if err != nil {
		browser, err = exec.LookPath("xdg-open")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fox-feedback: no browser launcher found; URL:", urlText)
		os.Exit(1)
	}
	cmd := exec.Command(browser, "--webapp", urlText)
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "fox-feedback:", err)
		os.Exit(1)
	}
	fmt.Println("Opened the GitHub issue form. Review the text and remove private information before submitting.")
}
