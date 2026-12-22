// Package service holds the business rules. It talks to storage and other
// systems through small interfaces, so every rule can be tested with fakes.
package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/pkg/hasher"
	"github.com/clt-coding/TeamON/backend/internal/pkg/mailer"
)

type UserStore interface {
	UpsertVerified(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
	Delete(ctx context.Context, id string) error
	CompleteRegistration(ctx context.Context, id, username, passwordHash string, birthDate *string) (*domain.User, error)
	GetLoginByEmail(ctx context.Context, email string) (*domain.LoginRecord, error)
	RecordFailedLogin(ctx context.Context, id string, maxAttempts int, lockFor time.Duration) error
	RecordSuccessfulLogin(ctx context.Context, id string) error
}

type OTPStore interface {
	CountSince(ctx context.Context, email string, purpose domain.OTPPurpose, since time.Time) (int, error)
	CountByIPSince(ctx context.Context, ip string, since time.Time) (int, error)
	Create(ctx context.Context, otp domain.NewOTP) (string, error)
	Delete(ctx context.Context, id string) error
	ReserveAttempt(ctx context.Context, email string, purpose domain.OTPPurpose, maxAttempts int) (*domain.OTPCode, error)
	HasExhaustedCode(ctx context.Context, email string, purpose domain.OTPPurpose, maxAttempts int) (bool, error)
	MarkUsed(ctx context.Context, id string) (bool, error)
}

type SessionStore interface {
	Create(ctx context.Context, s domain.NewSession) (string, error)
	Rotate(ctx context.Context, oldHash, newHash string) (*domain.Session, error)
	RevokeByTokenHash(ctx context.Context, tokenHash string) error
}

type TokenIssuer interface {
	Issue(userID, sessionID string, registrationComplete bool) (string, time.Time, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encoded string) (bool, error)
}

type CodeHasher interface {
	Hash(parts ...string) string
	Equal(hash string, parts ...string) bool
}

// AuthConfig are the limits of the email-code flow.
type AuthConfig struct {
	CodeLength           int
	CodeTTL              time.Duration
	MaxAttempts          int           // wrong guesses per code
	ResendCooldown       time.Duration // min time between codes for one email
	MaxCodesPerHour      int           // per email
	MaxCodesPerIPPerHour int
	RefreshTTL           time.Duration
	MaxPasswordAttempts  int           // wrong passwords before the account is locked
	PasswordLockDuration time.Duration // how long password sign-in stays locked
}

func DefaultAuthConfig(refreshTTL time.Duration) AuthConfig {
	return AuthConfig{
		CodeLength:           6,
		CodeTTL:              10 * time.Minute,
		MaxAttempts:          5,
		ResendCooldown:       time.Minute,
		MaxCodesPerHour:      5,
		MaxCodesPerIPPerHour: 20,
		RefreshTTL:           refreshTTL,
		MaxPasswordAttempts:  5,
		PasswordLockDuration: 15 * time.Minute,
	}
}

type AuthDeps struct {
	Users     UserStore
	OTPs      OTPStore
	Sessions  SessionStore
	Tokens    TokenIssuer
	Passwords PasswordHasher
	Codes     CodeHasher
	Mailer    mailer.Sender
	Config    AuthConfig
}

type AuthService struct {
	AuthDeps
	random io.Reader
	now    func() time.Time
	// dummyHash is checked when an email has no password, so a sign-in takes
	// as long for unknown emails as for real ones (no timing hint).
	dummyHash string
}

func NewAuthService(d AuthDeps) *AuthService {
	dummy, _ := d.Passwords.Hash("dummy password for timing") // on error: Verify of "" fails fast, still safe
	return &AuthService{AuthDeps: d, random: rand.Reader, now: time.Now, dummyHash: dummy}
}

// ClientInfo describes the device a request came from.
type ClientInfo struct {
	IP        string
	UserAgent string
}

// AuthResult is a signed-in session: a short-lived access token for API
// calls and (except after registration) a long-lived refresh token.
type AuthResult struct {
	User                  *domain.User
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
}

type StartEmailInput struct {
	Email    string
	Language string // "pl" (default) or "en"
	Client   ClientInfo
}

// StartEmailAuth sends a sign-in code to the email. It behaves the same
// whether or not an account exists, so it doesn't reveal who is registered.
func (s *AuthService) StartEmailAuth(ctx context.Context, in StartEmailInput) error {
	email, err := domain.NormalizeEmail(in.Email)
	if err != nil {
		return err
	}
	if err := s.checkRateLimits(ctx, email, in.Client.IP); err != nil {
		return err
	}

	code, err := hasher.NewNumericCode(s.random, s.Config.CodeLength)
	if err != nil {
		return err
	}
	otpID, err := s.OTPs.Create(ctx, domain.NewOTP{
		Email:     email,
		Purpose:   domain.OTPPurposeAuth,
		CodeHash:  s.Codes.Hash(email, string(domain.OTPPurposeAuth), code),
		IPAddress: in.Client.IP,
		ExpiresAt: s.now().Add(s.Config.CodeTTL),
	})
	if err != nil {
		return fmt.Errorf("store code: %w", err)
	}

	if err := s.Mailer.Send(ctx, authCodeEmail(email, code, s.Config.CodeTTL, in.Language)); err != nil {
		// The user never got this code: drop it so it doesn't start the
		// resend cooldown and they can retry right away.
		if delErr := s.OTPs.Delete(context.WithoutCancel(ctx), otpID); delErr != nil {
			err = errors.Join(err, fmt.Errorf("delete unsent code: %w", delErr))
		}
		return fmt.Errorf("%w: %w", domain.ErrEmailNotSent, err)
	}
	return nil
}

func (s *AuthService) checkRateLimits(ctx context.Context, email, ip string) error {
	now := s.now()
	hourAgo := now.Add(-time.Hour)

	recent, err := s.OTPs.CountSince(ctx, email, domain.OTPPurposeAuth, now.Add(-s.Config.ResendCooldown))
	if err != nil {
		return err
	}
	if recent > 0 {
		return domain.ErrRateLimited
	}

	hourly, err := s.OTPs.CountSince(ctx, email, domain.OTPPurposeAuth, hourAgo)
	if err != nil {
		return err
	}
	if hourly >= s.Config.MaxCodesPerHour {
		return domain.ErrRateLimited
	}

	if ip == "" {
		return nil
	}
	perIP, err := s.OTPs.CountByIPSince(ctx, ip, hourAgo)
	if err != nil {
		return err
	}
	if perIP >= s.Config.MaxCodesPerIPPerHour {
		return domain.ErrRateLimited
	}
	return nil
}

type VerifyEmailInput struct {
	Email  string
	Code   string
	Client ClientInfo
}

var digitsOnly = regexp.MustCompile(`^[0-9]+$`)

// VerifyEmailCode checks the code and signs the user in. If the email has no
// account yet, it's created with a verified email and no username, and
// AuthResult.User.RegistrationComplete() is false: the client should show
// the registration form.
func (s *AuthService) VerifyEmailCode(ctx context.Context, in VerifyEmailInput) (*AuthResult, error) {
	email, err := domain.NormalizeEmail(in.Email)
	if err != nil {
		return nil, err
	}
	code := strings.TrimSpace(in.Code)
	if len(code) != s.Config.CodeLength || !digitsOnly.MatchString(code) {
		return nil, domain.ErrInvalidCode // malformed: don't spend an attempt
	}

	otp, err := s.OTPs.ReserveAttempt(ctx, email, domain.OTPPurposeAuth, s.Config.MaxAttempts)
	if errors.Is(err, domain.ErrNotFound) {
		exhausted, err := s.OTPs.HasExhaustedCode(ctx, email, domain.OTPPurposeAuth, s.Config.MaxAttempts)
		if err != nil {
			return nil, err
		}
		if exhausted {
			return nil, domain.ErrTooManyAttempts
		}
		return nil, domain.ErrInvalidCode
	}
	if err != nil {
		return nil, err
	}

	if !s.Codes.Equal(otp.CodeHash, email, string(domain.OTPPurposeAuth), code) {
		return nil, domain.ErrInvalidCode
	}
	used, err := s.OTPs.MarkUsed(ctx, otp.ID)
	if err != nil {
		return nil, err
	}
	if !used {
		return nil, domain.ErrInvalidCode // the same code was just used by another request
	}

	user, err := s.Users.UpsertVerified(ctx, email)
	if err != nil {
		return nil, err
	}
	if err := s.Users.RecordSuccessfulLogin(ctx, user.ID); err != nil {
		return nil, err
	}
	return s.startSession(ctx, user, domain.AuthMethodEmailOTP, in.Client)
}

type LoginInput struct {
	Email    string
	Password string
	Client   ClientInfo
}

// LoginWithPassword signs in with email and password. Every wrong answer
// (unknown email, no password set, wrong password) gives the same
// ErrInvalidCredentials. After MaxPasswordAttempts wrong passwords, password
// sign-in is locked for PasswordLockDuration (ErrAccountLocked); signing in
// with an email code still works and clears the lock.
func (s *AuthService) LoginWithPassword(ctx context.Context, in LoginInput) (*AuthResult, error) {
	email, err := domain.NormalizeEmail(in.Email)
	if err != nil || len(in.Password) > 4*domain.MaxPasswordLength {
		return nil, domain.ErrInvalidCredentials // a too-long password can't be right; don't hash it
	}

	rec, err := s.Users.GetLoginByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		_, _ = s.Passwords.Verify(in.Password, s.dummyHash)
		return nil, domain.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if rec.LockedUntil != nil && rec.LockedUntil.After(s.now()) {
		return nil, domain.ErrAccountLocked
	}
	if rec.PasswordHash == nil {
		_, _ = s.Passwords.Verify(in.Password, s.dummyHash)
		return nil, domain.ErrInvalidCredentials
	}

	ok, err := s.Passwords.Verify(in.Password, *rec.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		if err := s.Users.RecordFailedLogin(ctx, rec.User.ID, s.Config.MaxPasswordAttempts, s.Config.PasswordLockDuration); err != nil {
			return nil, err
		}
		return nil, domain.ErrInvalidCredentials
	}

	if err := s.Users.RecordSuccessfulLogin(ctx, rec.User.ID); err != nil {
		return nil, err
	}
	return s.startSession(ctx, rec.User, domain.AuthMethodPassword, in.Client)
}

const maxUserAgentLength = 512 // sessions.user_agent is varchar(512)

func (s *AuthService) startSession(ctx context.Context, user *domain.User, method domain.AuthMethod, client ClientInfo) (*AuthResult, error) {
	refresh, err := hasher.NewToken(s.random, 32)
	if err != nil {
		return nil, err
	}
	refreshExpiresAt := s.now().Add(s.Config.RefreshTTL)

	sessionID, err := s.Sessions.Create(ctx, domain.NewSession{
		UserID:     user.ID,
		TokenHash:  hasher.HashToken(refresh),
		AuthMethod: method,
		UserAgent:  truncate(client.UserAgent, maxUserAgentLength),
		IPAddress:  client.IP,
		ExpiresAt:  refreshExpiresAt,
	})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	access, accessExpiresAt, err := s.Tokens.Issue(user.ID, sessionID, user.RegistrationComplete())
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}
	return &AuthResult{
		User:                  user,
		AccessToken:           access,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshToken:          refresh,
		RefreshTokenExpiresAt: refreshExpiresAt,
	}, nil
}

