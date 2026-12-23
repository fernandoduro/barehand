package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"barehand/internal/api"
	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/runner/golang"
	"barehand/internal/runner/phplang"
	"barehand/internal/store"
	"barehand/web"
)

// Above the 5s after which Shutdown counts a connection that never sent a request as idle.
const shutdownGrace = 10 * time.Second

var stopSignals = []os.Signal{os.Interrupt, syscall.SIGTERM}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	data, err := dataDir()
	if err != nil {
		return err
	}
	addr := flag.String("addr", "127.0.0.1:8787", "listen address, on this computer only")
	exDir := flag.String("exercises", "./exercises", "exercises directory")
	dbPath := flag.String("db", filepath.Join(data, "barehand.db"), "SQLite database")
	flag.Parse()

	exs, err := exercise.LoadAll(*exDir)
	if err != nil {
		return fmt.Errorf("loading exercises: %w", err)
	}
	runners := runner.ByLanguage{"go": &golang.Runner{}, "php": &phplang.Runner{}}
	if err := runners.Covers(exs); err != nil {
		return fmt.Errorf("loading exercises: %w", err)
	}
	st, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	dist, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return err
	}
	srv := api.New(exs, st, runners, time.Now)
	ctx, stop := signal.NotifyContext(context.Background(), stopSignals...)
	defer stop()
	ln, err := listenLocal(*addr)
	if err != nil {
		return err
	}
	log.Printf("%d exercises, serving http://%s", len(exs), *addr)
	return serve(ctx, ln, srv.Handler(dist), shutdownGrace)
}

func dataDir() (string, error) {
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, "barehand"), nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "barehand"), err
}

// Whoever reaches the server can run code as this user.
func listenLocal(addr string) (net.Listener, error) {
	tcp, err := net.ResolveTCPAddr("tcp", addr)
	if err != nil {
		return nil, err
	}
	if !tcp.IP.IsLoopback() {
		return nil, fmt.Errorf("%s: barehand runs the code it receives, so only this computer may reach it; use 127.0.0.1", addr)
	}
	return net.ListenTCP("tcp", tcp)
}

func serve(ctx context.Context, ln net.Listener, h http.Handler, grace time.Duration) error {
	srv := &http.Server{Handler: h, BaseContext: func(net.Listener) context.Context { return ctx }}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	grctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	return srv.Shutdown(grctx)
}
