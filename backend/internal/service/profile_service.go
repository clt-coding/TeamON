package service

import (
	"context"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// ProfileStore is what the profile service needs from the database
type ProfileStore interface {
	GetByUserID(ctx context.Context, userID string) (*domain.Profile, error)
}

type ProfileService struct {
	profiles ProfileStore
}

func NewProfileService(profiles ProfileStore) *ProfileService {
	return &ProfileService{profiles: profiles}
}

// GetOwn returns the signed-in player's profile, including the Discord tag.
// domain.ErrNotFound means they haven't saved a profile yet.
func (s *ProfileService) GetOwn(ctx context.Context, userID string) (*domain.Profile, error) {
	return s.profiles.GetByUserID(ctx, userID)
}
