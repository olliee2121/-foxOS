package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/olliee2121/olfoxos/internal/config"
	"github.com/olliee2121/olfoxos/internal/secrets"
	"github.com/olliee2121/olfoxos/internal/server"
)

func main() {
	addr := flag.String("listen", "127.0.0.1:8765", "loopback listen address")
	open := flag.Bool("open", false, "print the local UI URL (does not launch a browser)")
	flag.Parse()
	if os.Geteuid() == 0 {
		log.Fatal("do not run olfoxOS AI as root")
	}
	if err := server.ListenAddress(*addr); err != nil {
		log.Fatal(err)
	}
	settings, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	var keys server.KeyStore
	if k, err := secrets.New(); err == nil {
		keys = k
	} else {
		log.Printf("cloud key storage unavailable: %v; local Ollama remains usable", err)
	}
	api := server.New(settings, keys)
	defer api.Close()
	srv := &http.Server{Addr: *addr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 0, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	if *open {
		fmt.Printf("olfoxOS AI is available at http://%s/ai/\n", *addr)
	}
	log.Printf("olfoxOS AI listening on http://%s/ai/ (loopback only)", *addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
