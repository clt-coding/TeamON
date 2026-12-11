package service

import (
	"context"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// PresenceStore is what the presence service needs from the database
// (implemented by *repository.PresenceRepository).
type PresenceStore interface {
	Heartbeat(ctx context.Context, userID string, idle bool) (domain.Presence, error)
	SetStatus(ctx context.Context, userID, status string) (domain.Presence, error)
}

type PresenceService struct {
	presence PresenceStore
}

func NewPresenceService(presence PresenceStore) *PresenceService {
	return &PresenceService{presence: presence}
}

// Heartbeat keeps the signed-in player online for the next minutes. idle
// means they haven't done anything in the app for a while.
func (s *PresenceService) Heartbeat(ctx context.Context, userID string, idle bool) (domain.Presence, error) {
	return s.presence.Heartbeat(ctx, userID, idle)
}

// SetStatus saves the status the player picked. An unknown status returns a
// *domain.FieldError.
func (s *PresenceService) SetStatus(ctx context.Context, userID, status string) (domain.Presence, error) {
	clean, err := domain.ParsePresenceStatus(status)
	if err != nil {
		return domain.Presence{}, err
	}
	return s.presence.SetStatus(ctx, userID, clean)
}
