package domain

import "time"

// AuthMethod is how a session was started (sessions.auth_method).
type AuthMethod string

const (
	AuthMethodEmailOTP AuthMethod = "EMAIL_OTP"
	AuthMethodPassword AuthMethod = "PASSWORD"
	AuthMethodPasskey  AuthMethod = "PASSKEY"
)

// OTPPurpose is what an email code is for (otp_codes.purpose).
type OTPPurpose string

const (
	// OTPPurposeAuth signs in, or signs up when the email has no account yet.
	OTPPurposeAuth OTPPurpose = "AUTH"
)

// NewOTP is an email code to store. Only the hash of the code is kept.
type NewOTP struct {
	Email     string
	Purpose   OTPPurpose
	CodeHash  string
	IPAddress string
	ExpiresAt time.Time
}

// OTPCode is a stored, still-usable email code.
type OTPCode struct {
	ID       string
	CodeHash string
	Attempts int
}

// NewSession is a sign-in to store. Only the hash of the refresh token is kept.
type NewSession struct {
	UserID     string
	TokenHash  string
	AuthMethod AuthMethod
	UserAgent  string
	IPAddress  string
	ExpiresAt  time.Time
}

// Session is an active sign-in on one device.
type Session struct {
	ID         string
	UserID     string
	AuthMethod AuthMethod
	ExpiresAt  time.Time
}

// LoginRecord is what password sign-in needs to know about an account.
type LoginRecord struct {
	User         *User
	PasswordHash *string    // nil when the user has no password (signed up with a code)
	LockedUntil  *time.Time // password sign-in is refused until then
}
