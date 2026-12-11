package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
	"github.com/clt-coding/TeamON/backend/internal/pkg/jwt"
)

// TokenParser verifies access tokens (implemented by *jwt.Manager).
type TokenParser interface {
	Parse(token string) (*jwt.Claims, error)
}

// SessionChecker tells whether a session is still signed in (implemented by
// *repository.SessionRepository).
type SessionChecker interface {
	IsActive(ctx context.Context, sessionID, userID string) (bool, error)
}

// Authenticate requires a valid "Authorization: Bearer <access token>"
// header and puts the signed-in user into the request context.
//
// An access token stays valid for a few minutes whatever happens, so its
// session is checked in the database on every request: after signing out or
// deleting the account the token stops working right away.
func Authenticate(tokens TokenParser, sessions SessionChecker, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || token == "" {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
				return
			}
			claims, err := tokens.Parse(token)
			if err != nil {
				httpx.WriteError(w, http.StatusUnauthorized, "invalid_token", "access token is invalid or expired")
				return
			}
			active, err := sessions.IsActive(r.Context(), claims.SessionID, claims.Subject)
			if err != nil {
				log.ErrorContext(r.Context(), "session check failed", "method", r.Method, "path", r.URL.Path, "error", err)
				httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "something went wrong, try again later")
				return
			}
			if !active {
				httpx.WriteError(w, http.StatusUnauthorized, "invalid_token", "access token is invalid or expired")
				return
			}

			ctx := httpx.WithAuth(r.Context(), httpx.Auth{
				UserID:               claims.Subject,
				SessionID:            claims.SessionID,
				RegistrationComplete: claims.RegistrationComplete,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRegistration blocks users who verified their email but haven't
// submitted the registration form yet. Use it after Authenticate on every
// endpoint except the ones needed to finish signing up.
func RequireRegistration(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, ok := httpx.AuthFrom(r.Context())
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
			return
		}
		if !auth.RegistrationComplete {
			httpx.WriteError(w, http.StatusForbidden, "registration_incomplete", "finish signing up first")
			return
		}
		next.ServeHTTP(w, r)
	})
}
