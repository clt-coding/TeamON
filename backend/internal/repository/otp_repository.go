package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

type OTPRepository struct {
	db DBTX
}

func NewOTPRepository(db DBTX) *OTPRepository {
	return &OTPRepository{db: db}
}

// CountSince returns how many codes were requested for an email and purpose
// since the given time (for rate limiting).
func (r *OTPRepository) CountSince(ctx context.Context, email string, purpose domain.OTPPurpose, since time.Time) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `
		select count(*) from otp_codes
		where email = $1 and purpose = $2 and created_at >= $3`,
		email, string(purpose), since).Scan(&n)
	return n, err
}

// CountByIPSince returns how many codes one IP address requested since the
// given time (for rate limiting).
func (r *OTPRepository) CountByIPSince(ctx context.Context, ip string, since time.Time) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `
		select count(*) from otp_codes
		where ip_address = $1::inet and created_at >= $2`,
		ip, since).Scan(&n)
	return n, err
}

// Create stores a new code, invalidates the earlier unused codes for the
// same email and purpose (so only the newest code works) and returns its ID.
func (r *OTPRepository) Create(ctx context.Context, otp domain.NewOTP) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		with invalidated as (
		  update otp_codes set used_at = now()
		  where email = $1 and purpose = $2 and used_at is null
		)
		insert into otp_codes (email, purpose, code_hash, ip_address, expires_at)
		values ($1, $2, $3, nullif($4, '')::inet, $5)
		returning id::text`,
		otp.Email, string(otp.Purpose), otp.CodeHash, otp.IPAddress, otp.ExpiresAt).Scan(&id)
	return id, err
}

// Delete removes a code, e.g. one whose email could not be sent, so it
// doesn't count towards the rate limits.
func (r *OTPRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `delete from otp_codes where id = $1`, id)
	return err
}

// ReserveAttempt takes the newest usable code for an email and purpose and
// counts one attempt on it, all in one statement, so parallel guesses can't
// go over maxAttempts. It returns domain.ErrNotFound when there is no usable
// code (none, expired, used, or out of attempts).
func (r *OTPRepository) ReserveAttempt(ctx context.Context, email string, purpose domain.OTPPurpose, maxAttempts int) (*domain.OTPCode, error) {
	var otp domain.OTPCode
	err := r.db.QueryRow(ctx, `
		update otp_codes set attempts = attempts + 1
		where id = (
		  select id from otp_codes
		  where email = $1 and purpose = $2 and used_at is null and expires_at > now()
		  order by created_at desc
		  limit 1
		)
		and attempts < $3
		returning id::text, code_hash, attempts`,
		email, string(purpose), maxAttempts).Scan(&otp.ID, &otp.CodeHash, &otp.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &otp, nil
}

// HasExhaustedCode reports whether the newest unexpired code ran out of
// attempts (to tell "request a new code" apart from "wrong code").
func (r *OTPRepository) HasExhaustedCode(ctx context.Context, email string, purpose domain.OTPPurpose, maxAttempts int) (bool, error) {
	var exhausted bool
	err := r.db.QueryRow(ctx, `
		select exists (
		  select 1 from otp_codes
		  where email = $1 and purpose = $2 and used_at is null
		    and expires_at > now() and attempts >= $3
		)`,
		email, string(purpose), maxAttempts).Scan(&exhausted)
	return exhausted, err
}

// MarkUsed marks a code as used. It returns false if it was already used
// (e.g. two requests with the same code at once).
func (r *OTPRepository) MarkUsed(ctx context.Context, id string) (bool, error) {
	tag, err := r.db.Exec(ctx, `update otp_codes set used_at = now() where id = $1 and used_at is null`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
