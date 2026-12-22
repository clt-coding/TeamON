package repository

// These tests run the real SQL against PostgreSQL with all migrations
// applied. They are skipped unless TEST_DATABASE_URL is set, e.g.:
//
//	TEST_DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres go test ./internal/repository/

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

var seq atomic.Int64

// uniqueEmail keeps tests independent without cleaning the database.
func uniqueEmail() string {
	return fmt.Sprintf("t%d-%d@example.com", time.Now().UnixNano(), seq.Add(1))
}

func uniqueName() string {
	return fmt.Sprintf("u%d_%d", time.Now().UnixNano()%1e9, seq.Add(1))
}

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

const unknownID = "00000000-0000-0000-0000-00000000dead"

// --- users ---------------------------------------------------------------------

func TestUserUpsertVerified(t *testing.T) {
	users := NewUserRepository(testDB(t))
	ctx := context.Background()
	email := uniqueEmail()

	u, err := users.UpsertVerified(ctx, email)
	if err != nil {
		t.Fatalf("UpsertVerified() error = %v", err)
	}
	if u.ID == "" || u.Email != email || u.Username != nil || u.Role != domain.RolePlayer {
		t.Errorf("new user = %+v", u)
	}
	if u.EmailVerifiedAt == nil || u.RegistrationComplete() {
		t.Errorf("new user: verified=%v complete=%v; want verified, not complete", u.EmailVerifiedAt, u.RegistrationComplete())
	}

	again, err := users.UpsertVerified(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != u.ID || !again.EmailVerifiedAt.Equal(*u.EmailVerifiedAt) {
		t.Errorf("second upsert: id %s vs %s, verified %v vs %v; want the same user and the first verification time",
			again.ID, u.ID, again.EmailVerifiedAt, u.EmailVerifiedAt)
	}

	got, err := users.GetByID(ctx, u.ID)
	if err != nil || got.Email != email {
		t.Errorf("GetByID() = %+v, %v", got, err)
	}
	if err := users.RecordSuccessfulLogin(ctx, u.ID); err != nil {
		t.Errorf("RecordSuccessfulLogin() error = %v", err)
	}
}

func TestUserGetByIDErrors(t *testing.T) {
	users := NewUserRepository(testDB(t))

	if _, err := users.GetByID(context.Background(), unknownID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown id: error = %v, want ErrNotFound", err)
	}
	if _, err := users.GetByID(context.Background(), "not-a-uuid"); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("invalid uuid: error = %v, want a database error", err)
	}
}

func TestUserCompleteRegistrationWithBirthDate(t *testing.T) {
	db := testDB(t)
	users, profiles := NewUserRepository(db), NewProfileRepository(db)
	ctx := context.Background()
	u, _ := users.UpsertVerified(ctx, uniqueEmail())
	date := yearsAgo(20)

	// A failed registration leaves no profile behind.
	_, taken := newPlayer(t, db)
	if _, err := users.CompleteRegistration(ctx, u.ID, taken, testHash, &date); !errors.Is(err, domain.ErrUsernameTaken) {
		t.Fatalf("taken username: error = %v, want ErrUsernameTaken", err)
	}
	if _, err := profiles.GetByUserID(ctx, u.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("profile after a failed registration: error = %v, want ErrNotFound", err)
	}

	if _, err := users.CompleteRegistration(ctx, u.ID, uniqueName(), testHash, &date); err != nil {
		t.Fatalf("CompleteRegistration() error = %v", err)
	}
	p, err := profiles.GetByUserID(ctx, u.ID)
	if err != nil || p.BirthDate == nil || *p.BirthDate != date || p.Age == nil || *p.Age != 20 {
		t.Errorf("profile = %+v, %v; want the birth date %s and age 20", p, err, date)
	}
}

