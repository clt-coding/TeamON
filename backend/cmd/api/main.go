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
	"github.com/clt-coding/TeamON/backend/internal/pkg/hasher"
	"github.com/clt-coding/TeamON/backend/internal/pkg/jwt"
	"github.com/clt-coding/TeamON/backend/internal/pkg/mailer"
	"github.com/clt-coding/TeamON/backend/internal/repository"
	"github.com/clt-coding/TeamON/backend/internal/service"
)

// Replaced in tests.
var (
	exit                = os.Exit
	logOutput io.Writer = os.Stdout
)

// db is what the server needs from the database pool (*pgxpool.Pool).
type db interface {
	handler.Pinger
	repository.DBTX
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
		Handler:           newRouter(cfg, log, pool),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Info("server starting", "addr", ln.Addr().String(), "env", cfg.AppEnv, "cors_origins", cfg.CORSAllowedOrigins)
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

// newRouter wires repositories, services and handlers together.
func newRouter(cfg *config.Config, log *slog.Logger, pool db) http.Handler {
	tokens := jwt.NewManager(cfg.JWTSecret, cfg.JWTAccessTTL)
	sessions := repository.NewSessionRepository(pool)
	users := repository.NewUserRepository(pool)
	listings := repository.NewListingRepository(pool)

	authService := service.NewAuthService(service.AuthDeps{
		Users:     users,
		OTPs:      repository.NewOTPRepository(pool),
		Sessions:  sessions,
		Tokens:    tokens,
		Passwords: hasher.NewPasswordHasher(hasher.DefaultParams),
		Codes:     hasher.NewCodeHasher(cfg.OTPSecret),
		Mailer:    newMailer(cfg, log),
		Config:    service.DefaultAuthConfig(cfg.RefreshTTL()),
	})

	return routes.New(routes.Deps{
		Log:         log,
		CORSOrigins: cfg.CORSAllowedOrigins,
		DB:          pool,
		Auth: handler.NewAuth(authService, handler.AuthOptions{
			SecureCookies: cfg.SecureCookies(),
			SameSite:      cfg.CookieSameSite,
			TrustProxy:    cfg.TrustProxy,
		}, log),
		Profile:  handler.NewProfile(service.NewProfileService(repository.NewProfileRepository(pool)), log),
		Listings: handler.NewListing(service.NewListingService(listings, users), log),
		Apps:     handler.NewApplication(service.NewApplicationService(repository.NewApplicationRepository(pool), listings), log),
		Avatars:  handler.NewAvatar(service.NewAvatarService(repository.NewAvatarRepository(pool)), log),
		Presence: handler.NewPresence(service.NewPresenceService(repository.NewPresenceRepository(pool)), log),
		Tokens:   tokens,
		Sessions: sessions,
	})
}

// newMailer sends through Resend, or only logs emails in development when no
// RESEND_API_KEY is set (config.Load rejects that outside development).
func newMailer(cfg *config.Config, log *slog.Logger) mailer.Sender {
	if cfg.ResendAPIKey == "" {
		log.Warn("RESEND_API_KEY not set: emails are only logged, not sent")
		return mailer.NewLog(log)
	}
	return mailer.NewResend(cfg.ResendAPIKey, cfg.EmailFrom)
}

func newLogger(cfg *config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	if cfg.IsDevelopment() {
		return slog.New(slog.NewTextHandler(logOutput, opts))
	}
	return slog.New(slog.NewJSONHandler(logOutput, opts))
}
