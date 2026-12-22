package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/pkg/hasher"
)

var testNow = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

type testEnv struct {
	svc      *AuthService
	users    *fakeUsers
	otps     *fakeOTPs
	sessions *fakeSessions
	tokens   *fakeTokens
	mail     *fakeMailer
	codes    *hasher.CodeHasher
}

func newTestEnv() *testEnv {
	e := &testEnv{
		users:    &fakeUsers{user: &domain.User{ID: "user-1", Email: "nyxie@example.com", Role: domain.RolePlayer}},
		otps:     &fakeOTPs{},
		sessions: &fakeSessions{},
		tokens:   &fakeTokens{expiry: testNow.Add(15 * time.Minute)},
		mail:     &fakeMailer{},
		codes:    hasher.NewCodeHasher("otp-secret-otp-secret-otp-secret-1234"),
	}
	e.svc = NewAuthService(AuthDeps{
		Users:     e.users,
		OTPs:      e.otps,
		Sessions:  e.sessions,
		Tokens:    e.tokens,
		Passwords: fakePasswords{},
		Codes:     e.codes,
		Mailer:    e.mail,
		Config:    DefaultAuthConfig(30 * 24 * time.Hour),
	})
	e.svc.now = func() time.Time { return testNow }
	return e
}

var codeInEmail = regexp.MustCompile(`\b[0-9]{6}\b`)

// startAndGetCode runs StartEmailAuth and returns the code from the email.
func (e *testEnv) startAndGetCode(t *testing.T, email string) string {
	t.Helper()
	if err := e.svc.StartEmailAuth(context.Background(), StartEmailInput{Email: email}); err != nil {
		t.Fatalf("StartEmailAuth() error = %v", err)
	}
	code := codeInEmail.FindString(e.mail.sent[len(e.mail.sent)-1].Text)
	if code == "" {
		t.Fatal("no code in the email")
	}
	return code
}

// --- StartEmailAuth --------------------------------------------------------------

func TestStartEmailAuth(t *testing.T) {
	e := newTestEnv()
	err := e.svc.StartEmailAuth(context.Background(), StartEmailInput{
		Email:  "  Nyxie@Example.com ",
		Client: ClientInfo{IP: "203.0.113.7"},
	})
	if err != nil {
		t.Fatalf("StartEmailAuth() error = %v", err)
	}

	if len(e.otps.created) != 1 || len(e.mail.sent) != 1 {
		t.Fatalf("created %d codes, sent %d emails; want 1 and 1", len(e.otps.created), len(e.mail.sent))
	}
	otp, mail := e.otps.created[0], e.mail.sent[0]

	if otp.Email != "nyxie@example.com" || mail.To != "nyxie@example.com" {
		t.Errorf("email not normalized: otp=%q mail=%q", otp.Email, mail.To)
	}
	if otp.Purpose != domain.OTPPurposeAuth || otp.IPAddress != "203.0.113.7" {
		t.Errorf("otp = %+v", otp)
	}
	if !otp.ExpiresAt.Equal(testNow.Add(10 * time.Minute)) {
		t.Errorf("ExpiresAt = %v, want now + 10m", otp.ExpiresAt)
	}

	code := codeInEmail.FindString(mail.Text)
	if !e.codes.Equal(otp.CodeHash, "nyxie@example.com", "AUTH", code) {
		t.Error("stored hash doesn't match the code in the email")
	}
	if strings.Contains(otp.CodeHash, code) {
		t.Error("the plain code is stored")
	}
	if !strings.HasPrefix(mail.Subject, "Twój kod TeamON") || !strings.Contains(mail.HTML, code) {
		t.Errorf("default email should be Polish with the code: %q", mail.Subject)
	}
}

func TestStartEmailAuthEnglish(t *testing.T) {
	e := newTestEnv()
	if err := e.svc.StartEmailAuth(context.Background(), StartEmailInput{Email: "nyxie@example.com", Language: "en"}); err != nil {
		t.Fatal(err)
	}
	m := e.mail.sent[0]
	if !strings.HasPrefix(m.Subject, "Your TeamON code") || !strings.Contains(m.Text, "expires in 10 minutes") {
		t.Errorf("English email: subject=%q text=%q", m.Subject, m.Text)
	}
}

