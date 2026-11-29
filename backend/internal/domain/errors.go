package domain

import "errors"

// Errors the API turns into specific HTTP responses. The messages are safe to
// show to users.
var (
	ErrNotFound = errors.New("not found")

	ErrInvalidEmail     = errors.New("invalid email address")
	ErrInvalidUsername  = errors.New("username must be 3-32 characters: letters, digits, _ . -")
	ErrWeakPassword     = errors.New("password must be 8-128 characters long")
	ErrPasswordMismatch = errors.New("passwords do not match")
	ErrUsernameTaken    = errors.New("username is already taken")

	ErrRegistrationComplete = errors.New("registration is already complete")

	ErrInvalidCode     = errors.New("invalid or expired code")
	ErrTooManyAttempts = errors.New("too many wrong attempts, request a new code")
	ErrRateLimited     = errors.New("too many codes requested, try again later")
	ErrEmailNotSent    = errors.New("could not send the email, try again in a moment")

	ErrInvalidSession = errors.New("session expired or invalid, sign in again")

	ErrInvalidCredentials = errors.New("incorrect email or password")
	ErrAccountLocked      = errors.New("too many failed sign-in attempts, try again later or sign in with an email code")
)
