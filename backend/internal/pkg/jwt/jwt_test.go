package jwt

import (
	"errors"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
)

const secret = "jwt-secret-jwt-secret-jwt-secret-1234"

func newTestManager(now time.Time) *Manager {
	m := NewManager(secret, 15*time.Minute)
	m.now = func() time.Time { return now }
	return m
}

func TestIssueAndParse(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := newTestManager(now)

	token, expiresAt, err := m.Issue("user-1", "session-1", true)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if !expiresAt.Equal(now.Add(15 * time.Minute)) {
		t.Errorf("expiresAt = %v, want now + 15m", expiresAt)
	}

	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.Subject != "user-1" || claims.SessionID != "session-1" || !claims.RegistrationComplete {
		t.Errorf("claims = %+v", claims)
	}
	if claims.Issuer != issuer {
		t.Errorf("issuer = %q", claims.Issuer)
	}
}

func TestParseRejects(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := newTestManager(now)
	valid, _, _ := m.Issue("user-1", "session-1", false)

	sign := func(method gojwt.SigningMethod, key any, claims Claims) string {
		s, err := gojwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	base := Claims{
		SessionID: "session-1",
		RegisteredClaims: gojwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   "user-1",
			ExpiresAt: gojwt.NewNumericDate(now.Add(time.Minute)),
		},
	}
	withIssuer := base
	withIssuer.Issuer = "someone-else"
	noExpiry := base
	noExpiry.ExpiresAt = nil
	noSubject := base
	noSubject.Subject = ""
	noSession := base
	noSession.SessionID = ""

	tests := map[string]string{
		"garbage":          "not-a-token",
		"empty":            "",
		"other secret":     sign(gojwt.SigningMethodHS256, []byte("another-secret-another-secret-12"), base),
		"alg none":         sign(gojwt.SigningMethodNone, gojwt.UnsafeAllowNoneSignatureType, base),
		"HS512":            sign(gojwt.SigningMethodHS512, []byte(secret), base),
		"other issuer":     sign(gojwt.SigningMethodHS256, []byte(secret), withIssuer),
		"no expiry":        sign(gojwt.SigningMethodHS256, []byte(secret), noExpiry),
		"no subject":       sign(gojwt.SigningMethodHS256, []byte(secret), noSubject),
		"no session":       sign(gojwt.SigningMethodHS256, []byte(secret), noSession),
		"tampered payload": valid[:len(valid)-2] + "xx",
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := m.Parse(token); !errors.Is(err, ErrInvalidToken) {
				t.Errorf("Parse() error = %v, want ErrInvalidToken", err)
			}
		})
	}

	t.Run("expired", func(t *testing.T) {
		later := newTestManager(now.Add(16 * time.Minute))
		if _, err := later.Parse(valid); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("Parse(expired) error = %v, want ErrInvalidToken", err)
		}
	})
}
