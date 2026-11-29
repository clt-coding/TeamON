package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
	Authenticate(parser)(next).ServeHTTP(w, r)

	if w.Code != http.StatusTeapot || parser.got != "the-token" {
		t.Fatalf("status = %d, parsed %q", w.Code, parser.got)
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
			Authenticate(&fakeParser{err: tt.parseErr})(next).ServeHTTP(w, r)

			if called || w.Code != http.StatusUnauthorized || errorCode(t, w) != tt.code {
				t.Errorf("called=%v status=%d body=%s", called, w.Code, w.Body)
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
