package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var allKeys = []string{
	"APP_ENV", "SERVER_HOST", "SERVER_PORT", "LOG_LEVEL", "CORS_ALLOWED_ORIGINS",
	"DATABASE_URL", "DB_MAX_CONNS", "DB_MIN_CONNS", "DB_MAX_CONN_LIFETIME", "DB_MAX_CONN_IDLE_TIME",
	"JWT_SECRET", "JWT_EXPIRATION_HOURS", "JWT_REFRESH_SECRET", "JWT_REFRESH_EXPIRATION_DAYS",
}

// isolate runs the test in an empty directory with none of the config
// variables set, so the developer's own env and .env files don't leak in.
func isolate(t *testing.T) string {
	t.Helper()
	for _, k := range allKeys {
		t.Setenv(k, "") // restores the original value after the test
		os.Unsetenv(k)
	}
	dir := t.TempDir()
	t.Chdir(dir)
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDefaults(t *testing.T) {
	isolate(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := &Config{
		AppEnv:                   "development",
		ServerHost:               "0.0.0.0",
		ServerPort:               "8080",
		LogLevel:                 slog.LevelInfo,
		DBMaxConns:               20,
		DBMinConns:               5,
		DBMaxConnLifetime:        time.Hour,
		DBMaxConnIdleTime:        30 * time.Minute,
		JWTExpiration:            24 * time.Hour,
		JWTRefreshExpirationDays: 30,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("Load() =\n%+v\nwant\n%+v", cfg, want)
	}
}

func TestLoadFromEnv(t *testing.T) {
	isolate(t)
	env := map[string]string{
		"APP_ENV":                     "production",
		"SERVER_HOST":                 "127.0.0.1",
		"SERVER_PORT":                 "9000",
		"LOG_LEVEL":                   "warn",
		"CORS_ALLOWED_ORIGINS":        " http://a.com , ,http://b.com ",
		"DATABASE_URL":                "postgres://u:p@h:5432/db",
		"DB_MAX_CONNS":                "10",
		"DB_MIN_CONNS":                "2",
		"DB_MAX_CONN_LIFETIME":        "2h",
		"DB_MAX_CONN_IDLE_TIME":       "5m",
		"JWT_SECRET":                  "s1",
		"JWT_EXPIRATION_HOURS":        "1",
		"JWT_REFRESH_SECRET":          "s2",
		"JWT_REFRESH_EXPIRATION_DAYS": "7",
	}
	for k, v := range env {
		t.Setenv(k, v)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := &Config{
		AppEnv:                   "production",
		ServerHost:               "127.0.0.1",
		ServerPort:               "9000",
		LogLevel:                 slog.LevelWarn,
		CORSAllowedOrigins:       []string{"http://a.com", "http://b.com"},
		DatabaseURL:              "postgres://u:p@h:5432/db",
		DBMaxConns:               10,
		DBMinConns:               2,
		DBMaxConnLifetime:        2 * time.Hour,
		DBMaxConnIdleTime:        5 * time.Minute,
		JWTSecret:                "s1",
		JWTExpiration:            time.Hour,
		JWTRefreshSecret:         "s2",
		JWTRefreshExpirationDays: 7,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("Load() =\n%+v\nwant\n%+v", cfg, want)
	}
	if got := cfg.Addr(); got != "127.0.0.1:9000" {
		t.Errorf("Addr() = %q, want %q", got, "127.0.0.1:9000")
	}
	if cfg.IsDevelopment() {
		t.Error("IsDevelopment() = true for production")
	}
}

func TestLoadFromEnvFiles(t *testing.T) {
	dir := isolate(t)
	writeFile(t, filepath.Join(dir, ".env.local"), strings.Join([]string{
		"SERVER_PORT=7000              # port",
		"DATABASE_URL=                 # empty value with a comment",
		"CORS_ALLOWED_ORIGINS=         # empty value with a comment",
		"LOG_LEVEL=debug",
	}, "\n"))
	// .env is loaded after .env.local, so it must not override it.
	writeFile(t, filepath.Join(dir, ".env"), "SERVER_PORT=1111\nSERVER_HOST=localhost\n")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ServerPort != "7000" {
		t.Errorf("ServerPort = %q, want 7000 (.env.local wins over .env)", cfg.ServerPort)
	}
	if cfg.ServerHost != "localhost" {
		t.Errorf("ServerHost = %q, want localhost (from .env)", cfg.ServerHost)
	}
	if cfg.DatabaseURL != "" {
		t.Errorf("DatabaseURL = %q, want empty (comment must not become the value)", cfg.DatabaseURL)
	}
	if cfg.CORSAllowedOrigins != nil {
		t.Errorf("CORSAllowedOrigins = %q, want nil", cfg.CORSAllowedOrigins)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Errorf("LogLevel = %v, want debug", cfg.LogLevel)
	}
}

func TestLoadEnvWinsOverFile(t *testing.T) {
	dir := isolate(t)
	writeFile(t, filepath.Join(dir, ".env.local"), "SERVER_PORT=7000\n")
	t.Setenv("SERVER_PORT", "9999")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ServerPort != "9999" {
		t.Errorf("ServerPort = %q, want 9999", cfg.ServerPort)
	}
}

func TestLoadInvalidEnvFile(t *testing.T) {
	dir := isolate(t)
	writeFile(t, filepath.Join(dir, ".env.local"), "NOT A VALID LINE\n")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), ".env.local") {
		t.Errorf("Load() error = %v, want error mentioning .env.local", err)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	tests := []struct {
		key, value string
	}{
		{"LOG_LEVEL", "loud"},
		{"DB_MAX_CONNS", "many"},
		{"DB_MIN_CONNS", "1.5"},
		{"DB_MAX_CONN_LIFETIME", "1 hour"},
		{"DB_MAX_CONN_IDLE_TIME", "30"},
		{"JWT_EXPIRATION_HOURS", "a day"},
		{"JWT_REFRESH_EXPIRATION_DAYS", "x"},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			isolate(t)
			t.Setenv(tt.key, tt.value)

			_, err := Load()
			if err == nil {
				t.Fatalf("Load() with %s=%q: want error, got nil", tt.key, tt.value)
			}
			if !strings.Contains(err.Error(), tt.key) {
				t.Errorf("error %q should mention %s", err, tt.key)
			}
		})
	}
}

