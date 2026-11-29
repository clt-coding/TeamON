// Package database creates the PostgreSQL (Supabase) connection pool.
package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/clt-coding/TeamON/backend/internal/config"
)

// supabaseTransactionPoolerPort is the port of Supabase's pooler in
// transaction mode, which does not support prepared statements.
const supabaseTransactionPoolerPort = 6543

// maxPoolConns is a sanity limit for DB_MAX_CONNS / DB_MIN_CONNS.
// (Supabase plans allow far fewer direct connections than this.)
const maxPoolConns = 1000

// NewPool parses DATABASE_URL, applies the pool settings from the config,
// and checks the connection with a ping before returning.
func NewPool(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := poolConfig(cfg)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}

// poolConfig builds the pool settings without connecting.
func poolConfig(cfg *config.Config) (*pgxpool.Config, error) {
	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}
	if cfg.DBMaxConns < 0 || cfg.DBMaxConns > maxPoolConns {
		return nil, fmt.Errorf("DB_MAX_CONNS must be between 1 and %d, got %d", maxPoolConns, cfg.DBMaxConns)
	}
	if cfg.DBMinConns < 0 || cfg.DBMinConns > maxPoolConns {
		return nil, fmt.Errorf("DB_MIN_CONNS must be between 0 and %d, got %d", maxPoolConns, cfg.DBMinConns)
	}
	if cfg.DBMinConns > cfg.DBMaxConns {
		return nil, fmt.Errorf("DB_MIN_CONNS (%d) is greater than DB_MAX_CONNS (%d)", cfg.DBMinConns, cfg.DBMaxConns)
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}

	poolCfg.MaxConns = int32(cfg.DBMaxConns)
	poolCfg.MinConns = int32(cfg.DBMinConns)
	poolCfg.MaxConnLifetime = cfg.DBMaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.DBMaxConnIdleTime
	poolCfg.HealthCheckPeriod = time.Minute

	if poolCfg.ConnConfig.Port == supabaseTransactionPoolerPort {
		poolCfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}

	return poolCfg, nil
}
