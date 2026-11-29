package config

import (
	"log/slog"
	"net/http"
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
	"JWT_SECRET", "JWT_ACCESS_TTL", "JWT_REFRESH_EXPIRATION_DAYS", "OTP_SECRET", "TRUST_PROXY", "COOKIE_SAMESITE",
	"RESEND_API_KEY", "EMAIL_FROM",
}

const (
	testJWTSecret = "jwt-secret-jwt-secret-jwt-secret-1234"
	testOTPSecret = "otp-secret-otp-secret-otp-secret-1234"
)

// isolate runs the test in an empty directory with none of the config
// variables set, so the developer's own env and .env files don't leak in.
// It sets only the two required secrets.
func isolate(t *testing.T) string {
	t.Helper()
	for _, k := range allKeys {
		t.Setenv(k, "") // restores the original value after the test
		os.Unsetenv(k)
	}
	t.Setenv("JWT_SECRET", testJWTSecret)
	t.Setenv("OTP_SECRET", testOTPSecret)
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
		CORSAllowedOrigins:       DevOrigins,
		DBMaxConns:               20,
		DBMinConns:               5,
		DBMaxConnLifetime:        time.Hour,
		DBMaxConnIdleTime:        30 * time.Minute,
		JWTSecret:                testJWTSecret,
		JWTAccessTTL:             15 * time.Minute,
		JWTRefreshExpirationDays: 30,
		OTPSecret:                testOTPSecret,
		CookieSameSite:           http.SameSiteLaxMode,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("Load() =\n%+v\nwant\n%+v", cfg, want)
	}
	if got := cfg.RefreshTTL(); got != 30*24*time.Hour {
		t.Errorf("RefreshTTL() = %v, want 720h", got)
	}
}

func TestLoadFromEnv(t *testing.T) {
	isolate(t)
	env := map[string]string{
		"APP_ENV":                     "production",
		"SERVER_HOST":                 "127.0.0.1",
		"SERVER_PORT":                 "9000",
		"LOG_LEVEL":                   "warn",
		"CORS_ALLOWED_ORIGINS":        " https://TeamON.example/ , ,http://localhost:5173 ",
		"COOKIE_SAMESITE":             "None",
		"DATABASE_URL":                "postgres://u:p@h:5432/db",
		"DB_MAX_CONNS":                "10",
		"DB_MIN_CONNS":                "2",
		"DB_MAX_CONN_LIFETIME":        "2h",
		"DB_MAX_CONN_IDLE_TIME":       "5m",
		"JWT_ACCESS_TTL":              "5m",
		"JWT_REFRESH_EXPIRATION_DAYS": "7",
		"TRUST_PROXY":                 "true",
		"RESEND_API_KEY":              "re_test",
		"EMAIL_FROM":                  "TeamON <noreply@example.com>",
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
		CORSAllowedOrigins:       []string{"https://teamon.example", "http://localhost:5173"},
		DatabaseURL:              "postgres://u:p@h:5432/db",
		DBMaxConns:               10,
		DBMinConns:               2,
		DBMaxConnLifetime:        2 * time.Hour,
		DBMaxConnIdleTime:        5 * time.Minute,
		JWTSecret:                testJWTSecret,
		JWTAccessTTL:             5 * time.Minute,
		JWTRefreshExpirationDays: 7,
		OTPSecret:                testOTPSecret,
		TrustProxy:               true,
		CookieSameSite:           http.SameSiteNoneMode,
		ResendAPIKey:             "re_test",
		EmailFrom:                "TeamON <noreply@example.com>",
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
	if !reflect.DeepEqual(cfg.CORSAllowedOrigins, DevOrigins) {
		t.Errorf("CORSAllowedOrigins = %q, want the development defaults", cfg.CORSAllowedOrigins)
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
		{"JWT_ACCESS_TTL", "15"},
		{"JWT_REFRESH_EXPIRATION_DAYS", "x"},
		{"TRUST_PROXY", "maybe"},
		{"COOKIE_SAMESITE", "sometimes"},
		{"CORS_ALLOWED_ORIGINS", "*"},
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

func TestLoadValidation(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"missing JWT secret", map[string]string{"JWT_SECRET": ""}, "JWT_SECRET"},
		{"short JWT secret", map[string]string{"JWT_SECRET": "short"}, "JWT_SECRET"},
		{"missing OTP secret", map[string]string{"OTP_SECRET": ""}, "OTP_SECRET"},
		{"zero access TTL", map[string]string{"JWT_ACCESS_TTL": "0s"}, "JWT_ACCESS_TTL"},
		{"zero refresh days", map[string]string{"JWT_REFRESH_EXPIRATION_DAYS": "0"}, "JWT_REFRESH_EXPIRATION_DAYS"},
		{"no Resend key in production", map[string]string{"APP_ENV": "production"}, "RESEND_API_KEY"},
		{"Resend key without sender", map[string]string{"RESEND_API_KEY": "re_test"}, "EMAIL_FROM"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolate(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Load() error = %v, want it to mention %s", err, tt.wantErr)
			}
		})
	}
}

