package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/olliee2121/olfoxos/internal/ompk"
)

func fail(err error) { fmt.Fprintln(os.Stderr, "ompk:", err); os.Exit(1) }
func usage() {
	fmt.Fprintln(os.Stderr, "OMPK v2 package manager\nCommands: keygen, build, verify, install, list, remove, profile")
}
func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "keygen":
		fs := flag.NewFlagSet("keygen", flag.ExitOnError)
		priv := fs.String("private", "ompk-private.key", "private output")
		pub := fs.String("public", "repo-keys/local.pub", "public output")
		_ = fs.Parse(os.Args[2:])
		if err := ompk.GenerateKeyPair(*priv, *pub); err != nil {
			fail(err)
		}
		fmt.Println("Created Ed25519 key pair. Keep the private key offline.")
	case "build":
		fs := flag.NewFlagSet("build", flag.ExitOnError)
		src := fs.String("source", "", "package source directory")
		out := fs.String("out", "", "output .ompk file")
		key := fs.String("key", "", "private key path")
		keyID := fs.String("key-id", "", "publisher key id")
		_ = fs.Parse(os.Args[2:])
		if *src == "" || *out == "" || *key == "" || *keyID == "" {
			fail(fmt.Errorf("--source, --out, --key and --key-id are required"))
		}
		if err := ompk.Build(*src, *out, *keyID, *key); err != nil {
			fail(err)
		}
		fmt.Println("Built", *out)
	case "verify":
		fs := flag.NewFlagSet("verify", flag.ExitOnError)
		file := fs.String("file", "", "package path")
		keys := fs.String("keys", "/usr/share/olfoxos/repository-keys", "trusted key directory")
		_ = fs.Parse(os.Args[2:])
		if *file == "" {
			fail(fmt.Errorf("--file is required"))
		}
		ring, err := ompk.LoadKeyring(*keys)
		if err != nil {
			fail(err)
		}
		v, err := ompk.Verify(*file, ring)
		if err != nil {
			fail(err)
		}
		printJSON(v.Manifest)
	case "install":
		fs := flag.NewFlagSet("install", flag.ExitOnError)
		file := fs.String("file", "", "package path")
		apps := fs.String("apps", "/data/apps", "shared application directory")
		keys := fs.String("keys", "/usr/share/olfoxos/repository-keys", "trusted key directory")
		_ = fs.Parse(os.Args[2:])
		if *file == "" {
			fail(fmt.Errorf("--file is required"))
		}
		ring, err := ompk.LoadKeyring(*keys)
		if err != nil {
			fail(err)
		}
		v, err := ompk.Install(*file, *apps, ring)
		if err != nil {
			fail(err)
		}
		fmt.Printf("Installed %s %s at %s\n", v.Manifest.Name, v.Manifest.Version, filepath.Join(*apps, v.Manifest.ID+".ompk"))
	case "list":
		fs := flag.NewFlagSet("list", flag.ExitOnError)
		apps := fs.String("apps", "/data/apps", "shared application directory")
		_ = fs.Parse(os.Args[2:])
		entries, err := os.ReadDir(*apps)
		if os.IsNotExist(err) {
			fmt.Println("No shared apps installed.")
			return
		}
		if err != nil {
			fail(err)
		}
		for _, e := range entries {
			if e.IsDir() || filepath.Ext(e.Name()) != ".ompk" {
				continue
			}
			m, err := ompk.ReadManifest(filepath.Join(*apps, e.Name()))
			if err != nil {
				fmt.Printf("INVALID %s: %v\n", e.Name(), err)
				continue
			}
			fmt.Printf("%-32s %-20s %s\n", m.ID, m.Version, m.Name)
		}
	case "remove":
		fs := flag.NewFlagSet("remove", flag.ExitOnError)
		id := fs.String("id", "", "package id")
		apps := fs.String("apps", "/data/apps", "shared application directory")
		_ = fs.Parse(os.Args[2:])
		if *id == "" {
			fail(fmt.Errorf("--id is required"))
		}
		if err := ompk.Remove(*id, *apps); err != nil {
			fail(err)
		}
		fmt.Println("Removed shared package file. Per-user app data was kept.")
	case "profile":
		fs := flag.NewFlagSet("profile", flag.ExitOnError)
		id := fs.String("id", "", "package id")
		home := fs.String("home", "", "home directory")
		_ = fs.Parse(os.Args[2:])
		if *id == "" {
			fail(fmt.Errorf("--id is required"))
		}
		h := *home
		if h == "" {
			var err error
			h, err = os.UserHomeDir()
			if err != nil {
				fail(err)
			}
		}
		dataPath, err := ompk.UserDataDir(h, *id)
		if err != nil { fail(err) }
		configPath, err := ompk.UserConfigDir(h, *id)
		if err != nil { fail(err) }
		fmt.Println("data:", dataPath)
		fmt.Println("config:", configPath)
	default:
		usage()
		os.Exit(2)
	}
}
func printJSON(v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fail(err)
	}
	fmt.Println(string(b))
}
