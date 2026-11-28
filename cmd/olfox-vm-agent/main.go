package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/olliee2121/olfoxos/internal/vm"
)

func main() {
	if os.Geteuid() == 0 {
		log.Fatal("olfox-vm-agent must run as the signed-in desktop user, never as root")
	}
	listen := flag.String("listen", "127.0.0.1:9418", "loopback listener address")
	origin := flag.String("origin", "", "exact website origin allowed to control this VM agent")
	root := flag.String("root", "", "private VM storage directory (default: per-user data folder)")
	flag.Parse()
	host, _, err := net.SplitHostPort(*listen)
	if err != nil {
		log.Fatalf("invalid listener address: %v", err)
	}
	if !strings.EqualFold(host, "localhost") {
		ip := net.ParseIP(strings.Trim(host, "[]"))
		if ip == nil || !ip.IsLoopback() {
			log.Fatal("olfox-vm-agent must bind to a loopback address only")
		}
	}
	manager, err := vm.New(*root)
	if err != nil {
		log.Fatal(err)
	}
	api, err := vm.NewWebAPI(manager, *origin)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *listen, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	log.Printf("olfox VM agent listening on %s; website origin %s", *listen, *origin)
	log.Fatal(server.ListenAndServe())
}