func TestLoadDevelopmentWithoutResend(t *testing.T) {
	isolate(t) // development, no RESEND_API_KEY: emails are only logged

	if _, err := Load(); err != nil {
		t.Errorf("Load() error = %v, want nil", err)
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

func TestGetBool(t *testing.T) {
	const key = "TEAMON_TEST_GET_BOOL"
	for value, want := range map[string]bool{"": true, "true": true, "1": true, "false": false, "0": false} {
		t.Setenv(key, value)
		got, err := getBool(key, true)
		if err != nil || got != want {
			t.Errorf("getBool(%q) = %v, %v; want %v", value, got, err, want)
		}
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

func TestParseOrigins(t *testing.T) {
	got, err := parseOrigins("https://teamon.example, http://LOCALHOST:5173/,https://a.b.example:8443")
	want := []string{"https://teamon.example", "http://localhost:5173", "https://a.b.example:8443"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("parseOrigins() = %q, %v; want %q", got, err, want)
	}
	if got, err := parseOrigins(""); err != nil || got != nil {
		t.Errorf("parseOrigins(\"\") = %q, %v; want nil", got, err)
	}

	for _, bad := range []string{
		"*",
		"teamon.example",
		"ftp://teamon.example",
		"https://",
		"https://teamon.example/app",
		"https://teamon.example?x=1",
		"https://teamon.example#top",
		"https://user@teamon.example",
		"http://[::1",
	} {
		if _, err := parseOrigins(bad); err == nil || !strings.Contains(err.Error(), "CORS_ALLOWED_ORIGINS") {
			t.Errorf("parseOrigins(%q) error = %v, want a CORS_ALLOWED_ORIGINS error", bad, err)
		}
	}
}

func TestProductionHasNoDefaultOrigins(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("RESEND_API_KEY", "re_test")
	t.Setenv("EMAIL_FROM", "a@b.co")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CORSAllowedOrigins != nil {
		t.Errorf("CORSAllowedOrigins = %q, want none unless configured", cfg.CORSAllowedOrigins)
	}
}

func TestParseSameSite(t *testing.T) {
	for in, want := range map[string]http.SameSite{"lax": http.SameSiteLaxMode, "Strict": http.SameSiteStrictMode, "NONE": http.SameSiteNoneMode} {
		if got, err := parseSameSite(in); err != nil || got != want {
			t.Errorf("parseSameSite(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
}

func TestSecureCookies(t *testing.T) {
	tests := []struct {
		env      string
		sameSite http.SameSite
		want     bool
	}{
		{"development", http.SameSiteLaxMode, false},
		{"development", http.SameSiteNoneMode, true}, // browsers require Secure with SameSite=None
		{"production", http.SameSiteLaxMode, true},
		{"staging", http.SameSiteStrictMode, true},
	}
	for _, tt := range tests {
		if got := (&Config{AppEnv: tt.env, CookieSameSite: tt.sameSite}).SecureCookies(); got != tt.want {
			t.Errorf("SecureCookies(%s, %v) = %v, want %v", tt.env, tt.sameSite, got, tt.want)
		}
	}
}
