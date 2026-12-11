package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// A player counts as online for this long after a heartbeat. The frontend
// sends one about every minute, and browsers slow timers down in background
// tabs, so one late or lost heartbeat must not show the player offline.
const onlineFor = `interval '150 seconds'`

// Columns of domain.Presence, from users u.
const presenceColumns = `
	u.presence_status::text, u.is_idle, coalesce(u.last_seen_at > now() - ` + onlineFor + `, false)`

// presenceDest returns where to scan presenceColumns.
func presenceDest(p *domain.Presence) []any {
	return []any{&p.Chosen, &p.Idle, &p.Connected}
}

type PresenceRepository struct {
	db DBTX
}

func NewPresenceRepository(db DBTX) *PresenceRepository {
	return &PresenceRepository{db: db}
}

// Heartbeat records that the user's app is open, and whether the user is
// idle. domain.ErrNotFound when the user doesn't exist.
func (r *PresenceRepository) Heartbeat(ctx context.Context, userID string, idle bool) (domain.Presence, error) {
	return scanPresence(r.db.QueryRow(ctx, `
		update users u set last_seen_at = now(), is_idle = $2
		where u.id = $1
		returning `+presenceColumns, userID, idle))
}

// SetStatus saves the status the user picked (domain.ParsePresenceStatus).
// domain.ErrNotFound when the user doesn't exist.
func (r *PresenceRepository) SetStatus(ctx context.Context, userID, status string) (domain.Presence, error) {
	return scanPresence(r.db.QueryRow(ctx, `
		update users u set presence_status = $2::presence_status
		where u.id = $1
		returning `+presenceColumns, userID, status))
}

func scanPresence(row scanner) (domain.Presence, error) {
	var p domain.Presence
	err := row.Scan(presenceDest(&p)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Presence{}, domain.ErrNotFound
	}
	return p, err
}
