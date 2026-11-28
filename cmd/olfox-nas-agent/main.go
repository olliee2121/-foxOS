package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/olliee2121/olfoxos/internal/nasagent"
)

type listFlag []string

func (l *listFlag) String() string         { return strings.Join(*l, ",") }
func (l *listFlag) Set(value string) error { *l = append(*l, value); return nil }

func main() {
	if os.Geteuid() == 0 {
		fatal(errors.New("olfox-nas-agent must run as a dedicated unprivileged NAS account, never as root"))
	}
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "init":
		initConfig(os.Args[2:])
	case "serve":
		serve(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `olfox-nas-agent: rootless NAS bridge controlled from the olfoxOS website

Usage:
  olfox-nas-agent init --config FILE --name NAME --origin https://your-site.example --share NAME=/absolute/path [--service ID=unit.service]
  olfox-nas-agent serve --config FILE [--listen 127.0.0.1:9419] [--tls-cert FILE --tls-key FILE]

The init command prints a pairing token once. Keep it private. The website stores
NAS names and addresses only; it keeps pairing tokens in memory for the current tab.`)
	os.Exit(2)
}

func initConfig(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	configPath := fs.String("config", filepath.Join(os.Getenv("HOME"), ".config/olfoxos/nas-agent.json"), "configuration file")
	name := fs.String("name", "", "NAS display name")
	origin := fs.String("origin", "", "exact website origin")
	var shares, services listFlag
	fs.Var(&shares, "share", "allowed share mapping name=/absolute/path (repeatable)")
	fs.Var(&services, "service", "allowed user service mapping id=unit.service (repeatable)")
	_ = fs.Parse(args)
	if *name == "" || *origin == "" || len(shares) == 0 {
		usage()
	}
	shareMap := make(map[string]string)
	for _, item := range shares {
		parts := strings.SplitN(item, "=", 2)
		if len(parts) != 2 {
			fatal(errors.New("share must be NAME=/absolute/path"))
		}
		path, err := filepath.Abs(parts[1])
		if err != nil {
			fatal(err)
		}
		shareMap[parts[0]] = path
	}
	serviceMap := make(map[string]string)
	for _, item := range services {
		parts := strings.SplitN(item, "=", 2)
		if len(parts) != 2 {
			fatal(errors.New("service must be ID=unit.service"))
		}
		serviceMap[parts[0]] = parts[1]
	}
	idBytes := make([]byte, 16)
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(idBytes); err != nil {
		fatal(err)
	}
	if _, err := rand.Read(tokenBytes); err != nil {
		fatal(err)
	}
	token := hex.EncodeToString(tokenBytes)
	digest := sha256.Sum256([]byte(token))
	cfg := nasagent.Config{NASID: hex.EncodeToString(idBytes), Name: *name, AllowedOrigin: strings.TrimRight(*origin, "/"), TokenSHA256: hex.EncodeToString(digest[:]), Shares: shareMap, Services: serviceMap}
	if _, err := nasagent.New(cfg); err != nil {
		fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(*configPath), 0700); err != nil {
		fatal(err)
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		fatal(err)
	}
	f, err := os.OpenFile(*configPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		fatal(fmt.Errorf("create config without overwriting existing file: %w", err))
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		os.Remove(*configPath)
		fatal(err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(*configPath)
		fatal(err)
	}
	if err := f.Close(); err != nil {
		os.Remove(*configPath)
		fatal(err)
	}
	fmt.Printf("NAS ID: %s\nPairing token (shown once): %s\nConfig: %s\n\nSave the token in a password manager. It cannot be recovered from the config.\n", cfg.NASID, token, *configPath)
}

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	configPath := fs.String("config", filepath.Join(os.Getenv("HOME"), ".config/olfoxos/nas-agent.json"), "configuration file")
	listen := fs.String("listen", "127.0.0.1:9419", "listen address")
	cert := fs.String("tls-cert", "", "TLS certificate for LAN/public binding")
	key := fs.String("tls-key", "", "TLS private key for LAN/public binding")
	_ = fs.Parse(args)
	st, err := os.Lstat(*configPath)
	if err != nil {
		fatal(err)
	}
	if !st.Mode().IsRegular() || st.Mode()&os.ModeSymlink != 0 {
		fatal(errors.New("NAS agent config must be a regular, non-symlink file"))
	}
	if st.Mode().Perm()&0077 != 0 {
		fatal(errors.New("NAS agent config must be private (mode 0600)"))
	}
	b, err := os.ReadFile(*configPath)
	if err != nil {
		fatal(err)
	}
	var cfg nasagent.Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		fatal(err)
	}
	agent, err := nasagent.New(cfg)
	if err != nil {
		fatal(err)
	}
	host, _, err := net.SplitHostPort(*listen)
	if err != nil {
		fatal(err)
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	isLoopback := strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())
	if !isLoopback && (*cert == "" || *key == "") {
		fatal(errors.New("TLS certificate and key are mandatory when binding beyond loopback"))
	}
	server := &http.Server{Addr: *listen, Handler: agent.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	log.Printf("olfox NAS agent %s listening on %s; website origin %s", cfg.NASID, *listen, cfg.AllowedOrigin)
	if *cert != "" || *key != "" {
		if *cert == "" || *key == "" {
			fatal(errors.New("provide both --tls-cert and --tls-key"))
		}
		log.Fatal(server.ListenAndServeTLS(*cert, *key))
	}
	log.Fatal(server.ListenAndServe())
}

func fatal(err error) { log.Printf("olfox-nas-agent: %v", err); os.Exit(1) }
