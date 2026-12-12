package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNormalizeEmail(t *testing.T) {
	valid := map[string]string{
		"nyxie@example.com":       "nyxie@example.com",
		"  Nyxie@Example.COM  ":   "nyxie@example.com",
		"first.last+tag@mail.pl":  "first.last+tag@mail.pl",
		"a@sub.domain.example.eu": "a@sub.domain.example.eu",
	}
	for in, want := range valid {
		got, err := NormalizeEmail(in)
		if err != nil || got != want {
			t.Errorf("NormalizeEmail(%q) = %q, %v; want %q", in, got, err, want)
		}
	}

	invalid := []string{
		"",
		"   ",
		"nyxie",
		"nyxie@",
		"@example.com",
		"nyxie@example",
		"nyxie@.example.com",
		"nyxie@example.com.",
		"a@b@example.com",
		"Nyxie <nyxie@example.com>",
		"ny xie@example.com",
		strings.Repeat("a", 250) + "@example.com",
	}
	for _, in := range invalid {
		if got, err := NormalizeEmail(in); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("NormalizeEmail(%q) = %q, %v; want ErrInvalidEmail", in, got, err)
		}
	}
}

func TestValidateUsername(t *testing.T) {
	for in, want := range map[string]string{
		"Nyxie":      "Nyxie",
		"  vexon_1 ": "vexon_1",
		"a.b-c":      "a.b-c",
		"abc":        "abc",
	} {
		got, err := ValidateUsername(in)
		if err != nil || got != want {
			t.Errorf("ValidateUsername(%q) = %q, %v; want %q", in, got, err, want)
		}
	}

	for _, in := range []string{"", "ab", "a b c", "ząb", "name!", strings.Repeat("a", 33)} {
		if _, err := ValidateUsername(in); !errors.Is(err, ErrInvalidUsername) {
			t.Errorf("ValidateUsername(%q) error = %v, want ErrInvalidUsername", in, err)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name, password, confirm string
		want                    error
	}{
		{"ok", "correct horse", "correct horse", nil},
		{"exactly 8", "12345678", "12345678", nil},
		{"unicode counts runes", "zażółćgę", "zażółćgę", nil},
		{"too short", "1234567", "1234567", ErrWeakPassword},
		{"too long", strings.Repeat("a", 129), strings.Repeat("a", 129), ErrWeakPassword},
		{"mismatch", "correct horse", "correct horsf", ErrPasswordMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidatePassword(tt.password, tt.confirm); !errors.Is(err, tt.want) {
				t.Errorf("ValidatePassword() = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestUserRegistrationComplete(t *testing.T) {
	now := time.Now()
	if (&User{}).RegistrationComplete() {
		t.Error("RegistrationComplete() = true for a user without registration_completed_at")
	}
	if !(&User{RegistrationCompletedAt: &now}).RegistrationComplete() {
		t.Error("RegistrationComplete() = false for a registered user")
	}
}

func TestUserIsAdmin(t *testing.T) {
	for role, want := range map[Role]bool{RoleAdmin: true, RolePlayer: false, "": false} {
		if got := (&User{Role: role}).IsAdmin(); got != want {
			t.Errorf("IsAdmin() for role %q = %v, want %v", role, got, want)
		}
	}
}
