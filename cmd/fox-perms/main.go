package main

import (
	"flag"
	"fmt"
	"github.com/olliee2121/olfoxos/internal/permissions"
	"os"
	"strings"
)

func fatal(err error) { fmt.Fprintln(os.Stderr, "fox-perms:", err); os.Exit(1) }
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: fox-perms list|grant|revoke|validate|space")
		os.Exit(2)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fatal(err)
	}
	switch os.Args[1] {
	case "list":
		fs := flag.NewFlagSet("list", flag.ExitOnError)
		app := fs.String("app", "", "filter by app id")
		_ = fs.Parse(os.Args[2:])
		s, err := permissions.NewStore(home)
		if err != nil {
			fatal(err)
		}
		g, err := s.List(*app)
		if err != nil {
			fatal(err)
		}
		if len(g) == 0 {
			fmt.Println("No user-granted app permissions.")
			return
		}
		for _, x := range g {
			state := "denied"
			if x.Granted {
				state = "allowed"
			}
			fmt.Printf("%-32s %-28s %s\n", x.AppID, x.Permission, state)
		}
	case "grant", "revoke":
		fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
		app := fs.String("app", "", "app id")
		perm := fs.String("permission", "", "permission name")
		_ = fs.Parse(os.Args[2:])
		if *app == "" || *perm == "" {
			fatal(fmt.Errorf("--app and --permission are required"))
		}
		s, err := permissions.NewStore(home)
		if err != nil {
			fatal(err)
		}
		grant := os.Args[1] == "grant"
		if err := s.Set(*app, *perm, grant); err != nil {
			fatal(err)
		}
		fmt.Printf("Permission %s for %s: %t\n", *perm, *app, grant)
	case "validate":
		fs := flag.NewFlagSet("validate", flag.ExitOnError)
		app := fs.String("app", "", "app id")
		list := fs.String("permissions", "", "comma-separated requested permissions")
		_ = fs.Parse(os.Args[2:])
		if *app == "" {
			fatal(fmt.Errorf("--app is required"))
		}
		var perms []string
		if *list != "" {
			for _, item := range strings.Split(*list, ",") {
				item = strings.TrimSpace(item)
				if item == "" {
					fatal(fmt.Errorf("permission list contains an empty entry"))
				}
				perms = append(perms, item)
			}
		}
		if err := permissions.Validate(*app, perms); err != nil {
			fatal(err)
		}
		fmt.Println("Permission request is valid. User consent is still required; no system privileges are granted.")
	case "space":
		fs := flag.NewFlagSet("space", flag.ExitOnError)
		app := fs.String("app", "", "app id")
		_ = fs.Parse(os.Args[2:])
		if *app == "" {
			fatal(fmt.Errorf("--app is required"))
		}
		p, err := permissions.EnsureAppSpace(home, *app)
		if err != nil {
			fatal(err)
		}
		fmt.Println(p)
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", os.Args[1])
		os.Exit(2)
	}
}