func TestStartEmailAuthRateLimits(t *testing.T) {
	tests := []struct {
		name       string
		countSince func(cooldown bool) (int, error)
		ipCount    int
	}{
		{"code sent in the last minute", func(cooldown bool) (int, error) {
			if cooldown {
				return 1, nil
			}
			return 0, nil
		}, 0},
		{"5 codes in the last hour", func(cooldown bool) (int, error) {
			if cooldown {
				return 0, nil
			}
			return 5, nil
		}, 0},
		{"20 codes from this IP in the last hour", nil, 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv()
			e.otps.countSince = tt.countSince
			e.otps.ipCount = tt.ipCount

			err := e.svc.StartEmailAuth(context.Background(), StartEmailInput{Email: "nyxie@example.com", Client: ClientInfo{IP: "203.0.113.7"}})
			if !errors.Is(err, domain.ErrRateLimited) {
				t.Errorf("error = %v, want ErrRateLimited", err)
			}
			if len(e.mail.sent) != 0 {
				t.Error("an email was sent despite the rate limit")
			}
		})
	}
}

func TestStartEmailAuthWithoutIPSkipsIPLimit(t *testing.T) {
	e := newTestEnv()
	e.otps.ipCount = 1000
	if err := e.svc.StartEmailAuth(context.Background(), StartEmailInput{Email: "nyxie@example.com"}); err != nil {
		t.Fatalf("error = %v", err)
	}
	if e.otps.ipCalls != 0 {
		t.Error("IP limit checked without an IP")
	}
}

func TestStartEmailAuthErrors(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(e *testEnv)
		email   string
		wantErr error
		wantMsg string
	}{
		{name: "invalid email", email: "not-an-email", wantErr: domain.ErrInvalidEmail},
		{name: "cooldown count fails", setup: func(e *testEnv) {
			e.otps.countSince = func(bool) (int, error) { return 0, errBoom }
		}, wantErr: errBoom},
		{name: "hourly count fails", setup: func(e *testEnv) {
			e.otps.countSince = func(cooldown bool) (int, error) {
				if cooldown {
					return 0, nil
				}
				return 0, errBoom
			}
		}, wantErr: errBoom},
		{name: "IP count fails", setup: func(e *testEnv) { e.otps.ipErr = errBoom }, wantErr: errBoom},
		{name: "no randomness", setup: func(e *testEnv) { e.svc.random = failingReader{} }, wantErr: errBoom},
		{name: "store fails", setup: func(e *testEnv) { e.otps.createErr = errBoom }, wantErr: errBoom, wantMsg: "store code"},
		{name: "email fails", setup: func(e *testEnv) { e.mail.err = errBoom }, wantErr: domain.ErrEmailNotSent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv()
			if tt.setup != nil {
				tt.setup(e)
			}
			email := tt.email
			if email == "" {
				email = "nyxie@example.com"
			}
			err := e.svc.StartEmailAuth(context.Background(), StartEmailInput{Email: email, Client: ClientInfo{IP: "203.0.113.7"}})
			if !errors.Is(err, tt.wantErr) || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("error = %v, want %v containing %q", err, tt.wantErr, tt.wantMsg)
			}
		})
	}
}

// --- VerifyEmailCode -------------------------------------------------------------

func TestVerifyEmailCodeNewUser(t *testing.T) {
	e := newTestEnv()
	code := e.startAndGetCode(t, "nyxie@example.com")

	longUA := strings.Repeat("ą", 600)
	res, err := e.svc.VerifyEmailCode(context.Background(), VerifyEmailInput{
		Email:  "NYXIE@example.com",
		Code:   " " + code + " ",
		Client: ClientInfo{IP: "203.0.113.7", UserAgent: longUA},
	})
	if err != nil {
		t.Fatalf("VerifyEmailCode() error = %v", err)
	}

	if res.User.RegistrationComplete() {
		t.Error("a brand-new user must not be registration-complete")
	}
	if e.users.upsertedEmail != "nyxie@example.com" || e.users.successID != "user-1" || e.otps.markedID != "otp-1" {
		t.Errorf("upserted=%q success=%q marked=%q", e.users.upsertedEmail, e.users.successID, e.otps.markedID)
	}

	if len(e.sessions.created) != 1 {
		t.Fatalf("created %d sessions, want 1", len(e.sessions.created))
	}
	s := e.sessions.created[0]
	if s.AuthMethod != domain.AuthMethodEmailOTP || s.UserID != "user-1" || s.IPAddress != "203.0.113.7" {
		t.Errorf("session = %+v", s)
	}
	if s.TokenHash != hasher.HashToken(res.RefreshToken) || s.TokenHash == res.RefreshToken {
		t.Error("session must store the hash of the refresh token, not the token")
	}
	if n := len([]rune(s.UserAgent)); n != 512 {
		t.Errorf("user agent has %d runes, want it cut to 512", n)
	}
	if !s.ExpiresAt.Equal(testNow.Add(30*24*time.Hour)) || !res.RefreshTokenExpiresAt.Equal(s.ExpiresAt) {
		t.Errorf("refresh expiry = %v / %v", s.ExpiresAt, res.RefreshTokenExpiresAt)
	}

	if got := e.tokens.issued; len(got) != 1 || got[0] != (issued{"user-1", "session-1", false}) {
		t.Errorf("issued tokens = %+v", got)
	}
	if res.AccessToken != "access-token" || !res.AccessTokenExpiresAt.Equal(e.tokens.expiry) {
		t.Errorf("result = %+v", res)
	}
}

