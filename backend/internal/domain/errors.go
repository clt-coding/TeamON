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

// FieldError means one field of a request is invalid. Field is its JSON name
// (e.g. "riotId") so the frontend can mark it; Message is safe to show.
type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string {
	return e.Field + ": " + e.Message
}

// Errors of listings, applications and avatars.
var (
	ErrProfileRequired = errors.New("save your profile before posting a listing")
	ErrTooManyListings = errors.New("you can have at most 5 active listings: close one first")
	ErrNotOwner        = errors.New("only the author can change this listing")
	ErrListingClosed   = errors.New("the listing is closed")

	ErrDiscordRequired = errors.New("add your Discord username to your profile first")
	ErrOwnListing      = errors.New("you can't apply to your own listing")
	ErrAlreadyApplied  = errors.New("you have already applied to this listing")
	ErrNotApplicant    = errors.New("this is not your application")
	ErrAlreadyAnswered = errors.New("the application has already been answered")
	ErrNotAuthor       = errors.New("only the author of the listing can do this")
	ErrWithdrawn       = errors.New("the player has withdrawn this application")
	ErrNotParticipant  = errors.New("this is not your application")
	ErrNotAccepted     = errors.New("contact details are shared only after acceptance")

	ErrUnsupportedImage = errors.New("upload a JPEG, PNG, WebP or GIF image")
	ErrImageTooLarge    = errors.New("the image is too large: at most 10 MB and 25 megapixels")
)
