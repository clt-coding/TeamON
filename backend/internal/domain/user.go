// Package domain holds the core types and rules of TeamON. It has no
// database or HTTP code.
package domain

import "time"

type Role string

const (
	RolePlayer Role = "PLAYER"
	RoleAdmin  Role = "ADMIN"
)

// User is an account. Username is nil until the registration form is
// submitted (see RegistrationComplete).
type User struct {
	ID                      string
	Email                   string
	Username                *string
	Role                    Role
	EmailVerifiedAt         *time.Time
	RegistrationCompletedAt *time.Time
	CreatedAt               time.Time
}

// IsAdmin reports whether the user is an administrator (users.role = 'ADMIN').
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// RegistrationComplete reports whether the user has submitted the
// registration form. Until then they may only finish signing up.
func (u *User) RegistrationComplete() bool {
	return u.RegistrationCompletedAt != nil
}