func TestVerifyEmailCodeRegisteredUser(t *testing.T) {
	e := newTestEnv()
	done := testNow
	name := "Nyxie"
	e.users.user.Username, e.users.user.RegistrationCompletedAt = &name, &done
	code := e.startAndGetCode(t, "nyxie@example.com")

	res, err := e.svc.VerifyEmailCode(context.Background(), VerifyEmailInput{Email: "nyxie@example.com", Code: code})
	if err != nil {
		t.Fatal(err)
	}
	if !res.User.RegistrationComplete() || !e.tokens.issued[0].registrationComplete {
		t.Error("a registered user should get a registration-complete token")
	}
}

func TestVerifyEmailCodeRejects(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(e *testEnv)
		email, code string // code "" = the right code
		wantErr     error
		noReserve   bool // the code must be rejected before spending an attempt
	}{
		{name: "invalid email", email: "nope", code: "123456", wantErr: domain.ErrInvalidEmail, noReserve: true},
		{name: "letters", code: "12a456", wantErr: domain.ErrInvalidCode, noReserve: true},
		{name: "too short", code: "12345", wantErr: domain.ErrInvalidCode, noReserve: true},
		{name: "too long", code: "1234567", wantErr: domain.ErrInvalidCode, noReserve: true},
		{name: "wrong code", code: "wrong", wantErr: domain.ErrInvalidCode},
		{name: "no usable code", setup: func(e *testEnv) { e.otps.reserveErr = domain.ErrNotFound }, wantErr: domain.ErrInvalidCode},
		{name: "out of attempts", setup: func(e *testEnv) {
			e.otps.reserveErr = domain.ErrNotFound
			e.otps.exhausted = true
		}, wantErr: domain.ErrTooManyAttempts},
		{name: "exhausted check fails", setup: func(e *testEnv) {
			e.otps.reserveErr = domain.ErrNotFound
			e.otps.exhaustedErr = errBoom
		}, wantErr: errBoom},
		{name: "reserve fails", setup: func(e *testEnv) { e.otps.reserveErr = errBoom }, wantErr: errBoom},
		{name: "code used by a parallel request", setup: func(e *testEnv) { e.otps.markUsedFalse = true }, wantErr: domain.ErrInvalidCode},
		{name: "mark used fails", setup: func(e *testEnv) { e.otps.markUsedErr = errBoom }, wantErr: errBoom},
		{name: "upsert fails", setup: func(e *testEnv) { e.users.upsertErr = errBoom }, wantErr: errBoom},
		{name: "recording the login fails", setup: func(e *testEnv) { e.users.successErr = errBoom }, wantErr: errBoom},
		{name: "no randomness for the refresh token", setup: func(e *testEnv) { e.svc.random = failingReader{} }, wantErr: errBoom},
		{name: "session fails", setup: func(e *testEnv) { e.sessions.createErr = errBoom }, wantErr: errBoom},
		{name: "token fails", setup: func(e *testEnv) { e.tokens.err = errBoom }, wantErr: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv()
			right := e.startAndGetCode(t, "nyxie@example.com")
			if tt.setup != nil {
				tt.setup(e)
			}
			email, code := tt.email, tt.code
			if email == "" {
				email = "nyxie@example.com"
			}
			switch code {
			case "":
				code = right
			case "wrong":
				code = "000000"
				if right == code {
					code = "111111"
				}
			}

			_, err := e.svc.VerifyEmailCode(context.Background(), VerifyEmailInput{Email: email, Code: code})
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.noReserve && e.otps.reserveCalls != 0 {
				t.Error("an attempt was spent on a malformed request")
			}
		})
	}
}

// --- CompleteRegistration -----------------------------------------------------------

