package service

import (
	"context"
	"errors"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/pkg/mailer"
)

var errBoom = errors.New("boom")

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errBoom }

// --- users -------------------------------------------------------------------

type fakeUsers struct {
	user        *domain.User // returned by every method unless an error is set
	upsertErr   error
	getErr      error
	completeErr error
	deleteErr   error
	successErr  error

	login     *domain.LoginRecord // returned by GetLoginByEmail
	loginErr  error
	failedErr error

	upsertedEmail string
	deletedID     string
	successID     string // last RecordSuccessfulLogin
	completed     struct {
		id, username, hash string
		birthDate          *string
	}
	failed []failedLogin
}

type failedLogin struct {
	id          string
	maxAttempts int
	lockFor     time.Duration
}

func (f *fakeUsers) UpsertVerified(_ context.Context, email string) (*domain.User, error) {
	f.upsertedEmail = email
	if f.upsertErr != nil {
		return nil, f.upsertErr
	}
	return f.user, nil
}

func (f *fakeUsers) GetByID(context.Context, string) (*domain.User, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.user, nil
}

func (f *fakeUsers) Delete(_ context.Context, id string) error {
	f.deletedID = id
	return f.deleteErr
}

func (f *fakeUsers) CompleteRegistration(_ context.Context, id, username, hash string, birthDate *string) (*domain.User, error) {
	f.completed.id, f.completed.username, f.completed.hash, f.completed.birthDate = id, username, hash, birthDate
	if f.completeErr != nil {
		return nil, f.completeErr
	}
	now := time.Now()
	u := *f.user
	u.Username = &username
	u.RegistrationCompletedAt = &now
	return &u, nil
}

func (f *fakeUsers) GetLoginByEmail(context.Context, string) (*domain.LoginRecord, error) {
	if f.loginErr != nil {
		return nil, f.loginErr
	}
	return f.login, nil
}

func (f *fakeUsers) RecordFailedLogin(_ context.Context, id string, maxAttempts int, lockFor time.Duration) error {
	f.failed = append(f.failed, failedLogin{id, maxAttempts, lockFor})
	return f.failedErr
}

func (f *fakeUsers) RecordSuccessfulLogin(_ context.Context, id string) error {
	f.successID = id
	return f.successErr
}

// --- otp codes -----------------------------------------------------------------

type fakeOTPs struct {
	// countSince answers CountSince; cooldown is true for the short
	// resend-cooldown window, false for the hourly window.
	countSince func(cooldown bool) (int, error)
	ipCount    int
	ipErr      error
	ipCalls    int
	createErr  error
	created    []domain.NewOTP
	deleteErr  error
	deleted    []string

	reserveErr    error
	reserveCalls  int
	exhausted     bool
	exhaustedErr  error
	markUsedFalse bool
	markUsedErr   error
	markedID      string
}

func (f *fakeOTPs) CountSince(_ context.Context, _ string, _ domain.OTPPurpose, since time.Time) (int, error) {
	if f.countSince == nil {
		return 0, nil
	}
	return f.countSince(testNow.Sub(since) < 30*time.Minute)
}

func (f *fakeOTPs) CountByIPSince(context.Context, string, time.Time) (int, error) {
	f.ipCalls++
	return f.ipCount, f.ipErr
}

func (f *fakeOTPs) Create(_ context.Context, otp domain.NewOTP) (string, error) {
	if f.createErr != nil {
		return "", f.createErr
	}
	f.created = append(f.created, otp)
	return "otp-1", nil
}

func (f *fakeOTPs) Delete(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return f.deleteErr
}

// ReserveAttempt returns the last created code.
func (f *fakeOTPs) ReserveAttempt(context.Context, string, domain.OTPPurpose, int) (*domain.OTPCode, error) {
	f.reserveCalls++
	if f.reserveErr != nil {
		return nil, f.reserveErr
	}
	if len(f.created) == 0 {
		return nil, domain.ErrNotFound
	}
	last := f.created[len(f.created)-1]
	return &domain.OTPCode{ID: "otp-1", CodeHash: last.CodeHash, Attempts: 1}, nil
}

func (f *fakeOTPs) HasExhaustedCode(context.Context, string, domain.OTPPurpose, int) (bool, error) {
	return f.exhausted, f.exhaustedErr
}

func (f *fakeOTPs) MarkUsed(_ context.Context, id string) (bool, error) {
	f.markedID = id
	if f.markUsedErr != nil {
		return false, f.markUsedErr
	}
	return !f.markUsedFalse, nil
}

// --- sessions -------------------------------------------------------------------

type fakeSessions struct {
	createErr error
	created   []domain.NewSession

	session   *domain.Session
	rotateErr error
	rotated   struct{ oldHash, newHash string }

	revokeErr   error
	revokedHash string
}

func (f *fakeSessions) Create(_ context.Context, s domain.NewSession) (string, error) {
	if f.createErr != nil {
		return "", f.createErr
	}
	f.created = append(f.created, s)
	return "session-1", nil
}

func (f *fakeSessions) Rotate(_ context.Context, oldHash, newHash string) (*domain.Session, error) {
	f.rotated.oldHash, f.rotated.newHash = oldHash, newHash
	if f.rotateErr != nil {
		return nil, f.rotateErr
	}
	return f.session, nil
}

func (f *fakeSessions) RevokeByTokenHash(_ context.Context, hash string) error {
	f.revokedHash = hash
	return f.revokeErr
}

// --- tokens, passwords, mail -------------------------------------------------------

type issued struct {
	userID, sessionID    string
	registrationComplete bool
}

type fakeTokens struct {
	err    error
	issued []issued
	expiry time.Time
}

func (f *fakeTokens) Issue(userID, sessionID string, rc bool) (string, time.Time, error) {
	if f.err != nil {
		return "", time.Time{}, f.err
	}
	f.issued = append(f.issued, issued{userID, sessionID, rc})
	return "access-token", f.expiry, nil
}

// fakePasswords "hashes" pw as "hashed:"+pw and records every Verify call.
type fakePasswords struct {
	err       error
	verifyErr error
	verified  *[]string // encoded hashes passed to Verify
}

func (f fakePasswords) Hash(pw string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "hashed:" + pw, nil
}

func (f fakePasswords) Verify(pw, encoded string) (bool, error) {
	if f.verified != nil {
		*f.verified = append(*f.verified, encoded)
	}
	if f.verifyErr != nil {
		return false, f.verifyErr
	}
	return encoded == "hashed:"+pw, nil
}

type fakeMailer struct {
	err  error
	sent []mailer.Message
}

func (f *fakeMailer) Send(_ context.Context, m mailer.Message) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, m)
	return nil
}
