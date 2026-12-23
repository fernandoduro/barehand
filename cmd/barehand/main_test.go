package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"barehand/internal/api"
	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/store"
)

const testGrace = 2 * time.Second

type blockingRunner struct {
	started  chan struct{}
	finished atomic.Bool
}

func (b *blockingRunner) Run(ctx context.Context, _ *exercise.Exercise, _ string, _ int) (runner.Result, error) {
	close(b.started)
	<-ctx.Done()
	// Stands in for killing the process and removing its directory, which serve must wait out.
	time.Sleep(50 * time.Millisecond)
	b.finished.Store(true)
	return runner.Result{}, ctx.Err()
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	return ln
}

func TestServeCancelsRunsAndWaitsForThem(t *testing.T) {
	exs, err := exercise.LoadAll("../../internal/runner/golang/testdata")
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Error(err)
		}
	})
	br := &blockingRunner{started: make(chan struct{})}
	ln := listen(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() {
		served <- serve(ctx, ln, api.New(exs, st, runner.ByLanguage{"go": br}, time.Now).Handler(nil), testGrace)
	}()
	reqCtx, abort := context.WithTimeout(context.Background(), 2*testGrace)
	t.Cleanup(abort)
	req, err := http.NewRequestWithContext(reqCtx, "POST", "http://"+ln.Addr().String()+"/api/exercises/adder/run",
		strings.NewReader(`{"lang":"go","code":"x","level":1}`))
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		if resp, err := http.DefaultClient.Do(req); err == nil {
			resp.Body.Close()
		}
	}()
	select {
	case <-br.started:
	case <-time.After(testGrace):
		t.Fatal("run never started")
	}
	cancel()
	select {
	case err := <-served:
		if err != nil {
			t.Errorf("serve = %v", err)
		}
		if !br.finished.Load() {
			t.Error("serve returned before the run had seen the cancellation and finished")
		}
	case <-time.After(testGrace):
		t.Fatal("serve did not return within the grace period")
	}
}

func TestStopSignalsCancelTheContext(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			// Keeps the test process alive if stopSignals lacks sig.
			delivered := make(chan os.Signal, 1)
			signal.Notify(delivered, sig)
			defer signal.Stop(delivered)
			ctx, stop := signal.NotifyContext(context.Background(), stopSignals...)
			defer stop()
			if err := syscall.Kill(os.Getpid(), sig); err != nil {
				t.Fatal(err)
			}
			select {
			case <-delivered:
			case <-time.After(testGrace):
				t.Fatal("signal never arrived")
			}
			select {
			case <-ctx.Done():
			case <-time.After(testGrace):
				t.Error("context not cancelled")
			}
		})
	}
}

func TestServeReportsListenerFailure(t *testing.T) {
	ln := listen(t)
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	if err := serve(context.Background(), ln, http.NotFoundHandler(), testGrace); err == nil {
		t.Error("serve on a closed listener returned nil")
	}
}

func TestListenRefusesOtherDevices(t *testing.T) {
	for _, addr := range []string{":0", "0.0.0.0:0", "[::]:0", "192.0.2.1:0"} {
		ln, err := listenLocal(addr)
		if err == nil {
			ln.Close()
		}
		if err == nil || !strings.Contains(err.Error(), "only this computer") {
			t.Errorf("%s: err = %v", addr, err)
		}
	}
	for _, addr := range []string{"127.0.0.1:0", "localhost:0"} {
		ln, err := listenLocal(addr)
		if err != nil {
			t.Errorf("%s: %v", addr, err)
			continue
		}
		ln.Close()
	}
}

func TestDataDir(t *testing.T) {
	t.Setenv("HOME", "/home/someone")
	for xdg, want := range map[string]string{
		"":              "/home/someone/.local/share/barehand",
		"/data/someone": "/data/someone/barehand",
		"relative":      "/home/someone/.local/share/barehand",
	} {
		t.Setenv("XDG_DATA_HOME", xdg)
		if got, err := dataDir(); err != nil || got != want {
			t.Errorf("XDG_DATA_HOME=%q: %q, %v, want %q", xdg, got, err, want)
		}
	}
}