func TestUserCompleteRegistration(t *testing.T) {
	users := NewUserRepository(testDB(t))
	ctx := context.Background()
	u, _ := users.UpsertVerified(ctx, uniqueEmail())
	name := uniqueName()
	hash := "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaGhhc2g"

	done, err := users.CompleteRegistration(ctx, u.ID, name, hash, nil)
	if err != nil {
		t.Fatalf("CompleteRegistration() error = %v", err)
	}
	if done.Username == nil || *done.Username != name || !done.RegistrationComplete() {
		t.Errorf("user = %+v, want a registered user", done)
	}

	if _, err := users.CompleteRegistration(ctx, u.ID, uniqueName(), hash, nil); !errors.Is(err, domain.ErrRegistrationComplete) {
		t.Errorf("second registration: error = %v, want ErrRegistrationComplete", err)
	}

	other, _ := users.UpsertVerified(ctx, uniqueEmail())
	if _, err := users.CompleteRegistration(ctx, other.ID, upper(name), hash, nil); !errors.Is(err, domain.ErrUsernameTaken) {
		t.Errorf("same username, other case: error = %v, want ErrUsernameTaken", err)
	}

	if _, err := users.CompleteRegistration(ctx, unknownID, uniqueName(), hash, nil); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown user: error = %v, want ErrNotFound", err)
	}
	if _, err := users.CompleteRegistration(ctx, other.ID, uniqueName(), "plain-text", nil); err == nil {
		t.Error("plain-text password hash: want the database to reject it")
	}
}

func TestUserLoginRecordAndLockout(t *testing.T) {
	db := testDB(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	email := uniqueEmail()
	u, _ := users.UpsertVerified(ctx, email)

	rec, err := users.GetLoginByEmail(ctx, email)
	if err != nil || rec.User.ID != u.ID || rec.PasswordHash != nil || rec.LockedUntil != nil {
		t.Fatalf("before registration: %+v, %v; want the user without a password", rec, err)
	}

	hash := "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaGhhc2g"
	if _, err := users.CompleteRegistration(ctx, u.ID, uniqueName(), hash, nil); err != nil {
		t.Fatal(err)
	}
	rec, _ = users.GetLoginByEmail(ctx, email)
	if rec.PasswordHash == nil || *rec.PasswordHash != hash || !rec.User.RegistrationComplete() {
		t.Fatalf("after registration: %+v", rec)
	}

	attempts := func() (n int, locked bool) {
		t.Helper()
		if err := db.QueryRow(ctx, `select failed_login_attempts, coalesce(locked_until > now(), false) from users where id = $1`, u.ID).Scan(&n, &locked); err != nil {
			t.Fatal(err)
		}
		return n, locked
	}

	for i := 1; i <= 2; i++ {
		if err := users.RecordFailedLogin(ctx, u.ID, 3, time.Minute); err != nil {
			t.Fatal(err)
		}
		if n, locked := attempts(); n != i || locked {
			t.Fatalf("after %d failures: attempts=%d locked=%v; want %d, not locked", i, n, locked, i)
		}
	}
	if err := users.RecordFailedLogin(ctx, u.ID, 3, time.Minute); err != nil {
		t.Fatal(err)
	}
	if n, locked := attempts(); n != 0 || !locked {
		t.Fatalf("after the 3rd failure: attempts=%d locked=%v; want locked and the counter reset", n, locked)
	}
	rec, _ = users.GetLoginByEmail(ctx, email)
	if rec.LockedUntil == nil || time.Until(*rec.LockedUntil) < 50*time.Second {
		t.Errorf("LockedUntil = %v, want about a minute from now", rec.LockedUntil)
	}

	if err := users.RecordSuccessfulLogin(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if n, locked := attempts(); n != 0 || locked {
		t.Errorf("after a successful login: attempts=%d locked=%v; want cleared", n, locked)
	}
}

func TestUserGetLoginByEmailErrors(t *testing.T) {
	users := NewUserRepository(testDB(t))

	if _, err := users.GetLoginByEmail(context.Background(), uniqueEmail()); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown email: error = %v, want ErrNotFound", err)
	}
	if _, err := users.GetLoginByEmail(cancelled(), "a@b.co"); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("cancelled context: error = %v, want a database error", err)
	}
}

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

// --- otp codes -------------------------------------------------------------------

