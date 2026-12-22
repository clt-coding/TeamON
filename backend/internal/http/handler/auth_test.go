package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
	"github.com/clt-coding/TeamON/backend/internal/service"
)

// fakeAuth records the inputs and returns the configured results.
type fakeAuth struct {
	err    error
	result *service.AuthResult
	user   *domain.User

	start    service.StartEmailInput
	verify   service.VerifyEmailInput
	login    service.LoginInput
	register service.RegisterInput
	token    string
	meID     string
	deleted  string
}

func (f *fakeAuth) StartEmailAuth(_ context.Context, in service.StartEmailInput) error {
	f.start = in
	return f.err
}

func (f *fakeAuth) VerifyEmailCode(_ context.Context, in service.VerifyEmailInput) (*service.AuthResult, error) {
	f.verify = in
	return f.result, f.err
}

func (f *fakeAuth) LoginWithPassword(_ context.Context, in service.LoginInput) (*service.AuthResult, error) {
	f.login = in
	return f.result, f.err
}

func (f *fakeAuth) CompleteRegistration(_ context.Context, in service.RegisterInput) (*service.AuthResult, error) {
	f.register = in
	return f.result, f.err
}

func (f *fakeAuth) Refresh(_ context.Context, token string) (*service.AuthResult, error) {
	f.token = token
	return f.result, f.err
}

func (f *fakeAuth) Logout(_ context.Context, token string) error {
	f.token = token
	return f.err
}

func (f *fakeAuth) Me(_ context.Context, id string) (*domain.User, error) {
	f.meID = id
	return f.user, f.err
}

func (f *fakeAuth) DeleteAccount(_ context.Context, id string) error {
	f.deleted = id
	return f.err
}

var (
	created  = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	username = "Nyxie"
	testUser = &domain.User{ID: "user-1", Email: "nyxie@example.com", Username: &username, Role: domain.RolePlayer,
		EmailVerifiedAt: &created, RegistrationCompletedAt: &created, CreatedAt: created}
	newUser = &domain.User{ID: "user-2", Email: "new@example.com", Role: domain.RolePlayer, EmailVerifiedAt: &created, CreatedAt: created}
)

func testResult(u *domain.User) *service.AuthResult {
	return &service.AuthResult{
		User:                  u,
		AccessToken:           "access",
		AccessTokenExpiresAt:  created.Add(15 * time.Minute),
		RefreshToken:          "refresh",
		RefreshTokenExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}
}

func newHandler(svc AuthService, opts AuthOptions) (*Auth, *bytes.Buffer) {
	var logs bytes.Buffer
	return NewAuth(svc, opts, slog.New(slog.NewTextHandler(&logs, nil))), &logs
}

func do(h http.HandlerFunc, method, body string, mutate ...func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/", strings.NewReader(body))
	r.RemoteAddr = "198.51.100.4:51234"
	r.Header.Set("User-Agent", "test-agent")
	for _, m := range mutate {
		m(r)
	}
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

func signedIn(a httpx.Auth) func(*http.Request) {
	return func(r *http.Request) { *r = *r.WithContext(httpx.WithAuth(r.Context(), a)) }
}

func withCookie(value string) func(*http.Request) {
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: RefreshCookieName, Value: value}) }
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("response %q is not JSON: %v", w.Body.String(), err)
	}
	return v
}

func refreshCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == RefreshCookieName {
			return c
		}
	}
	t.Fatal("no refresh cookie set")
	return nil
}

// --- endpoints -------------------------------------------------------------------

func TestStartEmail(t *testing.T) {
	svc := &fakeAuth{}
	h, _ := newHandler(svc, AuthOptions{})

	w := do(h.StartEmail, http.MethodPost, `{"email":"nyxie@example.com","language":"en"}`)

	if w.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body %s", w.Code, w.Body)
	}
	if got := decode[map[string]string](t, w); got["status"] != "code_sent" {
		t.Errorf("body = %v", got)
	}
	want := service.StartEmailInput{Email: "nyxie@example.com", Language: "en",
		Client: service.ClientInfo{IP: "198.51.100.4", UserAgent: "test-agent"}}
	if svc.start != want {
		t.Errorf("service got %+v, want %+v", svc.start, want)
	}
}

