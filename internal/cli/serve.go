package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HalxDocs/packetlab/internal/api"
)

type serveConfig struct {
	Addr   string
	WebDir string
}

func parseServeFlags(args []string, stderr io.Writer) (serveConfig, error) {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	webDir := fs.String("web", "web/dist", "static web directory (empty disables)")
	if err := fs.Parse(args); err != nil {
		return serveConfig{}, err
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "usage: packetlab serve [--addr addr] [--web dir]")
		return serveConfig{}, fmt.Errorf("unexpected argument")
	}
	return serveConfig{Addr: *addr, WebDir: *webDir}, nil
}

func serveCommand(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseServeFlags(args, stderr)
	if err != nil {
		return ExitUsage
	}

	if _, statErr := os.Stat(cfg.WebDir); statErr != nil && cfg.WebDir != "" {
		fmt.Fprintf(stdout, "warning: web directory %s does not exist; API only\n", cfg.WebDir)
	}

	handler := api.New(api.Options{WebDir: cfg.WebDir, Version: Version}).Handler()
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	fmt.Fprintf(stdout, "packetlab %s\n", Version)
	host, port := splitHostPort(cfg.Addr)
	fmt.Fprintf(stdout, "API  http://%s/api/health\n", displayHostPort(host, port))
	if cfg.WebDir != "" {
		fmt.Fprintf(stdout, "Web  http://%s/\n", displayHostPort(host, port))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fail(stderr, err)
			return ExitError
		}
		return ExitOK
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			fail(stderr, err)
			return ExitError
		}
		if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
			fail(stderr, err)
			return ExitError
		}
		fmt.Fprintln(stdout, "packetlab: server stopped")
		return ExitOK
	}
}

func splitHostPort(addr string) (string, string) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "localhost", addr
	}
	return host, port
}

func displayHostPort(host, port string) string {
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return host + ":" + port
}
