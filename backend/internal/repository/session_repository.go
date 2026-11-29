package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

type SessionRepository struct {
	db DBTX
}

func NewSessionRepository(db DBTX) *SessionRepository {
	return &SessionRepository{db: db}
}

// Create stores a session and returns its ID.
func (r *SessionRepository) Create(ctx context.Context, s domain.NewSession) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		insert into sessions (token_hash, user_id, auth_method, user_agent, ip_address, expires_at)
		values ($1, $2, $3, nullif($4, ''), nullif($5, '')::inet, $6)
		returning id::text`,
		s.TokenHash, s.UserID, string(s.AuthMethod), s.UserAgent, s.IPAddress, s.ExpiresAt).Scan(&id)
	return id, err
}

// Rotate swaps the refresh token of an active session for a new one and
// returns the session. The old token stops working. It returns
// domain.ErrNotFound if the old token is unknown, revoked or expired.
func (r *SessionRepository) Rotate(ctx context.Context, oldHash, newHash string) (*domain.Session, error) {
	var s domain.Session
	var method string
	err := r.db.QueryRow(ctx, `
		update sessions
		set token_hash = $2, last_used_at = now()
		where token_hash = $1 and revoked_at is null and expires_at > now()
		returning id::text, user_id::text, auth_method::text, expires_at`,
		oldHash, newHash).Scan(&s.ID, &s.UserID, &method, &s.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	s.AuthMethod = domain.AuthMethod(method)
	return &s, nil
}

// RevokeByTokenHash signs a session out. Unknown or already revoked tokens
// are ignored.
func (r *SessionRepository) RevokeByTokenHash(ctx context.Context, tokenHash string) error {
	_, err := r.db.Exec(ctx, `
		update sessions set revoked_at = now()
		where token_hash = $1 and revoked_at is null`, tokenHash)
	return err
}