func TestOTPCreateCountAndReserve(t *testing.T) {
	otps := NewOTPRepository(testDB(t))
	ctx := context.Background()
	email := uniqueEmail()
	// Unique across test runs too (seq restarts each run), so codes left in a
	// reused local database by an earlier run don't count.
	n := time.Now().UnixNano() + seq.Add(1)
	ip := fmt.Sprintf("2001:db8::%x:%x", (n>>16)&0xffff, n&0xffff)
	before := time.Now().Add(-time.Minute)

	for _, hash := range []string{"hash-1", "hash-2"} {
		id, err := otps.Create(ctx, domain.NewOTP{Email: email, Purpose: domain.OTPPurposeAuth, CodeHash: hash, IPAddress: ip, ExpiresAt: time.Now().Add(10 * time.Minute)})
		if err != nil || id == "" {
			t.Fatalf("Create() = %q, %v", id, err)
		}
	}
	// A code without an IP is stored too.
	if _, err := otps.Create(ctx, domain.NewOTP{Email: uniqueEmail(), Purpose: domain.OTPPurposeAuth, CodeHash: "x", ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatalf("Create() without IP error = %v", err)
	}

	if n, err := otps.CountSince(ctx, email, domain.OTPPurposeAuth, before); err != nil || n != 2 {
		t.Errorf("CountSince() = %d, %v; want 2", n, err)
	}
	if n, err := otps.CountSince(ctx, email, domain.OTPPurposeAuth, time.Now().Add(time.Minute)); err != nil || n != 0 {
		t.Errorf("CountSince(future) = %d, %v; want 0", n, err)
	}
	if n, err := otps.CountByIPSince(ctx, ip, before); err != nil || n != 2 {
		t.Errorf("CountByIPSince() = %d, %v; want 2", n, err)
	}

	// Only the newest code is usable: creating hash-2 invalidated hash-1.
	otp, err := otps.ReserveAttempt(ctx, email, domain.OTPPurposeAuth, 3)
	if err != nil || otp.CodeHash != "hash-2" || otp.Attempts != 1 {
		t.Fatalf("ReserveAttempt() = %+v, %v; want hash-2 with 1 attempt", otp, err)
	}
	for want := 2; want <= 3; want++ {
		otp, err = otps.ReserveAttempt(ctx, email, domain.OTPPurposeAuth, 3)
		if err != nil || otp.Attempts != want {
			t.Fatalf("attempt %d: %+v, %v", want, otp, err)
		}
	}
	if _, err := otps.ReserveAttempt(ctx, email, domain.OTPPurposeAuth, 3); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("4th attempt with max 3: error = %v, want ErrNotFound", err)
	}
	if exhausted, err := otps.HasExhaustedCode(ctx, email, domain.OTPPurposeAuth, 3); err != nil || !exhausted {
		t.Errorf("HasExhaustedCode() = %v, %v; want true", exhausted, err)
	}
}

func TestOTPMarkUsed(t *testing.T) {
	otps := NewOTPRepository(testDB(t))
	ctx := context.Background()
	email := uniqueEmail()
	_, _ = otps.Create(ctx, domain.NewOTP{Email: email, Purpose: domain.OTPPurposeAuth, CodeHash: "h", ExpiresAt: time.Now().Add(time.Minute)})

	otp, err := otps.ReserveAttempt(ctx, email, domain.OTPPurposeAuth, 5)
	if err != nil {
		t.Fatal(err)
	}
	if used, err := otps.MarkUsed(ctx, otp.ID); err != nil || !used {
		t.Errorf("MarkUsed() = %v, %v; want true", used, err)
	}
	if used, err := otps.MarkUsed(ctx, otp.ID); err != nil || used {
		t.Errorf("second MarkUsed() = %v, %v; want false (already used)", used, err)
	}
	if _, err := otps.ReserveAttempt(ctx, email, domain.OTPPurposeAuth, 5); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("reserve after use: error = %v, want ErrNotFound", err)
	}
	if exhausted, _ := otps.HasExhaustedCode(ctx, email, domain.OTPPurposeAuth, 5); exhausted {
		t.Error("a used code is not 'exhausted'")
	}
}

func TestOTPExpired(t *testing.T) {
	otps := NewOTPRepository(testDB(t))
	ctx := context.Background()
	email := uniqueEmail()
	_, _ = otps.Create(ctx, domain.NewOTP{Email: email, Purpose: domain.OTPPurposeAuth, CodeHash: "h", ExpiresAt: time.Now().Add(50 * time.Millisecond)})
	time.Sleep(100 * time.Millisecond)

	if _, err := otps.ReserveAttempt(ctx, email, domain.OTPPurposeAuth, 5); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expired code: error = %v, want ErrNotFound", err)
	}
}

