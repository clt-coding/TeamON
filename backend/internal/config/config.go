// Package config reads the backend configuration from environment variables.
package config

import (
	"fmt"
	"log/slog"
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

	JWTSecret                string
	JWTExpiration            time.Duration
	JWTRefreshSecret         string
	JWTRefreshExpirationDays int
}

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
		AppEnv:             getEnv("APP_ENV", "development"),
		ServerHost:         getEnv("SERVER_HOST", "0.0.0.0"),
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		CORSAllowedOrigins: splitList(getEnv("CORS_ALLOWED_ORIGINS", "")),
		DatabaseURL:        getEnv("DATABASE_URL", ""),
		JWTSecret:          getEnv("JWT_SECRET", ""),
		JWTRefreshSecret:   getEnv("JWT_REFRESH_SECRET", ""),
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
	jwtHours, err := getInt("JWT_EXPIRATION_HOURS", 24)
	if err != nil {
		return nil, err
	}
	cfg.JWTExpiration = time.Duration(jwtHours) * time.Hour
	if cfg.JWTRefreshExpirationDays, err = getInt("JWT_REFRESH_EXPIRATION_DAYS", 30); err != nil {
		return nil, err
	}

	return cfg, nil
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