func TestCompleteRegistration(t *testing.T) {
	e := newTestEnv()
	res, err := e.svc.CompleteRegistration(context.Background(), RegisterInput{
		UserID:          "user-1",
		SessionID:       "session-9",
		Username:        "  Nyxie ",
		Password:        "correct horse",
		PasswordConfirm: "correct horse",
		BirthDate:       strPtr(" 2005-03-14 "),
	})
	if err != nil {
		t.Fatalf("CompleteRegistration() error = %v", err)
	}

	if c := e.users.completed; c.id != "user-1" || c.username != "Nyxie" || c.hash != "hashed:correct horse" ||
		c.birthDate == nil || *c.birthDate != "2005-03-14" {
		t.Errorf("stored %+v; want trimmed username and birth date, and the hashed password", c)
	}
	if got := e.tokens.issued; len(got) != 1 || got[0] != (issued{"user-1", "session-9", true}) {
		t.Errorf("issued = %+v, want a registration-complete token for the same session", got)
	}
	if !res.User.RegistrationComplete() || res.AccessToken == "" || res.RefreshToken != "" {
		t.Errorf("result = %+v", res)
	}
}

func TestCompleteRegistrationInvalidBirthDate(t *testing.T) {
	tooYoung := time.Now().UTC().AddDate(-12, 0, 0).Format(time.DateOnly)
	for _, date := range []string{"14.03.2005", tooYoung} {
		e := newTestEnv()
		_, err := e.svc.CompleteRegistration(context.Background(), RegisterInput{
			UserID: "user-1", SessionID: "s", Username: "Nyxie", Password: "correct horse", PasswordConfirm: "correct horse", BirthDate: &date,
		})
		var fe *domain.FieldError
		if !errors.As(err, &fe) || fe.Field != "birthDate" {
			t.Errorf("%s: error = %v, want a FieldError for birthDate", date, err)
		}
		if e.users.completed.id != "" {
			t.Errorf("%s: the registration was completed anyway", date)
		}
	}
}