func TestOTPDeleteFreesTheCooldown(t *testing.T) {
	otps := NewOTPRepository(testDB(t))
	ctx := context.Background()
	email := uniqueEmail()
	before := time.Now().Add(-time.Minute)

	id, err := otps.Create(ctx, domain.NewOTP{Email: email, Purpose: domain.OTPPurposeAuth, CodeHash: "h", ExpiresAt: time.Now().Add(time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if err := otps.Delete(ctx, id); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if n, _ := otps.CountSince(ctx, email, domain.OTPPurposeAuth, before); n != 0 {
		t.Errorf("CountSince() after delete = %d, want 0 (a deleted code must not count for rate limits)", n)
	}
	if _, err := otps.ReserveAttempt(ctx, email, domain.OTPPurposeAuth, 5); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("reserve after delete: error = %v, want ErrNotFound", err)
	}
}

func TestOTPDatabaseErrors(t *testing.T) {
	otps := NewOTPRepository(testDB(t))
	ctx := cancelled()

	if _, err := otps.ReserveAttempt(ctx, "a@b.co", domain.OTPPurposeAuth, 5); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("ReserveAttempt() error = %v, want a database error", err)
	}
	if _, err := otps.MarkUsed(ctx, unknownID); err == nil {
		t.Error("MarkUsed() with a cancelled context: want error")
	}
}

// --- sessions --------------------------------------------------------------------

func newSessionUser(t *testing.T, db *pgxpool.Pool) string {
	t.Helper()
	u, err := NewUserRepository(db).UpsertVerified(context.Background(), uniqueEmail())
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func TestSessionLifecycle(t *testing.T) {
	db := testDB(t)
	sessions := NewSessionRepository(db)
	ctx := context.Background()
	userID := newSessionUser(t, db)
	old, rotated := uniqueEmail(), uniqueEmail() // unique strings as token hashes
	expires := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	id, err := sessions.Create(ctx, domain.NewSession{UserID: userID, TokenHash: old, AuthMethod: domain.AuthMethodEmailOTP,
		UserAgent: "agent", IPAddress: "203.0.113.5", ExpiresAt: expires})
	if err != nil || id == "" {
		t.Fatalf("Create() = %q, %v", id, err)
	}

	s, err := sessions.Rotate(ctx, old, rotated)
	if err != nil {
		t.Fatalf("Rotate() error = %v", err)
	}
	if s.ID != id || s.UserID != userID || s.AuthMethod != domain.AuthMethodEmailOTP || !s.ExpiresAt.Equal(expires) {
		t.Errorf("session = %+v", s)
	}
	if _, err := sessions.Rotate(ctx, old, uniqueEmail()); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("rotating with the old token: error = %v, want ErrNotFound", err)
	}

	if err := sessions.RevokeByTokenHash(ctx, rotated); err != nil {
		t.Fatalf("RevokeByTokenHash() error = %v", err)
	}
	if _, err := sessions.Rotate(ctx, rotated, uniqueEmail()); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("rotating a revoked session: error = %v, want ErrNotFound", err)
	}
	if err := sessions.RevokeByTokenHash(ctx, "unknown"); err != nil {
		t.Errorf("revoking an unknown token: error = %v, want nil", err)
	}
}

func TestSessionWithoutClientInfoAndExpiry(t *testing.T) {
	db := testDB(t)
	sessions := NewSessionRepository(db)
	ctx := context.Background()
	hash := uniqueEmail()

	_, err := sessions.Create(ctx, domain.NewSession{UserID: newSessionUser(t, db), TokenHash: hash,
		AuthMethod: domain.AuthMethodPassword, ExpiresAt: time.Now().Add(50 * time.Millisecond)})
	if err != nil {
		t.Fatalf("Create() without UA/IP error = %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	if _, err := sessions.Rotate(ctx, hash, uniqueEmail()); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("rotating an expired session: error = %v, want ErrNotFound", err)
	}
}

func TestSessionDatabaseErrors(t *testing.T) {
	sessions := NewSessionRepository(testDB(t))
	if _, err := sessions.Rotate(cancelled(), "a", "b"); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Rotate() error = %v, want a database error", err)
	}
}
