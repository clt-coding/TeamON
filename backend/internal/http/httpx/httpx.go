// Package httpx has small HTTP helpers shared by handlers and middleware:
// JSON responses, the error format and the signed-in user in the context.
package httpx

import (
	"context"
	"encoding/json"
	"net/http"
)

// WriteJSON writes v as a JSON response with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ErrorBody is the body of every error response, e.g.
// {"error": "invalid or expired code", "code": "invalid_code"}.
// "code" is stable for the frontend; "error" is a human-readable message.
// "field" names the invalid request field, for code "invalid_field".
type ErrorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
	Field string `json:"field,omitempty"`
}

func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorBody{Error: message, Code: code})
}

// Auth is the signed-in user, taken from the access token.
type Auth struct {
	UserID               string
	SessionID            string
	RegistrationComplete bool
}

type authKey struct{}

func WithAuth(ctx context.Context, a Auth) context.Context {
	return context.WithValue(ctx, authKey{}, a)
}

// AuthFrom returns the signed-in user, if the request went through the
// authentication middleware.
func AuthFrom(ctx context.Context) (Auth, bool) {
	a, ok := ctx.Value(authKey{}).(Auth)
	return a, ok
}
