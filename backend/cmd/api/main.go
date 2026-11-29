package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/config"
	"github.com/clt-coding/TeamON/backend/internal/database"
	"github.com/clt-coding/TeamON/backend/internal/http/handler"
	"github.com/clt-coding/TeamON/backend/internal/http/routes"
)

// Replaced in tests.
var (
	exit                = os.Exit
	logOutput io.Writer = os.Stdout
)

// db is what the server needs from the database pool (*pgxpool.Pool).
type db interface {
	handler.Pinger
	Close()
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, database.NewPool, nil); err != nil {
		slog.Error("server stopped", "error", err)
		exit(1)
	}
}

// run starts the API and blocks until ctx is cancelled or the server fails.
// openDB creates the database pool; onListen (optional) is called once the
// server's listener is open.
func run[D db](
	ctx context.Context,
	openDB func(context.Context, *config.Config) (D, error),
	onListen func(net.Listener),
) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := newLogger(cfg)
	slog.SetDefault(log)

	pool, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	log.Info("database connected")

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", cfg.Addr())
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	srv := &http.Server{
		Handler:           routes.New(log, pool),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Info("server starting", "addr", ln.Addr().String(), "env", cfg.AppEnv)
	if onListen != nil {
		onListen(ln)
	}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	select {
	case err := <-errCh:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func newLogger(cfg *config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	if cfg.IsDevelopment() {
		return slog.New(slog.NewTextHandler(logOutput, opts))
	}
	return slog.New(slog.NewJSONHandler(logOutput, opts))
}
