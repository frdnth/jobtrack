// Command jobtrack serves a page for tracking job applications, on this computer only.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"jobtrack/internal/store"
	"jobtrack/internal/tracker"
	"jobtrack/internal/web"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run starts the app and serves until Ctrl-C. It returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	slog.SetDefault(slog.New(slog.NewTextHandler(stderr, nil)))
	configDir, err := os.UserConfigDir()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	flags := flag.NewFlagSet("jobtrack", flag.ContinueOnError)
	flags.SetOutput(stderr)
	addr := flags.String("addr", "127.0.0.1:4545", "loopback address to serve the page on")
	data := flags.String("data", filepath.Join(configDir, "jobtrack", "applications.json"), "data file")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2 // flag has printed why
	}

	listen, err := parseAddr(*addr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	s, err := store.Open(*data, tracker.CheckStored)
	if err != nil {
		fmt.Fprintf(stderr, "Cannot read stored data: %v\n", err)
		return 1
	}
	ln, err := net.Listen("tcp", listen)
	if errors.Is(err, syscall.EADDRINUSE) {
		fmt.Fprintf(stderr, "Address %s is already in use\n", *addr)
		return 1
	}
	if err != nil {
		fmt.Fprintf(stderr, "Cannot listen on %s: %v\n", *addr, err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{
		Handler:           wrap(web.New(tracker.New(s, time.Now))),
		ReadHeaderTimeout: 10 * time.Second,
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	fmt.Fprintf(stdout, "jobtrack is running at http://127.0.0.1:%d/\n", ln.Addr().(*net.TCPAddr).Port)
	slog.Info("started", "data", *data)

	select {
	case err := <-served:
		slog.Error("server failed", "err", err)
		return 1
	case <-ctx.Done():
	}
	stop() // a second Ctrl-C ends the program at once
	// Nothing is lost if this times out: every change is on disk before its response.
	timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(timeout)
	slog.Info("stopped")
	return 0
}

// parseAddr turns the -addr value into the address to listen on. It refuses any host but this
// computer's own (NFR-004).
func parseAddr(addr string) (listen string, err error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("Address %s is not valid; use one like 127.0.0.1:4545", addr)
	}
	if host != "127.0.0.1" && host != "localhost" {
		return "", fmt.Errorf("Address %s is not a loopback address; use 127.0.0.1", addr)
	}
	return net.JoinHostPort("127.0.0.1", port), nil
}