func TestIsDevelopment(t *testing.T) {
	for env, want := range map[string]bool{"development": true, "staging": false, "production": false} {
		if got := (&Config{AppEnv: env}).IsDevelopment(); got != want {
			t.Errorf("IsDevelopment() for %q = %v, want %v", env, got, want)
		}
	}
}

func TestGetEnv(t *testing.T) {
	const key = "TEAMON_TEST_GET_ENV"
	tests := []struct {
		name, value, want string
	}{
		{"set", "value", "value"},
		{"trimmed", "  value  ", "value"},
		{"empty", "", "fallback"},
		{"whitespace", "   ", "fallback"},
		{"comment only", "# a comment", "fallback"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(key, tt.value)
			if got := getEnv(key, "fallback"); got != tt.want {
				t.Errorf("getEnv() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSplitList(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{" , ,", nil},
		{"a", []string{"a"}},
		{"a,b", []string{"a", "b"}},
		{" a , , b ", []string{"a", "b"}},
	}
	for _, tt := range tests {
		if got := splitList(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("splitList(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := map[string]slog.Level{
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
		"DEBUG": slog.LevelDebug,
	}
	for in, want := range tests {
		got, err := parseLogLevel(in)
		if err != nil || got != want {
			t.Errorf("parseLogLevel(%q) = %v, %v; want %v, nil", in, got, err, want)
		}
	}
	if _, err := parseLogLevel("verbose"); err == nil {
		t.Error("parseLogLevel(\"verbose\"): want error")
	}
}
