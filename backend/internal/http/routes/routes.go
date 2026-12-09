// Package routes wires handlers and middleware into one http.Handler.
package routes

import (
	"log/slog"
	"net/http"

	"github.com/clt-coding/TeamON/backend/internal/http/handler"
	"github.com/clt-coding/TeamON/backend/internal/http/middleware"
)

type Deps struct {
	Log         *slog.Logger
	CORSOrigins []string       // browser origins allowed to call the API
	DB          handler.Pinger // usually a *pgxpool.Pool
	Auth        *handler.Auth
	Profile     *handler.Profile
	Tokens      middleware.TokenParser
}

// New builds the API router.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()
	signedIn := middleware.Authenticate(d.Tokens)

	mux.HandleFunc("GET /api/v1/health", handler.Health(d.DB))

	// Email-first sign-in / sign-up.
	mux.HandleFunc("POST /api/v1/auth/email/start", d.Auth.StartEmail)
	mux.HandleFunc("POST /api/v1/auth/email/verify", d.Auth.VerifyEmail)
	mux.HandleFunc("POST /api/v1/auth/login", d.Auth.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", d.Auth.Refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", d.Auth.Logout)

	// Allowed before the registration form is submitted. Every other endpoint
	// that needs a user should use signedIn + middleware.RequireRegistration.
	mux.Handle("POST /api/v1/auth/register", signedIn(http.HandlerFunc(d.Auth.Register)))
	mux.Handle("GET /api/v1/me", signedIn(http.HandlerFunc(d.Auth.Me)))

	// Player profiles (signed in AND registration finished).
	mux.Handle("GET /api/v1/me/profile", signedIn(middleware.RequireRegistration(http.HandlerFunc(d.Profile.GetMine))))

	return middleware.Logger(d.Log)(middleware.CORS(d.CORSOrigins)(mux))
}
