package middleware

import (
	"net/http"
	"strings"

	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
	"github.com/clt-coding/TeamON/backend/internal/pkg/jwt"
)

// TokenParser verifies access tokens (implemented by *jwt.Manager).
type TokenParser interface {
	Parse(token string) (*jwt.Claims, error)
}

// Authenticate requires a valid "Authorization: Bearer <access token>"
// header and puts the signed-in user into the request context.
func Authenticate(tokens TokenParser) func(http.Handler) http.Handler {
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
