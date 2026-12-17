// Command radiogo serves a world radio player UI backed by radio-browser.info.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"radiogo/internal/config"
	"radiogo/internal/favorites"
	"radiogo/internal/launcher"
	"radiogo/internal/radio"
	"radiogo/internal/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "radiogo:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Args[1:], os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	if cfg.ShowVersion {
		fmt.Println("radiogo", config.Version)
		return nil
	}

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	favs, err := favorites.Open(cfg.DataDir)
	if err != nil {
		return err
	}
	srv := server.New(cfg, log, radio.NewClient(cfg.UserAgent), favs)

	ln, err := net.Listen("tcp", cfg.Addr())
	if err != nil {
		// A second launch (e.g. from the app menu) should just show the running instance.
		if errors.Is(err, syscall.EADDRINUSE) && alreadyRunning(cfg.URL()) {
			log.Info("radiogo is already running, opening it", "url", cfg.URL())
			return launcher.Open(cfg.OpenMode, cfg.URL())
		}
		return err
	}

	httpSrv := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- httpSrv.Serve(ln) }()

	log.Info("radiogo is running", "url", cfg.URL(), "data", cfg.DataDir)
	if err := launcher.Open(cfg.OpenMode, cfg.URL()); err != nil {
		log.Warn("could not open the UI automatically", "err", err)
	}

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return httpSrv.Shutdown(shutdownCtx)
}

// alreadyRunning checks whether our own server answers on base.
func alreadyRunning(base string) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(base + "/healthz")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	buf := make([]byte, 16)
	n, _ := resp.Body.Read(buf)
	return string(buf[:n]) == "radiogo"
}
