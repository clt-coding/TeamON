package database

import (
	"context"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgproto3"

	"github.com/clt-coding/TeamON/backend/internal/config"
)

func testConfig(url string) *config.Config {
	return &config.Config{
		DatabaseURL:       url,
		DBMaxConns:        10,
		DBMinConns:        2,
		DBMaxConnLifetime: 2 * time.Hour,
		DBMaxConnIdleTime: 10 * time.Minute,
	}
}

func TestPoolConfigAppliesSettings(t *testing.T) {
	cfg := testConfig("postgres://user:pass@db.example.com:5432/postgres?sslmode=require")

	pc, err := poolConfig(cfg)
	if err != nil {
		t.Fatalf("poolConfig() error = %v", err)
	}

	if pc.MaxConns != 10 || pc.MinConns != 2 {
		t.Errorf("MaxConns/MinConns = %d/%d, want 10/2", pc.MaxConns, pc.MinConns)
	}
	if pc.MaxConnLifetime != 2*time.Hour {
		t.Errorf("MaxConnLifetime = %v, want 2h", pc.MaxConnLifetime)
	}
	if pc.MaxConnIdleTime != 10*time.Minute {
		t.Errorf("MaxConnIdleTime = %v, want 10m", pc.MaxConnIdleTime)
	}
	if pc.HealthCheckPeriod != time.Minute {
		t.Errorf("HealthCheckPeriod = %v, want 1m", pc.HealthCheckPeriod)
	}

	cc := pc.ConnConfig
	if cc.Host != "db.example.com" || cc.Port != 5432 || cc.User != "user" || cc.Database != "postgres" {
		t.Errorf("parsed conn = %s@%s:%d/%s", cc.User, cc.Host, cc.Port, cc.Database)
	}
}

func TestPoolConfigQueryExecMode(t *testing.T) {
	tests := []struct {
		name string
		port string
		want pgx.QueryExecMode
	}{
		{"session pooler / direct", "5432", pgx.QueryExecModeCacheStatement},
		{"transaction pooler", "6543", pgx.QueryExecModeSimpleProtocol},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pc, err := poolConfig(testConfig("postgres://u:p@localhost:" + tt.port + "/db"))
			if err != nil {
				t.Fatalf("poolConfig() error = %v", err)
			}
			if got := pc.ConnConfig.DefaultQueryExecMode; got != tt.want {
				t.Errorf("DefaultQueryExecMode = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPoolConfigErrors(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *config.Config
		wantErr string
	}{
		{"missing url", testConfig(""), "DATABASE_URL is not set"},
		{"invalid url", testConfig("postgres://u:p@localhost:notaport/db"), "parse DATABASE_URL"},
		{"min greater than max", &config.Config{DatabaseURL: "postgres://localhost/db", DBMaxConns: 1, DBMinConns: 5}, "DB_MIN_CONNS"},
		{"max negative", &config.Config{DatabaseURL: "postgres://localhost/db", DBMaxConns: -1}, "DB_MAX_CONNS"},
		{"max too large", &config.Config{DatabaseURL: "postgres://localhost/db", DBMaxConns: 5_000_000_000}, "DB_MAX_CONNS"},
		{"min negative", &config.Config{DatabaseURL: "postgres://localhost/db", DBMaxConns: 5, DBMinConns: -1}, "DB_MIN_CONNS"},
		{"min too large", &config.Config{DatabaseURL: "postgres://localhost/db", DBMaxConns: 5, DBMinConns: 2000}, "DB_MIN_CONNS"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := poolConfig(tt.cfg)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("poolConfig() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestNewPoolMissingURL(t *testing.T) {
	if _, err := NewPool(context.Background(), testConfig("")); err == nil {
		t.Fatal("NewPool() with empty DATABASE_URL: want error")
	}
}

func TestNewPoolInvalidPoolSize(t *testing.T) {
	cfg := testConfig("postgres://u:p@127.0.0.1:1/db")
	cfg.DBMaxConns, cfg.DBMinConns = 0, 0

	_, err := NewPool(context.Background(), cfg)
	if err == nil || !strings.Contains(err.Error(), "create pool") {
		t.Errorf("NewPool() error = %v, want it to contain %q", err, "create pool")
	}
}

func TestNewPoolSuccess(t *testing.T) {
	addr := startFakePostgres(t)
	cfg := testConfig("postgres://u:p@" + addr + "/db?sslmode=disable")
	cfg.DBMinConns = 0

	pool, err := NewPool(context.Background(), cfg)
	if err != nil {
		t.Fatalf("NewPool() error = %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		t.Errorf("Ping() after NewPool = %v", err)
	}
}

// startFakePostgres runs a minimal server that speaks just enough of the
// PostgreSQL wire protocol for pgx to connect and ping: it accepts any login
// and answers every query with an empty result.
func startFakePostgres(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go serveFakePostgres(conn)
		}
	}()
	return ln.Addr().String()
}

func serveFakePostgres(conn net.Conn) {
	defer conn.Close()
	be := pgproto3.NewBackend(conn, conn)

	msg, err := be.ReceiveStartupMessage()
	if err != nil {
		return
	}
	if _, ok := msg.(*pgproto3.SSLRequest); ok {
		if _, err := conn.Write([]byte("N")); err != nil {
			return
		}
		if _, err := be.ReceiveStartupMessage(); err != nil {
			return
		}
	}

	be.Send(&pgproto3.AuthenticationOk{})
	be.Send(&pgproto3.BackendKeyData{ProcessID: 1, SecretKey: []byte{0, 0, 0, 1}})
	be.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
	if err := be.Flush(); err != nil {
		return
	}

	for {
		msg, err := be.Receive()
		if err != nil {
			return
		}
		switch msg.(type) {
		case *pgproto3.Query:
			be.Send(&pgproto3.EmptyQueryResponse{})
			be.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
			if err := be.Flush(); err != nil {
				return
			}
		case *pgproto3.Terminate:
			return
		}
	}
}

func TestNewPoolUnreachable(t *testing.T) {
	// Port 1 on localhost refuses connections, so the ping fails fast.
	cfg := testConfig("postgres://u:p@127.0.0.1:1/db?connect_timeout=2")
	cfg.DBMinConns = 0

	pool, err := NewPool(context.Background(), cfg)
	if err == nil {
		pool.Close()
		t.Fatal("NewPool() to unreachable host: want error")
	}
	if !strings.Contains(err.Error(), "ping database") {
		t.Errorf("error = %v, want it to contain %q", err, "ping database")
	}
}

// TestNewPoolIntegration runs only when TEST_DATABASE_URL points to a real
// database, e.g. a local `supabase start`:
//
//	TEST_DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres go test ./internal/database/
func TestNewPoolIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg := testConfig(url)
	cfg.DBMinConns = 0
	pool, err := NewPool(ctx, cfg)
	if err != nil {
		t.Fatalf("NewPool() error = %v", err)
	}
	defer pool.Close()

	var one int
	if err := pool.QueryRow(ctx, "select 1").Scan(&one); err != nil || one != 1 {
		t.Fatalf("select 1 = %d, %v", one, err)
	}
}
