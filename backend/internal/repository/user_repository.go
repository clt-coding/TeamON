package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

type UserRepository struct {
	db DBTX
}

func NewUserRepository(db DBTX) *UserRepository {
	return &UserRepository{db: db}
}

const userColumns = `id::text, email, username, role::text, email_verified_at, registration_completed_at, created_at`

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	var role string
	err := row.Scan(&u.ID, &u.Email, &u.Username, &role, &u.EmailVerifiedAt, &u.RegistrationCompletedAt, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.Role = domain.Role(role)
	return &u, nil
}

// UpsertVerified returns the user with this email, creating the account if
// it doesn't exist, and marks the email as verified. Safe to call twice at
// once for the same email.
func (r *UserRepository) UpsertVerified(ctx context.Context, email string) (*domain.User, error) {
	return scanUser(r.db.QueryRow(ctx, `
		insert into users (email, email_verified_at)
		values ($1, now())
		on conflict (email) do update
		  set email_verified_at = coalesce(users.email_verified_at, excluded.email_verified_at)
		returning `+userColumns, email))
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return scanUser(r.db.QueryRow(ctx, `select `+userColumns+` from users where id = $1`, id))
}

// CompleteRegistration sets the username and password of a user who hasn't
// finished signing up yet. A birth date, if given, starts their profile (the
// rest of it stays at the defaults), all or nothing. It must already be valid
// (domain.ValidateBirthDate).
func (r *UserRepository) CompleteRegistration(ctx context.Context, id, username, passwordHash string, birthDate *string) (*domain.User, error) {
	user, err := scanUser(r.db.QueryRow(ctx, `
		with done as (
			update users
			set username = $2,
			    password_hash = $3,
			    password_changed_at = now(),
			    registration_completed_at = now()
			where id = $1 and registration_completed_at is null
			returning *
		), profile as (
			insert into player_profiles (user_id, birth_date)
			select id, $4::date from done where $4::date is not null
			on conflict (user_id) do update set birth_date = excluded.birth_date
		)
		select `+userColumns+` from done`, id, username, passwordHash, birthDate))

	switch {
	case isUniqueViolation(err, "users_username_key"):
		return nil, domain.ErrUsernameTaken
	case errors.Is(err, domain.ErrNotFound):
		// Either no such user, or the registration is already complete.
		if _, getErr := r.GetByID(ctx, id); getErr != nil {
			return nil, getErr
		}
		return nil, domain.ErrRegistrationComplete
	}
	return user, err
}

// GetLoginByEmail returns the user with this email together with the
// password hash and lockout state.
func (r *UserRepository) GetLoginByEmail(ctx context.Context, email string) (*domain.LoginRecord, error) {
	var rec domain.LoginRecord
	var u domain.User
	var role string
	err := r.db.QueryRow(ctx, `
		select `+userColumns+`, password_hash, locked_until
		from users where email = $1`, email).
		Scan(&u.ID, &u.Email, &u.Username, &role, &u.EmailVerifiedAt, &u.RegistrationCompletedAt, &u.CreatedAt,
			&rec.PasswordHash, &rec.LockedUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.Role = domain.Role(role)
	rec.User = &u
	return &rec, nil
}

// RecordFailedLogin counts a wrong password. On the maxAttempts-th failure
// the account is locked for lockFor and the counter starts over, so the user
// gets maxAttempts new tries after the lock ends.
func (r *UserRepository) RecordFailedLogin(ctx context.Context, id string, maxAttempts int, lockFor time.Duration) error {
	_, err := r.db.Exec(ctx, `
		update users set
		  locked_until = case when failed_login_attempts + 1 >= $2
		                      then now() + $3 * interval '1 second' else locked_until end,
		  failed_login_attempts = case when failed_login_attempts + 1 >= $2
		                               then 0 else failed_login_attempts + 1 end
		where id = $1`, id, maxAttempts, int(lockFor.Seconds()))
	return err
}

// Delete removes a user for good. Everything that belongs to them goes with
// the row (profile with the Discord tag, avatar, sessions, listings,
// applications, chat messages…: on delete cascade). Sign-in codes are linked
// only by email, so they are deleted here too, in the same statement.
// Deleting a user who is already gone is not an error.
func (r *UserRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `
		with deleted as (
			delete from users where id = $1 returning email
		)
		delete from otp_codes where email in (select email from deleted)`, id)
	return err
}

// RecordSuccessfulLogin sets last_login_at and clears failed attempts and any
// lock. Signing in with an email code also proves the account is the user's,
// so it unlocks password sign-in too.
func (r *UserRepository) RecordSuccessfulLogin(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `
		update users
		set last_login_at = now(), failed_login_attempts = 0, locked_until = null
		where id = $1`, id)
	return err
}
