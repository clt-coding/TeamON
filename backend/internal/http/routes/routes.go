// Package routes wires handlers and middleware into one http.Handler.
package routes

import (
	"log/slog"
	"net/http"

	"github.com/clt-coding/TeamON/backend/internal/http/handler"
	"github.com/clt-coding/TeamON/backend/internal/http/middleware"
)

// New builds the API router. db is usually a *pgxpool.Pool.
func New(log *slog.Logger, db handler.Pinger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", handler.Health(db))

	return middleware.Logger(log)(mux)
}
