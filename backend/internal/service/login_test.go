package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

const rightPassword = "correct horse"

// newLoginEnv returns a test env whose user has the password rightPassword
// and records every password check.
func newLoginEnv() (*testEnv, *[]string) {
	e := newTestEnv()
	done := testNow.Add(-24 * time.Hour)
	name := "Nyxie"
	e.users.user.Username, e.users.user.RegistrationCompletedAt = &name, &done
	hash := "hashed:" + rightPassword
	e.users.login = &domain.LoginRecord{User: e.users.user, PasswordHash: &hash}

	verified := &[]string{}
	e.svc.Passwords = fakePasswords{verified: verified}
	return e, verified
}

func login(e *testEnv, email, password string) (*AuthResult, error) {
	return e.svc.LoginWithPassword(context.Background(), LoginInput{
		Email: email, Password: password, Client: ClientInfo{IP: "203.0.113.7", UserAgent: "agent"},
	})
}

func TestLoginWithPassword(t *testing.T) {
	e, _ := newLoginEnv()

	res, err := login(e, "  NYXIE@example.com ", rightPassword)
	if err != nil {
		t.Fatalf("LoginWithPassword() error = %v", err)
	}
	if e.users.successID != "user-1" || len(e.users.failed) != 0 {
		t.Errorf("success=%q failed=%v; want a successful login recorded", e.users.successID, e.users.failed)
	}
	if len(e.sessions.created) != 1 || e.sessions.created[0].AuthMethod != domain.AuthMethodPassword {
		t.Fatalf("sessions = %+v, want one PASSWORD session", e.sessions.created)
	}
	if got := e.tokens.issued; len(got) != 1 || got[0] != (issued{"user-1", "session-1", true}) {
		t.Errorf("issued = %+v", got)
	}
	if res.RefreshToken == "" || res.AccessToken == "" {
		t.Errorf("result = %+v, want both tokens", res)
	}
}

func TestLoginWrongPasswordIsCountedAndLocks(t *testing.T) {
	e, _ := newLoginEnv()

	_, err := login(e, "nyxie@example.com", "wrong password")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("error = %v, want ErrInvalidCredentials", err)
	}
	want := failedLogin{"user-1", 5, 15 * time.Minute}
	if len(e.users.failed) != 1 || e.users.failed[0] != want {
		t.Errorf("failed logins = %+v, want %+v", e.users.failed, want)
	}
	if e.users.successID != "" || len(e.sessions.created) != 0 {
		t.Error("a wrong password must not sign in")
	}
}

func TestLoginLocked(t *testing.T) {
	e, verified := newLoginEnv()
	until := testNow.Add(5 * time.Minute)
	e.users.login.LockedUntil = &until

	if _, err := login(e, "nyxie@example.com", rightPassword); !errors.Is(err, domain.ErrAccountLocked) {
		t.Fatalf("error = %v, want ErrAccountLocked even with the right password", err)
	}
	if len(*verified) != 0 || len(e.users.failed) != 0 {
		t.Error("a locked account must not check the password or count attempts")
	}

	expired := testNow.Add(-time.Second)
	e.users.login.LockedUntil = &expired
	if _, err := login(e, "nyxie@example.com", rightPassword); err != nil {
		t.Errorf("after the lock ended: error = %v, want a successful login", err)
	}
}

// Unknown emails and accounts without a password must look exactly like a
// wrong password, and still run one password check (same response time).
func TestLoginGivesNoHintAboutAccounts(t *testing.T) {
	tests := map[string]func(e *testEnv){
		"unknown email":   func(e *testEnv) { e.users.loginErr = domain.ErrNotFound },
		"no password set": func(e *testEnv) { e.users.login.PasswordHash = nil },
	}
	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			e, verified := newLoginEnv()
			setup(e)

			_, err := login(e, "nyxie@example.com", rightPassword)
			if !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Fatalf("error = %v, want ErrInvalidCredentials", err)
			}
			if len(*verified) != 1 || (*verified)[0] != e.svc.dummyHash || e.svc.dummyHash == "" {
				t.Errorf("password checks = %v, want one against the dummy hash", *verified)
			}
			if len(e.users.failed) != 0 {
				t.Error("no failed attempt can be recorded without an account password")
			}
		})
	}
}

func TestLoginRejectsBeforeLookup(t *testing.T) {
	tests := map[string][2]string{
		"invalid email":      {"not-an-email", rightPassword},
		"oversized password": {"nyxie@example.com", strings.Repeat("a", 4*domain.MaxPasswordLength+1)},
	}
	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			e, verified := newLoginEnv()
			e.users.loginErr = errBoom // must not be reached

			if _, err := login(e, in[0], in[1]); !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Errorf("error = %v, want ErrInvalidCredentials", err)
			}
			if len(*verified) != 0 {
				t.Error("no password should be hashed")
			}
		})
	}
}

func TestLoginErrors(t *testing.T) {
	tests := []struct {
		name     string
		password string
		setup    func(e *testEnv)
		wantMsg  string
	}{
		{name: "lookup fails", setup: func(e *testEnv) { e.users.loginErr = errBoom }},
		{name: "stored hash is broken", setup: func(e *testEnv) {
			e.svc.Passwords = fakePasswords{verifyErr: errBoom}
		}, wantMsg: "verify password"},
		{name: "recording the failure fails", password: "wrong", setup: func(e *testEnv) { e.users.failedErr = errBoom }},
		{name: "recording the success fails", setup: func(e *testEnv) { e.users.successErr = errBoom }},
		{name: "session fails", setup: func(e *testEnv) { e.sessions.createErr = errBoom }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, _ := newLoginEnv()
			tt.setup(e)
			password := tt.password
			if password == "" {
				password = rightPassword
			}
			_, err := login(e, "nyxie@example.com", password)
			if !errors.Is(err, errBoom) || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("error = %v, want errBoom containing %q", err, tt.wantMsg)
			}
		})
	}
}

func TestDummyHashFallback(t *testing.T) {
	svc := NewAuthService(AuthDeps{Passwords: fakePasswords{err: errBoom}})
	if svc.dummyHash != "" {
		t.Errorf("dummyHash = %q, want empty when hashing fails", svc.dummyHash)
	}
}