func TestVerifyEmail(t *testing.T) {
	svc := &fakeAuth{result: testResult(newUser)}
	h, _ := newHandler(svc, AuthOptions{SecureCookies: true})

	w := do(h.VerifyEmail, http.MethodPost, `{"email":"new@example.com","code":"123456"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", w.Code, w.Body)
	}
	if svc.verify.Email != "new@example.com" || svc.verify.Code != "123456" || svc.verify.Client.IP != "198.51.100.4" {
		t.Errorf("service got %+v", svc.verify)
	}

	body := decode[map[string]any](t, w)
	if body["accessToken"] != "access" {
		t.Errorf("accessToken = %v", body["accessToken"])
	}
	if _, leaked := body["refreshToken"]; leaked || strings.Contains(w.Body.String(), `"refresh"`) {
		t.Error("the refresh token must only be in the httpOnly cookie, not the body")
	}
	user := body["user"].(map[string]any)
	if user["registrationComplete"] != false || user["username"] != nil || user["emailVerified"] != true {
		t.Errorf("user = %v, want an unregistered user with a verified email", user)
	}

	c := refreshCookie(t, w)
	if c.Value != "refresh" || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/api/v1/auth" || c.MaxAge <= 0 {
		t.Errorf("cookie = %+v", c)
	}
}

func TestRegister(t *testing.T) {
	svc := &fakeAuth{result: &service.AuthResult{User: testUser, AccessToken: "access-2", AccessTokenExpiresAt: created}}
	h, _ := newHandler(svc, AuthOptions{})

	w := do(h.Register, http.MethodPost, `{"username":"Nyxie","password":"correct horse","passwordConfirm":"correct horse"}`,
		signedIn(httpx.Auth{UserID: "user-1", SessionID: "session-1"}))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", w.Code, w.Body)
	}
	want := service.RegisterInput{UserID: "user-1", SessionID: "session-1", Username: "Nyxie", Password: "correct horse", PasswordConfirm: "correct horse"}
	if svc.register != want {
		t.Errorf("service got %+v", svc.register)
	}
	body := decode[map[string]any](t, w)
	if body["accessToken"] != "access-2" || body["user"].(map[string]any)["registrationComplete"] != true {
		t.Errorf("body = %v", body)
	}
	if len(w.Result().Cookies()) != 0 {
		t.Error("register must not change the refresh cookie")
	}
}

func TestRegisterBirthDate(t *testing.T) {
	body := `{"username":"Nyxie","password":"correct horse","passwordConfirm":"correct horse","birthDate":"2005-03-14"}`
	auth := signedIn(httpx.Auth{UserID: "user-1", SessionID: "session-1"})

	svc := &fakeAuth{result: testResult(testUser)}
	h, _ := newHandler(svc, AuthOptions{})
	if w := do(h.Register, http.MethodPost, body, auth); w.Code != http.StatusOK || svc.register.BirthDate == nil || *svc.register.BirthDate != "2005-03-14" {
		t.Errorf("status = %d, birth date %v", w.Code, svc.register.BirthDate)
	}

	h, _ = newHandler(&fakeAuth{err: &domain.FieldError{Field: "birthDate", Message: "too young"}}, AuthOptions{})
	w := do(h.Register, http.MethodPost, body, auth)
	if got := decode[httpx.ErrorBody](t, w); w.Code != http.StatusBadRequest || got.Code != "invalid_field" || got.Field != "birthDate" || got.Error != "too young" {
		t.Errorf("invalid birth date: status = %d, body %s", w.Code, w.Body)
	}
}

func TestRefresh(t *testing.T) {
	svc := &fakeAuth{result: testResult(testUser)}
	h, _ := newHandler(svc, AuthOptions{})

	w := do(h.Refresh, http.MethodPost, "", withCookie("old-refresh"))

	if w.Code != http.StatusOK || svc.token != "old-refresh" {
		t.Fatalf("status = %d, token %q", w.Code, svc.token)
	}
	if c := refreshCookie(t, w); c.Value != "refresh" || c.Secure {
		t.Errorf("cookie = %+v, want the rotated token (not Secure in development)", c)
	}
}

func TestRefreshInvalidSessionClearsCookie(t *testing.T) {
	svc := &fakeAuth{err: domain.ErrInvalidSession}
	h, _ := newHandler(svc, AuthOptions{})

	w := do(h.Refresh, http.MethodPost, "") // no cookie at all

	if w.Code != http.StatusUnauthorized || decode[httpx.ErrorBody](t, w).Code != "invalid_session" {
		t.Fatalf("status = %d, body %s", w.Code, w.Body)
	}
	if svc.token != "" {
		t.Errorf("token = %q, want empty without a cookie", svc.token)
	}
	if c := refreshCookie(t, w); c.MaxAge >= 0 || c.Value != "" {
		t.Errorf("cookie = %+v, want it deleted", c)
	}
}

func TestRefreshOtherErrorKeepsCookie(t *testing.T) {
	h, _ := newHandler(&fakeAuth{err: errors.New("db down")}, AuthOptions{})
	w := do(h.Refresh, http.MethodPost, "", withCookie("x"))
	if w.Code != http.StatusInternalServerError || len(w.Result().Cookies()) != 0 {
		t.Errorf("status = %d, cookies %v; a server error must not sign the user out", w.Code, w.Result().Cookies())
	}
}

func TestLogout(t *testing.T) {
	svc := &fakeAuth{}
	h, _ := newHandler(svc, AuthOptions{})

	w := do(h.Logout, http.MethodPost, "", withCookie("refresh-1"))

	if w.Code != http.StatusNoContent || svc.token != "refresh-1" {
		t.Fatalf("status = %d, token %q", w.Code, svc.token)
	}
	if c := refreshCookie(t, w); c.MaxAge >= 0 {
		t.Errorf("cookie = %+v, want it deleted", c)
	}

	svc.err = errors.New("db down")
	if w := do(h.Logout, http.MethodPost, "", withCookie("refresh-1")); w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
}

func TestMe(t *testing.T) {
	svc := &fakeAuth{user: testUser}
	h, _ := newHandler(svc, AuthOptions{})

	w := do(h.Me, http.MethodGet, "", signedIn(httpx.Auth{UserID: "user-1"}))

	if w.Code != http.StatusOK || svc.meID != "user-1" {
		t.Fatalf("status = %d, id %q", w.Code, svc.meID)
	}
	user := decode[map[string]map[string]any](t, w)["user"]
	want := map[string]any{
		"id": "user-1", "email": "nyxie@example.com", "username": "Nyxie", "role": "PLAYER",
		"emailVerified": true, "registrationComplete": true, "createdAt": "2026-11-29T12:00:00Z",
	}
	for k, v := range want {
		if user[k] != v {
			t.Errorf("user[%q] = %v, want %v", k, user[k], v)
		}
	}
	if len(user) != len(want) {
		t.Errorf("user has extra fields: %v", user)
	}
}

func TestDeleteMe(t *testing.T) {
	svc := &fakeAuth{}
	h, _ := newHandler(svc, AuthOptions{SecureCookies: true})
	me := signedIn(httpx.Auth{UserID: "user-1"}) // an unfinished sign-up can be deleted too

	w := do(h.DeleteMe, http.MethodDelete, "", me)

	if w.Code != http.StatusNoContent || w.Body.Len() != 0 || svc.deleted != "user-1" {
		t.Fatalf("status = %d, body %s, deleted %q", w.Code, w.Body, svc.deleted)
	}
	if c := refreshCookie(t, w); c.MaxAge >= 0 || c.Value != "" || c.Path != refreshCookiePath {
		t.Errorf("cookie = %+v, want it deleted", c)
	}

	svc.err = errors.New("db down")
	w = do(h.DeleteMe, http.MethodDelete, "", me)
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "db down") {
		t.Errorf("status = %d, body %s; want a generic 500", w.Code, w.Body)
	}
	if len(w.Result().Cookies()) != 0 {
		t.Error("nothing was deleted, so the user must stay signed in")
	}
}

func TestSignedInEndpointsWithoutAuth(t *testing.T) {
	h, _ := newHandler(&fakeAuth{}, AuthOptions{})
	for name, fn := range map[string]http.HandlerFunc{"register": h.Register, "me": h.Me, "delete me": h.DeleteMe} {
		w := do(fn, http.MethodPost, `{}`)
		if w.Code != http.StatusUnauthorized || decode[httpx.ErrorBody](t, w).Code != "unauthorized" {
			t.Errorf("%s: status = %d, body %s", name, w.Code, w.Body)
		}
	}
}

func TestErrorsWhenServiceFails(t *testing.T) {
	h, _ := newHandler(&fakeAuth{err: domain.ErrNotFound}, AuthOptions{})
	auth := signedIn(httpx.Auth{UserID: "user-1"})

	cases := map[string]*httptest.ResponseRecorder{
		"start":    do(h.StartEmail, http.MethodPost, `{"email":"x"}`),
		"verify":   do(h.VerifyEmail, http.MethodPost, `{"email":"x","code":"1"}`),
		"login":    do(h.Login, http.MethodPost, `{"email":"x","password":"y"}`),
		"register": do(h.Register, http.MethodPost, `{}`, auth),
		"me":       do(h.Me, http.MethodGet, "", auth),
	}
	for name, w := range cases {
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want the service error mapped to 404", name, w.Code)
		}
	}
}

func TestInvalidJSON(t *testing.T) {
	h, _ := newHandler(&fakeAuth{}, AuthOptions{})
	auth := signedIn(httpx.Auth{UserID: "user-1"})
	bodies := []string{"", "{", "[]", `{"email": 5, "username": 5}`, `{"email":"` + strings.Repeat("a", maxBodyBytes) + `"}`}

	for _, body := range bodies {
		for name, fn := range map[string]http.HandlerFunc{"start": h.StartEmail, "verify": h.VerifyEmail, "login": h.Login, "register": h.Register} {
			w := do(fn, http.MethodPost, body, auth)
			if w.Code != http.StatusBadRequest || decode[httpx.ErrorBody](t, w).Code != "invalid_json" {
				t.Errorf("%s with body %.20q: status = %d", name, body, w.Code)
			}
		}
	}
}

// --- error mapping -----------------------------------------------------------------

func TestWriteErrorMapping(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrInvalidEmail, 400, "invalid_email"},
		{domain.ErrInvalidUsername, 400, "invalid_username"},
		{domain.ErrWeakPassword, 400, "weak_password"},
		{domain.ErrPasswordMismatch, 400, "password_mismatch"},
		{domain.ErrInvalidCode, 400, "invalid_code"},
		{domain.ErrTooManyAttempts, 429, "too_many_attempts"},
		{domain.ErrRateLimited, 429, "rate_limited"},
		{domain.ErrEmailNotSent, 503, "email_not_sent"},
		{domain.ErrUsernameTaken, 409, "username_taken"},
		{domain.ErrRegistrationComplete, 409, "registration_complete"},
		{domain.ErrInvalidSession, 401, "invalid_session"},
		{domain.ErrNotFound, 404, "not_found"},
		{domain.ErrInvalidCredentials, 401, "invalid_credentials"},
		{domain.ErrAccountLocked, 429, "account_locked"},
		{errors.Join(errors.New("context"), domain.ErrRateLimited), 429, "rate_limited"}, // wrapped
	}
	for _, tt := range tests {
		h, _ := newHandler(&fakeAuth{err: tt.err}, AuthOptions{})
		w := do(h.StartEmail, http.MethodPost, `{}`)
		body := decode[httpx.ErrorBody](t, w)
		if w.Code != tt.status || body.Code != tt.code || body.Error == "" {
			t.Errorf("%v: status=%d body=%+v, want %d %s", tt.err, w.Code, body, tt.status, tt.code)
		}
	}
}

func TestUnexpectedErrorIsLoggedNotLeaked(t *testing.T) {
	h, logs := newHandler(&fakeAuth{err: errors.New("pq: password authentication failed for secret_user")}, AuthOptions{})

	w := do(h.StartEmail, http.MethodPost, `{}`)

	if w.Code != http.StatusInternalServerError || decode[httpx.ErrorBody](t, w).Code != "internal_error" {
		t.Fatalf("status = %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "secret_user") {
		t.Error("internal error details leaked to the client")
	}
	if !strings.Contains(logs.String(), "secret_user") {
		t.Error("internal error was not logged")
	}
}

// --- client IP ---------------------------------------------------------------------

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		trustProxy bool
		remote     string
		forwarded  string
		want       string
	}{
		{"remote addr", false, "198.51.100.4:5000", "", "198.51.100.4"},
		{"ipv6 remote addr", false, "[2001:db8::1]:5000", "", "2001:db8::1"},
		{"remote addr without port", false, "198.51.100.4", "", "198.51.100.4"},
		{"garbage remote addr", false, "not-an-ip", "", ""},
		{"ignores X-Forwarded-For by default", false, "10.0.0.1:5000", "203.0.113.9", "10.0.0.1"},
		{"trusted proxy: single forwarded IP", true, "10.0.0.1:5000", "203.0.113.9", "203.0.113.9"},
		// The proxy appends the address it saw; anything before it came from the client.
		{"trusted proxy: ignores client-supplied hops", true, "10.0.0.1:5000", "1.2.3.4, 5.6.7.8, 203.0.113.9", "203.0.113.9"},
		{"trusted proxy: ipv6", true, "10.0.0.1:5000", "1.2.3.4, 2001:db8::7", "2001:db8::7"},
		{"trusted proxy: last header line wins", true, "10.0.0.1:5000", "1.2.3.4\n203.0.113.9", "203.0.113.9"},
		{"trusted proxy: bad header falls back", true, "10.0.0.1:5000", "junk", "10.0.0.1"},
		{"trusted proxy: forged last hop falls back", true, "10.0.0.1:5000", "203.0.113.9, junk", "10.0.0.1"},
		{"trusted proxy: no header", true, "10.0.0.1:5000", "", "10.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _ := newHandler(&fakeAuth{}, AuthOptions{TrustProxy: tt.trustProxy})
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tt.remote
			for line := range strings.SplitSeq(tt.forwarded, "\n") {
				if line != "" {
					r.Header.Add("X-Forwarded-For", line)
				}
			}
			if got := h.clientIP(r); got != tt.want {
				t.Errorf("clientIP() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRefreshCookieSameSiteNone(t *testing.T) {
	// Frontend and API on different sites: the cookie must be SameSite=None
	// (and Secure), or the browser won't send it to /auth/refresh.
	h, _ := newHandler(&fakeAuth{result: testResult(newUser)}, AuthOptions{SecureCookies: true, SameSite: http.SameSiteNoneMode})

	w := do(h.VerifyEmail, http.MethodPost, `{"email":"new@example.com","code":"123456"}`)
	if c := refreshCookie(t, w); c.SameSite != http.SameSiteNoneMode || !c.Secure {
		t.Errorf("cookie = %+v, want SameSite=None; Secure", c)
	}

	w = do(h.Logout, http.MethodPost, "", withCookie("x"))
	if c := refreshCookie(t, w); c.SameSite != http.SameSiteNoneMode || c.MaxAge >= 0 {
		t.Errorf("clearing cookie = %+v, want the same SameSite so the browser replaces it", c)
	}
}

func TestLogin(t *testing.T) {
	svc := &fakeAuth{result: testResult(testUser)}
	h, _ := newHandler(svc, AuthOptions{SecureCookies: true})

	w := do(h.Login, http.MethodPost, `{"email":"nyxie@example.com","password":"correct horse"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", w.Code, w.Body)
	}
	want := service.LoginInput{Email: "nyxie@example.com", Password: "correct horse",
		Client: service.ClientInfo{IP: "198.51.100.4", UserAgent: "test-agent"}}
	if svc.login != want {
		t.Errorf("service got %+v, want %+v", svc.login, want)
	}
	body := decode[map[string]any](t, w)
	if body["accessToken"] != "access" || body["user"].(map[string]any)["registrationComplete"] != true {
		t.Errorf("body = %v", body)
	}
	if strings.Contains(w.Body.String(), "correct horse") {
		t.Error("the password must never be echoed back")
	}
	if c := refreshCookie(t, w); c.Value != "refresh" || !c.HttpOnly || !c.Secure {
		t.Errorf("cookie = %+v", c)
	}
}

func TestEmailNotSentIsLoggedWithTheCause(t *testing.T) {
	cause := fmt.Errorf("%w: resend: status 422: invalid to field", domain.ErrEmailNotSent)
	h, logs := newHandler(&fakeAuth{err: cause}, AuthOptions{})

	w := do(h.StartEmail, http.MethodPost, `{"email":"a@b.co"}`)

	body := decode[httpx.ErrorBody](t, w)
	if w.Code != http.StatusServiceUnavailable || body.Code != "email_not_sent" {
		t.Fatalf("status = %d, body = %+v", w.Code, body)
	}
	if strings.Contains(w.Body.String(), "resend") {
		t.Error("the provider's answer must not reach the client")
	}
	if !strings.Contains(logs.String(), "invalid to field") {
		t.Errorf("log %q should contain the provider's answer", logs.String())
	}
}
