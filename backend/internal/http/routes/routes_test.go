package routes

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/handler"
	"github.com/clt-coding/TeamON/backend/internal/pkg/jwt"
	"github.com/clt-coding/TeamON/backend/internal/service"
)

type okPinger struct{}

func (okPinger) Ping(context.Context) error { return nil }

// tokens accepts "good" (registration not finished) and "registered" as
// access tokens.
type tokens struct{}

func (tokens) Parse(token string) (*jwt.Claims, error) {
	if token != "good" && token != "registered" {
		return nil, jwt.ErrInvalidToken
	}
	return &jwt.Claims{
		SessionID:            "s",
		RegistrationComplete: token == "registered",
		RegisteredClaims:     gojwt.RegisteredClaims{Subject: "u"},
	}, nil
}

// authStub answers every call with a fixed user, so each route returns its
// success status.
type authStub struct{}

var stubUser = &domain.User{ID: "u", Email: "u@example.com"}
var stubResult = &service.AuthResult{User: stubUser}

func (authStub) StartEmailAuth(context.Context, service.StartEmailInput) error { return nil }
func (authStub) VerifyEmailCode(context.Context, service.VerifyEmailInput) (*service.AuthResult, error) {
	return stubResult, nil
}
func (authStub) LoginWithPassword(context.Context, service.LoginInput) (*service.AuthResult, error) {
	return nil, domain.ErrInvalidCredentials
}
func (authStub) CompleteRegistration(context.Context, service.RegisterInput) (*service.AuthResult, error) {
	return stubResult, nil
}
func (authStub) Refresh(context.Context, string) (*service.AuthResult, error) {
	return nil, domain.ErrInvalidSession
}
func (authStub) Logout(context.Context, string) error             { return nil }
func (authStub) Me(context.Context, string) (*domain.User, error) { return stubUser, nil }

// profileStub returns an empty profile.
type profileStub struct{}

func (profileStub) GetOwn(context.Context, string) (*domain.Profile, error) {
	return &domain.Profile{UserID: "u"}, nil
}

func TestRoutes(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(New(Deps{
		Log:         log,
		CORSOrigins: []string{"http://localhost:5173"},
		DB:          okPinger{},
		Auth:        handler.NewAuth(authStub{}, handler.AuthOptions{}, log),
		Profile:     handler.NewProfile(profileStub{}, log),
		Tokens:      tokens{},
	}))
	defer srv.Close()

	tests := []struct {
		method, path, token string
		wantStatus          int
	}{
		{http.MethodGet, "/api/v1/health", "", http.StatusOK},
		{http.MethodHead, "/api/v1/health", "", http.StatusOK}, // GET patterns also match HEAD
		{http.MethodPost, "/api/v1/health", "", http.StatusMethodNotAllowed},

		{http.MethodPost, "/api/v1/auth/email/start", "", http.StatusAccepted},
		{http.MethodPost, "/api/v1/auth/email/verify", "", http.StatusOK},
		{http.MethodPost, "/api/v1/auth/login", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/auth/login", "", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/v1/auth/refresh", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/auth/logout", "", http.StatusNoContent},
		{http.MethodGet, "/api/v1/auth/email/start", "", http.StatusMethodNotAllowed},

		// Signed-in routes need a valid access token.
		{http.MethodPost, "/api/v1/auth/register", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/auth/register", "bad", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/auth/register", "good", http.StatusOK},
		{http.MethodGet, "/api/v1/me", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/me", "good", http.StatusOK},

		// The profile also needs a finished registration.
		{http.MethodGet, "/api/v1/me/profile", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/me/profile", "good", http.StatusForbidden},
		{http.MethodGet, "/api/v1/me/profile", "registered", http.StatusOK},

		{http.MethodGet, "/api/v1/unknown", "", http.StatusNotFound},
		{http.MethodGet, "/health", "", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path+" "+tt.token, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, srv.URL+tt.path, strings.NewReader(`{}`))
			if err != nil {
				t.Fatal(err)
			}
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestRoutesCORS(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(New(Deps{
		Log:         log,
		CORSOrigins: []string{"http://localhost:5173"},
		DB:          okPinger{},
		Auth:        handler.NewAuth(authStub{}, handler.AuthOptions{}, log),
		Tokens:      tokens{},
	}))
	defer srv.Close()

	// The browser's preflight for a POST with JSON and a bearer token. Without
	// CORS the router would answer 405 (no OPTIONS route).
	req, _ := http.NewRequest(http.MethodOptions, srv.URL+"/api/v1/auth/register", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent || resp.Header.Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Errorf("preflight: status %d, Allow-Origin %q", resp.StatusCode, resp.Header.Get("Access-Control-Allow-Origin"))
	}

	// The real request also carries the CORS headers, even on an error.
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/api/v1/me", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || resp.Header.Get("Access-Control-Allow-Credentials") != "true" {
		t.Errorf("GET /me: status %d, Allow-Credentials %q; the frontend must be able to read the 401",
			resp.StatusCode, resp.Header.Get("Access-Control-Allow-Credentials"))
	}
}
