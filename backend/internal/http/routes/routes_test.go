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
func (authStub) DeleteAccount(context.Context, string) error      { return nil }

// sessionStub says every session is signed in, unless ended.
type sessionStub struct{ ended bool }

func (s sessionStub) IsActive(context.Context, string, string) (bool, error) { return !s.ended, nil }

// presenceStub answers every call.
type presenceStub struct{}

func (presenceStub) Heartbeat(context.Context, string, bool) (domain.Presence, error) {
	return domain.Presence{}, nil
}
func (presenceStub) SetStatus(context.Context, string, string) (domain.Presence, error) {
	return domain.Presence{}, nil
}

// profileStub returns an empty profile.
type profileStub struct{}

func (profileStub) GetOwn(context.Context, string) (*domain.Profile, error) {
	return &domain.Profile{UserID: "u"}, nil
}
func (profileStub) UpdateOwn(context.Context, string, domain.ProfileInput) (*domain.Profile, error) {
	return &domain.Profile{UserID: "u"}, nil
}
func (profileStub) GetPublic(_ context.Context, username string) (*domain.Profile, error) {
	if username != "nyxie" {
		return nil, domain.ErrNotFound
	}
	return &domain.Profile{UserID: "u"}, nil
}

// listingStub knows one listing, "known".
type listingStub struct{}

var stubListing = &domain.Listing{ID: "known"}
var stubPage = &service.ListingPage{Listings: []domain.Listing{}}

func (listingStub) Create(context.Context, string, domain.ListingInput) (*domain.Listing, error) {
	return stubListing, nil
}
func (listingStub) Get(_ context.Context, id string) (*domain.Listing, error) {
	if id != "known" {
		return nil, domain.ErrNotFound
	}
	return stubListing, nil
}
func (listingStub) List(context.Context, domain.ListingQuery) (*service.ListingPage, error) {
	return stubPage, nil
}
func (listingStub) ListMine(context.Context, string, domain.ListingQuery) (*service.ListingPage, error) {
	return stubPage, nil
}
func (listingStub) Update(context.Context, string, string, domain.ListingInput) (*domain.Listing, error) {
	return stubListing, nil
}
func (listingStub) Patch(context.Context, string, string, domain.ListingPatch) (*domain.Listing, error) {
	return stubListing, nil
}
func (listingStub) Close(context.Context, string, string) (*domain.Listing, error) {
	return stubListing, nil
}
func (listingStub) Delete(context.Context, string, string) error { return nil }

// applicationStub accepts every application.
type applicationStub struct{}

func (applicationStub) Apply(context.Context, string, string, domain.ApplicationInput) (*domain.Application, error) {
	return &domain.Application{ID: "a1"}, nil
}
func (applicationStub) ListMine(context.Context, string, []string) ([]domain.Application, error) {
	return []domain.Application{}, nil
}
func (applicationStub) ListForListing(_ context.Context, _, id string, _ []string) ([]domain.Application, error) {
	if id != "known" {
		return nil, domain.ErrNotFound
	}
	return []domain.Application{}, nil
}
func (applicationStub) Decide(_ context.Context, _, id, _ string) (*domain.Application, error) {
	if id != "known" {
		return nil, domain.ErrNotFound
	}
	return &domain.Application{ID: id}, nil
}
func (applicationStub) Contact(_ context.Context, _, id string) (*domain.Contact, error) {
	if id != "known" {
		return nil, domain.ErrNotFound
	}
	return &domain.Contact{UserID: "u"}, nil
}
func (applicationStub) Withdraw(_ context.Context, _, id string) (*domain.Application, error) {
	if id != "known" {
		return nil, domain.ErrNotFound
	}
	return &domain.Application{ID: id}, nil
}

// avatarStub knows one avatar, "known".
type avatarStub struct{}

func (avatarStub) Upload(context.Context, string, []byte, *domain.Crop) (string, error) {
	return "new", nil
}
func (avatarStub) Get(_ context.Context, id string) (*domain.Avatar, error) {
	if id != "known" {
		return nil, domain.ErrNotFound
	}
	return &domain.Avatar{ID: id, Image: []byte("jpeg"), ContentType: "image/jpeg"}, nil
}
func (avatarStub) Delete(context.Context, string) error { return nil }

