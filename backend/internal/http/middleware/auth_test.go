package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
	"github.com/clt-coding/TeamON/backend/internal/pkg/jwt"
)

type fakeParser struct {
	claims *jwt.Claims
	err    error
	got    string
}

func (f *fakeParser) Parse(token string) (*jwt.Claims, error) {
	f.got = token
	return f.claims, f.err
}

type fakeSessions struct {
	active            bool
	err               error
	calls             int
	sessionID, userID string
}

func (f *fakeSessions) IsActive(_ context.Context, sessionID, userID string) (bool, error) {
	f.calls++
	f.sessionID, f.userID = sessionID, userID
	return f.active, f.err
}

func errorCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body httpx.ErrorBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q: %v", w.Body.String(), err)
	}
	return body.Code
}

func TestAuthenticate(t *testing.T) {
	parser := &fakeParser{claims: &jwt.Claims{
		SessionID:            "session-1",
		RegistrationComplete: true,
		RegisteredClaims:     gojwt.RegisteredClaims{Subject: "user-1"},
	}}
	var got httpx.Auth
	var ok bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = httpx.AuthFrom(r.Context())
		w.WriteHeader(http.StatusTeapot)
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer the-token")
	w := httptest.NewRecorder()
	sessions := &fakeSessions{active: true}
	Authenticate(parser, sessions, slog.New(slog.DiscardHandler))(next).ServeHTTP(w, r)

	if w.Code != http.StatusTeapot || parser.got != "the-token" {
		t.Fatalf("status = %d, parsed %q", w.Code, parser.got)
	}
	if sessions.sessionID != "session-1" || sessions.userID != "user-1" {
		t.Errorf("checked session %q of %q", sessions.sessionID, sessions.userID)
	}
	want := httpx.Auth{UserID: "user-1", SessionID: "session-1", RegistrationComplete: true}
	if !ok || got != want {
		t.Errorf("context auth = %+v (%v), want %+v", got, ok, want)
	}
}

func TestAuthenticateRejects(t *testing.T) {
	tests := []struct {
		name, header, code string
		parseErr           error
	}{
		{"no header", "", "unauthorized", nil},
		{"not bearer", "Basic abc", "unauthorized", nil},
		{"empty bearer", "Bearer ", "unauthorized", nil},
		{"invalid token", "Bearer bad", "invalid_token", jwt.ErrInvalidToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				r.Header.Set("Authorization", tt.header)
			}
			w := httptest.NewRecorder()
			sessions := &fakeSessions{active: true}
			Authenticate(&fakeParser{err: tt.parseErr}, sessions, slog.New(slog.DiscardHandler))(next).ServeHTTP(w, r)

			if called || sessions.calls != 0 || w.Code != http.StatusUnauthorized || errorCode(t, w) != tt.code {
				t.Errorf("called=%v status=%d body=%s", called, w.Code, w.Body)
			}
		})
	}
}

// A valid access token of a session that has ended: signed out, or its
// account deleted.
func TestAuthenticateChecksTheSession(t *testing.T) {
	tests := []struct {
		name     string
		sessions *fakeSessions
		status   int
		code     string
	}{
		{"session ended", &fakeSessions{active: false}, http.StatusUnauthorized, "invalid_token"},
		{"database error", &fakeSessions{active: true, err: errors.New("db down")}, http.StatusInternalServerError, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
			parser := &fakeParser{claims: &jwt.Claims{SessionID: "s", RegisteredClaims: gojwt.RegisteredClaims{Subject: "u"}}}
			var logs bytes.Buffer
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("Authorization", "Bearer token")
			w := httptest.NewRecorder()
			Authenticate(parser, tt.sessions, slog.New(slog.NewTextHandler(&logs, nil)))(next).ServeHTTP(w, r)

			if called || w.Code != tt.status || errorCode(t, w) != tt.code {
				t.Errorf("called=%v status=%d body=%s", called, w.Code, w.Body)
			}
			if tt.sessions.err != nil && (!strings.Contains(logs.String(), "db down") || strings.Contains(w.Body.String(), "db down")) {
				t.Errorf("the error must be logged, not returned: logs %q, body %s", logs.String(), w.Body)
			}
		})
	}
}

func TestRequireRegistration(t *testing.T) {
	tests := []struct {
		name       string
		auth       *httpx.Auth
		wantStatus int
		wantCode   string
	}{
		{"registered", &httpx.Auth{UserID: "u", RegistrationComplete: true}, http.StatusTeapot, ""},
		{"not registered", &httpx.Auth{UserID: "u"}, http.StatusForbidden, "registration_incomplete"},
		{"not signed in", nil, http.StatusUnauthorized, "unauthorized"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.auth != nil {
				r = r.WithContext(httpx.WithAuth(r.Context(), *tt.auth))
			}
			w := httptest.NewRecorder()
			RequireRegistration(next).ServeHTTP(w, r)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantCode != "" && errorCode(t, w) != tt.wantCode {
				t.Errorf("code = %s, want %s", errorCode(t, w), tt.wantCode)
			}
		})
	}
}
