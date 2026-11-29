// Package config reads the backend configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv             string
	ServerHost         string
	ServerPort         string
	LogLevel           slog.Level
	CORSAllowedOrigins []string

	DatabaseURL       string
	DBMaxConns        int
	DBMinConns        int
	DBMaxConnLifetime time.Duration
	DBMaxConnIdleTime time.Duration

	JWTSecret                string        // signs access tokens
	JWTAccessTTL             time.Duration // access token lifetime
	JWTRefreshExpirationDays int           // refresh token (session) lifetime
	OTPSecret                string        // HMAC key for email codes
	TrustProxy               bool          // take the client IP from X-Forwarded-For
	CookieSameSite           http.SameSite // SameSite of the refresh-token cookie

	ResendAPIKey string
	EmailFrom    string
}

// MinSecretLength is the minimum length of JWT_SECRET and OTP_SECRET.
const MinSecretLength = 32

// Load reads .env.local and .env (if present) and then the process environment.
// Variables already set in the environment win over values from the files.
func Load() (*Config, error) {
	for _, f := range []string{".env.local", ".env"} {
		if _, err := os.Stat(f); err == nil {
			if err := godotenv.Load(f); err != nil {
				return nil, fmt.Errorf("load %s: %w", f, err)
			}
		}
	}

	cfg := &Config{
		AppEnv:       getEnv("APP_ENV", "development"),
		ServerHost:   getEnv("SERVER_HOST", "0.0.0.0"),
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		DatabaseURL:  getEnv("DATABASE_URL", ""),
		JWTSecret:    getEnv("JWT_SECRET", ""),
		OTPSecret:    getEnv("OTP_SECRET", ""),
		ResendAPIKey: getEnv("RESEND_API_KEY", ""),
		EmailFrom:    getEnv("EMAIL_FROM", ""),
	}

	var err error
	if cfg.LogLevel, err = parseLogLevel(getEnv("LOG_LEVEL", "info")); err != nil {
		return nil, err
	}
	if cfg.DBMaxConns, err = getInt("DB_MAX_CONNS", 20); err != nil {
		return nil, err
	}
	if cfg.DBMinConns, err = getInt("DB_MIN_CONNS", 5); err != nil {
		return nil, err
	}
	if cfg.DBMaxConnLifetime, err = getDuration("DB_MAX_CONN_LIFETIME", time.Hour); err != nil {
		return nil, err
	}
	if cfg.DBMaxConnIdleTime, err = getDuration("DB_MAX_CONN_IDLE_TIME", 30*time.Minute); err != nil {
		return nil, err
	}
	if cfg.JWTAccessTTL, err = getDuration("JWT_ACCESS_TTL", 15*time.Minute); err != nil {
		return nil, err
	}
	if cfg.JWTRefreshExpirationDays, err = getInt("JWT_REFRESH_EXPIRATION_DAYS", 30); err != nil {
		return nil, err
	}
	if cfg.TrustProxy, err = getBool("TRUST_PROXY", false); err != nil {
		return nil, err
	}
	if cfg.CookieSameSite, err = parseSameSite(getEnv("COOKIE_SAMESITE", "lax")); err != nil {
		return nil, err
	}
	if cfg.CORSAllowedOrigins, err = parseOrigins(getEnv("CORS_ALLOWED_ORIGINS", "")); err != nil {
		return nil, err
	}
	if cfg.CORSAllowedOrigins == nil && cfg.IsDevelopment() {
		cfg.CORSAllowedOrigins = DevOrigins
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if len(c.JWTSecret) < MinSecretLength {
		return fmt.Errorf("JWT_SECRET must be at least %d characters (generate one: openssl rand -base64 48)", MinSecretLength)
	}
	if len(c.OTPSecret) < MinSecretLength {
		return fmt.Errorf("OTP_SECRET must be at least %d characters (generate one: openssl rand -base64 48)", MinSecretLength)
	}
	if c.JWTAccessTTL <= 0 {
		return errors.New("JWT_ACCESS_TTL must be positive")
	}
	if c.JWTRefreshExpirationDays < 1 {
		return errors.New("JWT_REFRESH_EXPIRATION_DAYS must be at least 1")
	}
	if c.ResendAPIKey == "" && !c.IsDevelopment() {
		return errors.New("RESEND_API_KEY is required outside development")
	}
	if c.ResendAPIKey != "" && c.EmailFrom == "" {
		return errors.New(`EMAIL_FROM is required with RESEND_API_KEY, e.g. "TeamON <noreply@your-domain>"`)
	}
	return nil
}

// SecureCookies reports whether cookies get the Secure flag (HTTPS only).
// Always on outside development, and with SameSite=None, which browsers
// accept only together with Secure.
func (c *Config) SecureCookies() bool {
	return !c.IsDevelopment() || c.CookieSameSite == http.SameSiteNoneMode
}

// DevOrigins are allowed by CORS in development when CORS_ALLOWED_ORIGINS is
// empty: the Vite dev server (npm run dev) and preview (npm run preview).
var DevOrigins = []string{
	"http://localhost:5173", "http://127.0.0.1:5173",
	"http://localhost:4173", "http://127.0.0.1:4173",
}

// parseOrigins reads a comma-separated list of origins like
// "https://teamon.example,http://localhost:5173". Each must be
// scheme://host[:port] with nothing after it; "*" isn't allowed because the
// API sends credentials (cookies).
func parseOrigins(raw string) ([]string, error) {
	var origins []string
	for _, item := range splitList(raw) {
		u, err := url.Parse(item)
		ok := err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" &&
			(u.Path == "" || u.Path == "/") && u.User == nil && u.RawQuery == "" && u.Fragment == ""
		if !ok {
			return nil, fmt.Errorf(`CORS_ALLOWED_ORIGINS: %q is not an origin like "https://teamon.example" (no "*", no path)`, item)
		}
		origins = append(origins, strings.ToLower(u.Scheme+"://"+u.Host))
	}
	return origins, nil
}

func parseSameSite(s string) (http.SameSite, error) {
	switch strings.ToLower(s) {
	case "lax":
		return http.SameSiteLaxMode, nil
	case "strict":
		return http.SameSiteStrictMode, nil
	case "none":
		return http.SameSiteNoneMode, nil
	}
	return 0, fmt.Errorf("COOKIE_SAMESITE: %q must be lax, strict or none", s)
}

// RefreshTTL is the lifetime of a session's refresh token.
func (c *Config) RefreshTTL() time.Duration {
	return time.Duration(c.JWTRefreshExpirationDays) * 24 * time.Hour
}

func (c *Config) Addr() string { return c.ServerHost + ":" + c.ServerPort }

func (c *Config) IsDevelopment() bool { return c.AppEnv == "development" }

func getEnv(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	// godotenv keeps the inline comment as the value when the value is
	// empty (e.g. `DATABASE_URL=   # comment`), so treat that as unset.
	if v == "" || strings.HasPrefix(v, "#") {
		return fallback
	}
	return v
}

func getInt(key string, fallback int) (int, error) {
	v := getEnv(key, "")
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid integer %q", key, v)
	}
	return n, nil
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := getEnv(key, "")
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid duration %q", key, v)
	}
	return d, nil
}

func getBool(key string, fallback bool) (bool, error) {
	v := getEnv(key, "")
	if v == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: invalid boolean %q", key, v)
	}
	return b, nil
}

func parseLogLevel(s string) (slog.Level, error) {
	var l slog.Level
	if err := l.UnmarshalText([]byte(s)); err != nil {
		return 0, fmt.Errorf("LOG_LEVEL: invalid level %q", s)
	}
	return l, nil
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
