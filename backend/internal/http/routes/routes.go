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
	Listings    *handler.Listing
	Apps        *handler.Application
	Avatars     *handler.Avatar
	Presence    *handler.Presence
	Tokens      middleware.TokenParser
	Sessions    middleware.SessionChecker
}

// New builds the API router.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()
	signedIn := middleware.Authenticate(d.Tokens, d.Sessions, d.Log)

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
	mux.Handle("DELETE /api/v1/me", signedIn(http.HandlerFunc(d.Auth.DeleteMe)))

	// Everything else: signed in AND registration finished.
	registered := func(h http.HandlerFunc) http.Handler {
		return signedIn(middleware.RequireRegistration(h))
	}
	mux.Handle("GET /api/v1/me/profile", registered(d.Profile.GetMine))
	mux.Handle("PUT /api/v1/me/profile", registered(d.Profile.UpdateMine))
	mux.Handle("GET /api/v1/players/{username}", registered(d.Profile.GetPlayer))

	mux.Handle("POST /api/v1/me/heartbeat", registered(d.Presence.Heartbeat))
	mux.Handle("PUT /api/v1/me/status", registered(d.Presence.SetStatus))

	mux.Handle("PUT /api/v1/me/avatar", registered(d.Avatars.Upload))
	mux.Handle("DELETE /api/v1/me/avatar", registered(d.Avatars.Delete))
	// Public, so it works in <img src> (which can't send the access token).
	// The ids are random UUIDs, known only from profiles.
	mux.HandleFunc("GET /api/v1/avatars/{id}", d.Avatars.Get)

	mux.Handle("GET /api/v1/listings", registered(d.Listings.List))
	mux.Handle("POST /api/v1/listings", registered(d.Listings.Create))
	mux.Handle("GET /api/v1/listings/{id}", registered(d.Listings.Get))
	mux.Handle("PUT /api/v1/listings/{id}", registered(d.Listings.Update))
	mux.Handle("PATCH /api/v1/listings/{id}", registered(d.Listings.Patch))
	mux.Handle("DELETE /api/v1/listings/{id}", registered(d.Listings.Delete))
	mux.Handle("POST /api/v1/listings/{id}/close", registered(d.Listings.Close))
	mux.Handle("GET /api/v1/me/listings", registered(d.Listings.ListMine))

	mux.Handle("POST /api/v1/listings/{id}/applications", registered(d.Apps.Apply))
	mux.Handle("GET /api/v1/listings/{id}/applications", registered(d.Apps.ListForListing))
	mux.Handle("POST /api/v1/applications/{id}/withdraw", registered(d.Apps.Withdraw))
	mux.Handle("GET /api/v1/me/applications", registered(d.Apps.ListMine))
	mux.Handle("PATCH /api/v1/applications/{id}/decision", registered(d.Apps.Decide))
	mux.Handle("GET /api/v1/applications/{id}/contact", registered(d.Apps.Contact))

	return middleware.Logger(d.Log)(middleware.CORS(d.CORSOrigins)(mux))
}
