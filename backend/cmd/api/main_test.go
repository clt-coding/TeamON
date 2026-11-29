package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/clt-coding/TeamON/backend/internal/config"
	"github.com/clt-coding/TeamON/backend/internal/pkg/mailer"
)

// setup isolates a test from the developer's env and silences logging.
func setup(t *testing.T) {
	t.Helper()
	for _, k := range []string{"APP_ENV", "SERVER_HOST", "LOG_LEVEL", "DATABASE_URL", "DB_MAX_CONNS", "DB_MIN_CONNS",
		"JWT_ACCESS_TTL", "JWT_REFRESH_EXPIRATION_DAYS", "TRUST_PROXY", "RESEND_API_KEY", "EMAIL_FROM"} {
		t.Setenv(k, "")
	}
	t.Setenv("JWT_SECRET", "jwt-secret-jwt-secret-jwt-secret-1234")
	t.Setenv("OTP_SECRET", "otp-secret-otp-secret-otp-secret-1234")
	t.Setenv("SERVER_HOST", "127.0.0.1")
	t.Setenv("SERVER_PORT", "0") // any free port

	oldOut, oldDefault := logOutput, slog.Default()
	logOutput = io.Discard
	t.Cleanup(func() {
		logOutput = oldOut
		slog.SetDefault(oldDefault)
	})
}

type fakeDB struct {
	pingErr error
	closed  bool
}

var errNoQueries = errors.New("fakeDB: no queries in these tests")

func (f *fakeDB) Ping(context.Context) error { return f.pingErr }
func (f *fakeDB) Close()                     { f.closed = true }
func (f *fakeDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errNoQueries
}
func (f *fakeDB) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, errNoQueries }
func (f *fakeDB) QueryRow(context.Context, string, ...any) pgx.Row        { return nil }

func openFake(db *fakeDB, err error) func(context.Context, *config.Config) (*fakeDB, error) {
	return func(context.Context, *config.Config) (*fakeDB, error) { return db, err }
}

func TestRunServesAndShutsDown(t *testing.T) {
	setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db := &fakeDB{}
	var status int
	err := run(ctx, openFake(db, nil), func(ln net.Listener) {
		go func() {
			defer cancel()
			resp, err := http.Get("http://" + ln.Addr().String() + "/api/v1/health")
			if err != nil {
				t.Errorf("GET /health: %v", err)
				return
			}
			resp.Body.Close()
			status = resp.StatusCode
		}()
	})

	if err != nil {
		t.Fatalf("run() error = %v, want nil after shutdown", err)
	}
	if status != http.StatusOK {
		t.Errorf("health status = %d, want 200", status)
	}
	if !db.closed {
		t.Error("database pool was not closed")
	}
}

func TestRunConfigError(t *testing.T) {
	setup(t)
	t.Setenv("DB_MAX_CONNS", "many")

	err := run(context.Background(), openFake(&fakeDB{}, nil), nil)
	if err == nil || !strings.Contains(err.Error(), "DB_MAX_CONNS") {
		t.Errorf("run() error = %v, want config error", err)
	}
}

func TestRunDatabaseError(t *testing.T) {
	setup(t)
	want := errors.New("db down")

	if err := run(context.Background(), openFake(nil, want), nil); !errors.Is(err, want) {
		t.Errorf("run() error = %v, want %v", err, want)
	}
}

func TestRunListenError(t *testing.T) {
	setup(t)
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	_, port, _ := net.SplitHostPort(busy.Addr().String())
	t.Setenv("SERVER_PORT", port)

	db := &fakeDB{}
	err = run(context.Background(), openFake(db, nil), nil)
	if err == nil || !strings.Contains(err.Error(), "listen") {
		t.Errorf("run() error = %v, want listen error", err)
	}
	if !db.closed {
		t.Error("database pool was not closed after listen error")
	}
}

func TestRunServeError(t *testing.T) {
	setup(t)

	// Closing the listener makes Serve fail straight away.
	err := run(context.Background(), openFake(&fakeDB{}, nil), func(ln net.Listener) { ln.Close() })
	if err == nil || !strings.Contains(err.Error(), "serve") {
		t.Errorf("run() error = %v, want serve error", err)
	}
}

func TestMainExitsOnError(t *testing.T) {
	setup(t) // DATABASE_URL is empty, so the real database.NewPool fails

	code := -1
	oldExit := exit
	exit = func(c int) { code = c }
	t.Cleanup(func() { exit = oldExit })

	main()

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
}

func TestNewLogger(t *testing.T) {
	tests := []struct {
		env      string
		wantText bool
	}{
		{"development", true},
		{"staging", false},
		{"production", false},
	}
	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			log := newLogger(&config.Config{AppEnv: tt.env, LogLevel: slog.LevelWarn})

			_, isText := log.Handler().(*slog.TextHandler)
			_, isJSON := log.Handler().(*slog.JSONHandler)
			if isText != tt.wantText || isJSON == tt.wantText {
				t.Errorf("handler = %T, want text=%v", log.Handler(), tt.wantText)
			}
		})
	}
}

func TestNewLoggerLevel(t *testing.T) {
	log := newLogger(&config.Config{AppEnv: "production", LogLevel: slog.LevelWarn})
	ctx := t.Context()

	if log.Enabled(ctx, slog.LevelInfo) {
		t.Error("info should be disabled when LOG_LEVEL=warn")
	}
	if !log.Enabled(ctx, slog.LevelWarn) {
		t.Error("warn should be enabled when LOG_LEVEL=warn")
	}
}

func TestNewMailer(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	if _, ok := newMailer(&config.Config{}, log).(*mailer.Log); !ok {
		t.Error("without RESEND_API_KEY the mailer should only log")
	}
	if _, ok := newMailer(&config.Config{ResendAPIKey: "re_x", EmailFrom: "a@b.c"}, log).(*mailer.Resend); !ok {
		t.Error("with RESEND_API_KEY the mailer should send through Resend")
	}
}

func TestRouterWiresAuth(t *testing.T) {
	cfg := &config.Config{AppEnv: "development", JWTSecret: "jwt-secret-jwt-secret-jwt-secret-1234",
		OTPSecret: "otp-secret-otp-secret-otp-secret-1234", JWTAccessTTL: time.Minute, JWTRefreshExpirationDays: 1}
	h := newRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), &fakeDB{})

	// No token: the auth middleware answers before any database call.
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/me", nil))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("GET /api/v1/me without a token = %d, want 401", w.Code)
	}

	// Invalid email: the auth service answers before any database call.
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/auth/email/start", strings.NewReader(`{"email":"nope"}`)))
	if w.Code != http.StatusBadRequest {
		t.Errorf("POST /api/v1/auth/email/start with a bad email = %d, want 400", w.Code)
	}
}