func TestCompleteRegistrationErrors(t *testing.T) {
	ok := RegisterInput{UserID: "user-1", SessionID: "s", Username: "Nyxie", Password: "correct horse", PasswordConfirm: "correct horse"}
	tests := []struct {
		name    string
		modify  func(in *RegisterInput)
		setup   func(e *testEnv)
		wantErr error
	}{
		{name: "bad username", modify: func(in *RegisterInput) { in.Username = "a" }, wantErr: domain.ErrInvalidUsername},
		{name: "short password", modify: func(in *RegisterInput) { in.Password, in.PasswordConfirm = "short", "short" }, wantErr: domain.ErrWeakPassword},
		{name: "mismatch", modify: func(in *RegisterInput) { in.PasswordConfirm = "something else" }, wantErr: domain.ErrPasswordMismatch},
		{name: "hash fails", setup: func(e *testEnv) { e.svc.Passwords = fakePasswords{err: errBoom} }, wantErr: errBoom},
		{name: "username taken", setup: func(e *testEnv) { e.users.completeErr = domain.ErrUsernameTaken }, wantErr: domain.ErrUsernameTaken},
		{name: "token fails", setup: func(e *testEnv) { e.tokens.err = errBoom }, wantErr: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv()
			if tt.setup != nil {
				tt.setup(e)
			}
			in := ok
			if tt.modify != nil {
				tt.modify(&in)
			}
			if _, err := e.svc.CompleteRegistration(context.Background(), in); !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// --- Refresh, Logout, Me ------------------------------------------------------------------

func TestRefresh(t *testing.T) {
	e := newTestEnv()
	expires := testNow.Add(20 * 24 * time.Hour)
	e.sessions.session = &domain.Session{ID: "session-1", UserID: "user-1", ExpiresAt: expires}

	res, err := e.svc.Refresh(context.Background(), "old-token")
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	if e.sessions.rotated.oldHash != hasher.HashToken("old-token") || e.sessions.rotated.newHash != hasher.HashToken(res.RefreshToken) {
		t.Error("rotate must swap the hash of the old token for the hash of the new one")
	}
	if res.RefreshToken == "old-token" || res.RefreshToken == "" {
		t.Error("refresh must return a new refresh token")
	}
	if !res.RefreshTokenExpiresAt.Equal(expires) {
		t.Errorf("refresh expiry = %v, want the session's (rotation doesn't extend it)", res.RefreshTokenExpiresAt)
	}
	if got := e.tokens.issued; len(got) != 1 || got[0] != (issued{"user-1", "session-1", false}) {
		t.Errorf("issued = %+v", got)
	}
}

func TestRefreshErrors(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		setup   func(e *testEnv)
		wantErr error
	}{
		{name: "no token", token: "", wantErr: domain.ErrInvalidSession},
		{name: "no randomness", setup: func(e *testEnv) { e.svc.random = failingReader{} }, wantErr: errBoom},
		{name: "unknown or expired session", setup: func(e *testEnv) { e.sessions.rotateErr = domain.ErrNotFound }, wantErr: domain.ErrInvalidSession},
		{name: "rotate fails", setup: func(e *testEnv) { e.sessions.rotateErr = errBoom }, wantErr: errBoom},
		{name: "account just deleted", setup: func(e *testEnv) { e.users.getErr = domain.ErrNotFound }, wantErr: domain.ErrInvalidSession},
		{name: "user lookup fails", setup: func(e *testEnv) { e.users.getErr = errBoom }, wantErr: errBoom},
		{name: "token fails", setup: func(e *testEnv) { e.tokens.err = errBoom }, wantErr: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv()
			e.sessions.session = &domain.Session{ID: "session-1", UserID: "user-1"}
			if tt.setup != nil {
				tt.setup(e)
			}
			token := tt.token
			if tt.name != "no token" {
				token = "old-token"
			}
			if _, err := e.svc.Refresh(context.Background(), token); !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestLogout(t *testing.T) {
	e := newTestEnv()
	if err := e.svc.Logout(context.Background(), ""); err != nil || e.sessions.revokedHash != "" {
		t.Errorf("Logout(\"\") = %v, revoked %q; want nothing revoked", err, e.sessions.revokedHash)
	}
	if err := e.svc.Logout(context.Background(), "token"); err != nil || e.sessions.revokedHash != hasher.HashToken("token") {
		t.Errorf("Logout(token) = %v, revoked %q", err, e.sessions.revokedHash)
	}
	e.sessions.revokeErr = errBoom
	if err := e.svc.Logout(context.Background(), "token"); !errors.Is(err, errBoom) {
		t.Errorf("Logout() error = %v, want errBoom", err)
	}
}

func TestMe(t *testing.T) {
	e := newTestEnv()
	u, err := e.svc.Me(context.Background(), "user-1")
	if err != nil || u.ID != "user-1" {
		t.Errorf("Me() = %+v, %v", u, err)
	}
}

func TestDeleteAccount(t *testing.T) {
	e := newTestEnv()
	if err := e.svc.DeleteAccount(context.Background(), "user-1"); err != nil || e.users.deletedID != "user-1" {
		t.Errorf("DeleteAccount() = %v, deleted %q", err, e.users.deletedID)
	}
	e.users.deleteErr = errBoom
	if err := e.svc.DeleteAccount(context.Background(), "user-1"); !errors.Is(err, errBoom) {
		t.Errorf("DeleteAccount() error = %v, want errBoom", err)
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("abc", 5); got != "abc" {
		t.Errorf("truncate(abc, 5) = %q", got)
	}
	if got := truncate("zażółć", 3); got != "zaż" {
		t.Errorf("truncate(zażółć, 3) = %q, want whole runes", got)
	}
}

func TestStartEmailAuthUnsentCodeIsDeleted(t *testing.T) {
	e := newTestEnv()
	e.mail.err = errBoom

	err := e.svc.StartEmailAuth(context.Background(), StartEmailInput{Email: "nyxie@example.com"})
	if !errors.Is(err, domain.ErrEmailNotSent) || !errors.Is(err, errBoom) {
		t.Fatalf("error = %v, want ErrEmailNotSent wrapping the mailer error", err)
	}
	if len(e.otps.deleted) != 1 || e.otps.deleted[0] != "otp-1" {
		t.Errorf("deleted = %v; the unsent code must be removed so it doesn't start the cooldown", e.otps.deleted)
	}
}

func TestStartEmailAuthUnsentCodeDeleteFails(t *testing.T) {
	e := newTestEnv()
	e.mail.err = errBoom
	e.otps.deleteErr = errors.New("db down")

	err := e.svc.StartEmailAuth(context.Background(), StartEmailInput{Email: "nyxie@example.com"})
	if !errors.Is(err, domain.ErrEmailNotSent) || !strings.Contains(err.Error(), "delete unsent code: db down") {
		t.Errorf("error = %v, want both the send and the delete failure", err)
	}
}