type RegisterInput struct {
	UserID          string
	SessionID       string
	Username        string
	Password        string
	PasswordConfirm string
	BirthDate       *string // optional, "YYYY-MM-DD"
}

// CompleteRegistration saves the username and password (and the birth date, if
// given, in the profile) of a signed-in user
// who verified their email but hasn't finished signing up. It returns a new
// access token that marks the registration as complete; the refresh token
// stays the same.
func (s *AuthService) CompleteRegistration(ctx context.Context, in RegisterInput) (*AuthResult, error) {
	username, err := domain.ValidateUsername(in.Username)
	if err != nil {
		return nil, err
	}
	if err := domain.ValidatePassword(in.Password, in.PasswordConfirm); err != nil {
		return nil, err
	}
	birthDate, err := domain.ValidateBirthDate(in.BirthDate)
	if err != nil {
		return nil, err
	}

	hash, err := s.Passwords.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	user, err := s.Users.CompleteRegistration(ctx, in.UserID, username, hash, birthDate)
	if err != nil {
		return nil, err
	}

	access, expiresAt, err := s.Tokens.Issue(user.ID, in.SessionID, true)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}
	return &AuthResult{User: user, AccessToken: access, AccessTokenExpiresAt: expiresAt}, nil
}

// Refresh exchanges a refresh token for a new access token and a new refresh
// token. The old refresh token stops working.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	if refreshToken == "" {
		return nil, domain.ErrInvalidSession
	}
	newRefresh, err := hasher.NewToken(s.random, 32)
	if err != nil {
		return nil, err
	}

	session, err := s.Sessions.Rotate(ctx, hasher.HashToken(refreshToken), hasher.HashToken(newRefresh))
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrInvalidSession
	}
	if err != nil {
		return nil, err
	}

	user, err := s.Users.GetByID(ctx, session.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrInvalidSession // the account was deleted just now
	}
	if err != nil {
		return nil, err
	}
	access, accessExpiresAt, err := s.Tokens.Issue(user.ID, session.ID, user.RegistrationComplete())
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}
	return &AuthResult{
		User:                  user,
		AccessToken:           access,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshToken:          newRefresh,
		RefreshTokenExpiresAt: session.ExpiresAt,
	}, nil
}

// Logout ends the session of a refresh token. An empty or unknown token is
// not an error: the user is signed out either way.
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	return s.Sessions.RevokeByTokenHash(ctx, hasher.HashToken(refreshToken))
}

// Me returns the signed-in user.
func (s *AuthService) Me(ctx context.Context, userID string) (*domain.User, error) {
	return s.Users.GetByID(ctx, userID)
}

// DeleteAccount removes the signed-in user and all their data for good, and
// signs them out everywhere. The email and the username become free again.
func (s *AuthService) DeleteAccount(ctx context.Context, userID string) error {
	if err := s.Users.Delete(ctx, userID); err != nil {
		return fmt.Errorf("delete account: %w", err)
	}
	return nil
}

// truncate cuts s to at most n runes.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