func TestRoutes(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(New(Deps{
		Log:         log,
		CORSOrigins: []string{"http://localhost:5173"},
		DB:          okPinger{},
		Auth:        handler.NewAuth(authStub{}, handler.AuthOptions{}, log),
		Profile:     handler.NewProfile(profileStub{}, log),
		Listings:    handler.NewListing(listingStub{}, log),
		Apps:        handler.NewApplication(applicationStub{}, log),
		Avatars:     handler.NewAvatar(avatarStub{}, log),
		Presence:    handler.NewPresence(presenceStub{}, log),
		Sessions:    sessionStub{},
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

		{http.MethodDelete, "/api/v1/me", "", http.StatusUnauthorized},
		{http.MethodDelete, "/api/v1/me", "good", http.StatusNoContent}, // also before registering
		{http.MethodDelete, "/api/v1/me", "registered", http.StatusNoContent},
		{http.MethodPost, "/api/v1/me", "registered", http.StatusMethodNotAllowed},

		// The profile also needs a finished registration.
		{http.MethodGet, "/api/v1/me/profile", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/me/profile", "good", http.StatusForbidden},
		{http.MethodGet, "/api/v1/me/profile", "registered", http.StatusOK},
		{http.MethodPut, "/api/v1/me/profile", "", http.StatusUnauthorized},
		{http.MethodPut, "/api/v1/me/profile", "good", http.StatusForbidden},
		{http.MethodPut, "/api/v1/me/profile", "registered", http.StatusOK},
		{http.MethodPost, "/api/v1/me/profile", "registered", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/players/nyxie", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/players/nyxie", "good", http.StatusForbidden},
		{http.MethodGet, "/api/v1/players/nyxie", "registered", http.StatusOK},
		{http.MethodGet, "/api/v1/players/someone", "registered", http.StatusNotFound},
		{http.MethodGet, "/api/v1/players/", "registered", http.StatusNotFound},

		// Presence.
		{http.MethodPost, "/api/v1/me/heartbeat", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/me/heartbeat", "good", http.StatusForbidden},
		{http.MethodPost, "/api/v1/me/heartbeat", "registered", http.StatusBadRequest}, // {} has no idle
		{http.MethodGet, "/api/v1/me/heartbeat", "registered", http.StatusMethodNotAllowed},
		{http.MethodPut, "/api/v1/me/status", "", http.StatusUnauthorized},
		{http.MethodPut, "/api/v1/me/status", "good", http.StatusForbidden},
		{http.MethodPut, "/api/v1/me/status", "registered", http.StatusOK},
		{http.MethodGet, "/api/v1/me/status", "registered", http.StatusMethodNotAllowed},

		// Avatars: the image itself needs no token.
		{http.MethodPut, "/api/v1/me/avatar", "", http.StatusUnauthorized},
		{http.MethodPut, "/api/v1/me/avatar", "good", http.StatusForbidden},
		{http.MethodPut, "/api/v1/me/avatar", "registered", http.StatusBadRequest}, // {} is not a form
		{http.MethodDelete, "/api/v1/me/avatar", "", http.StatusUnauthorized},
		{http.MethodDelete, "/api/v1/me/avatar", "registered", http.StatusNoContent},
		{http.MethodPost, "/api/v1/me/avatar", "registered", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/avatars/known", "", http.StatusOK},
		{http.MethodGet, "/api/v1/avatars/other", "", http.StatusNotFound},
		{http.MethodPut, "/api/v1/avatars/known", "registered", http.StatusMethodNotAllowed},

		// Listings.
		{http.MethodGet, "/api/v1/listings", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/listings", "good", http.StatusForbidden},
		{http.MethodGet, "/api/v1/listings", "registered", http.StatusOK},
		{http.MethodPost, "/api/v1/listings", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/listings", "registered", http.StatusCreated},
		{http.MethodGet, "/api/v1/listings/known", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/listings/known", "registered", http.StatusOK},
		{http.MethodGet, "/api/v1/listings/other", "registered", http.StatusNotFound},
		{http.MethodPut, "/api/v1/listings/known", "", http.StatusUnauthorized},
		{http.MethodPut, "/api/v1/listings/known", "registered", http.StatusOK},
		{http.MethodDelete, "/api/v1/listings/known", "", http.StatusUnauthorized},
		{http.MethodDelete, "/api/v1/listings/known", "registered", http.StatusNoContent},
		{http.MethodPost, "/api/v1/listings/known/close", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/listings/known/close", "registered", http.StatusOK},
		{http.MethodGet, "/api/v1/listings/known/close", "registered", http.StatusMethodNotAllowed},
		{http.MethodPatch, "/api/v1/listings/known", "", http.StatusUnauthorized},
		{http.MethodPatch, "/api/v1/listings/known", "registered", http.StatusOK},
		{http.MethodPatch, "/api/v1/listings/known/close", "registered", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/v1/listings/known/applications", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/listings/known/applications", "good", http.StatusForbidden},
		{http.MethodPost, "/api/v1/listings/known/applications", "registered", http.StatusCreated},
		{http.MethodGet, "/api/v1/listings/known/applications", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/listings/known/applications", "good", http.StatusForbidden},
		{http.MethodGet, "/api/v1/listings/known/applications", "registered", http.StatusOK},
		{http.MethodGet, "/api/v1/listings/other/applications", "registered", http.StatusNotFound},
		{http.MethodPut, "/api/v1/listings/known/applications", "registered", http.StatusMethodNotAllowed},
		{http.MethodPatch, "/api/v1/applications/known/decision", "", http.StatusUnauthorized},
		{http.MethodPatch, "/api/v1/applications/known/decision", "good", http.StatusForbidden},
		{http.MethodPatch, "/api/v1/applications/known/decision", "registered", http.StatusOK},
		{http.MethodPatch, "/api/v1/applications/other/decision", "registered", http.StatusNotFound},
		{http.MethodPost, "/api/v1/applications/known/decision", "registered", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/applications/known/contact", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/applications/known/contact", "good", http.StatusForbidden},
		{http.MethodGet, "/api/v1/applications/known/contact", "registered", http.StatusOK},
		{http.MethodGet, "/api/v1/applications/other/contact", "registered", http.StatusNotFound},
		{http.MethodPost, "/api/v1/applications/known/contact", "registered", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/me/applications", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/me/applications", "good", http.StatusForbidden},
		{http.MethodGet, "/api/v1/me/applications", "registered", http.StatusOK},
		{http.MethodPost, "/api/v1/me/applications", "registered", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/v1/applications/known/withdraw", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/applications/known/withdraw", "good", http.StatusForbidden},
		{http.MethodPost, "/api/v1/applications/known/withdraw", "registered", http.StatusOK},
		{http.MethodPost, "/api/v1/applications/other/withdraw", "registered", http.StatusNotFound},
		{http.MethodGet, "/api/v1/applications/known/withdraw", "registered", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/me/listings", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/me/listings", "good", http.StatusForbidden},
		{http.MethodGet, "/api/v1/me/listings", "registered", http.StatusOK},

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

// After signing out or deleting the account, an access token that hasn't
// expired yet opens nothing.
func TestRoutesEndedSession(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := New(Deps{
		Log:      log,
		DB:       okPinger{},
		Auth:     handler.NewAuth(authStub{}, handler.AuthOptions{}, log),
		Profile:  handler.NewProfile(profileStub{}, log),
		Listings: handler.NewListing(listingStub{}, log),
		Apps:     handler.NewApplication(applicationStub{}, log),
		Avatars:  handler.NewAvatar(avatarStub{}, log),
		Presence: handler.NewPresence(presenceStub{}, log),
		Tokens:   tokens{},
		Sessions: sessionStub{ended: true},
	})

	for _, route := range []string{
		"POST /auth/register", "GET /me", "DELETE /me", "GET /me/profile", "PUT /me/profile", "GET /players/nyxie",
		"POST /me/heartbeat", "PUT /me/status", "PUT /me/avatar", "DELETE /me/avatar", "GET /listings", "POST /listings",
		"GET /listings/known", "PUT /listings/known", "PATCH /listings/known", "DELETE /listings/known", "POST /listings/known/close", "GET /me/listings",
		"POST /listings/known/applications", "POST /applications/known/withdraw",
		"GET /listings/known/applications", "GET /me/applications",
		"PATCH /applications/known/decision", "GET /applications/known/contact",
	} {
		method, path, _ := strings.Cut(route, " ")
		r := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(`{}`))
		r.Header.Set("Authorization", "Bearer registered")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "invalid_token") {
			t.Errorf("%s = %d %s, want 401 invalid_token", route, w.Code, w.Body)
		}
	}
}
