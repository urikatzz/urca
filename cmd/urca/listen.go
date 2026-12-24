package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"urca/internal/autostart"
)

const (
	requestsTimeout  = 3 * time.Second
	terminalsTimeout = 2 * time.Second
	workTimeout      = 2 * time.Second
)

// listen serves until a signal ends it. To reload, it runs the program file
// again in this same process. macOS lets sessions into folders such as Documents
// because of the process that started them, so they lose that when it ends.
// work runs next to the server and has to return soon after its context ends.
func listen(srv *http.Server, work func(context.Context)) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, autostart.ReloadSignal)
	defer signal.Stop(signals)
	closeTerminals := trackRequests(srv)

	stopWork := inBackground(work)

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	fmt.Printf("Urca is running on http://%s. Sessions keep running when it stops.\n", srv.Addr)
	var received os.Signal
	select {
	case err := <-failed:
		return err
	case received = <-signals:
	}
	ending, done := context.WithTimeout(context.Background(), requestsTimeout)
	defer done()
	_ = srv.Shutdown(ending) // Slow requests are cut off after the timeout.
	stopWork()
	closeTerminals()
	if received != autostart.ReloadSignal {
		return nil
	}
	return fmt.Errorf("reload %s: %w", program, syscall.Exec(program, os.Args, os.Environ()))
}

// inBackground starts work and returns a function that ends it and waits for it.
func inBackground(work func(context.Context)) (end func()) {
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { work(ctx); close(ended) }()
	return func() {
		cancel()
		select {
		case <-ended:
		case <-time.After(workTimeout):
		}
	}
}

// trackRequests returns a function that ends the requests still open and waits
// for them. Shutdown does not do that for terminals, and their tmux clients would
// be left behind by a reload.
func trackRequests(srv *http.Server) (end func()) {
	base, cancel := context.WithCancel(context.Background())
	srv.BaseContext = func(net.Listener) context.Context { return base }
	var open sync.WaitGroup
	next := srv.Handler
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		open.Add(1)
		defer open.Done()
		next.ServeHTTP(w, r)
	})
	return func() {
		cancel()
		ended := make(chan struct{})
		go func() { open.Wait(); close(ended) }()
		select {
		case <-ended:
		case <-time.After(terminalsTimeout):
		}
	}
}
