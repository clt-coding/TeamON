package service

import (
	"context"
	"errors"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// ProfileStore is what the profile service needs from the database
// (implemented by *repository.ProfileRepository).
type ProfileStore interface {
	GetByUserID(ctx context.Context, userID string) (*domain.Profile, error)
	GetPublicByUsername(ctx context.Context, username string) (*domain.Profile, error)
	Upsert(ctx context.Context, userID string, in domain.ProfileInput) (*domain.Profile, error)
}

type ProfileService struct {
	profiles ProfileStore
}

func NewProfileService(profiles ProfileStore) *ProfileService {
	return &ProfileService{profiles: profiles}
}

// GetOwn returns the signed-in player's profile, including the Discord tag
// and the birth date.
// domain.ErrNotFound means they haven't saved a profile yet.
func (s *ProfileService) GetOwn(ctx context.Context, userID string) (*domain.Profile, error) {
	return s.profiles.GetByUserID(ctx, userID)
}

// UpdateOwn validates the signed-in player's profile and saves it, replacing
// every field (the first save creates it). An invalid field returns a
// *domain.FieldError.
func (s *ProfileService) UpdateOwn(ctx context.Context, userID string, in domain.ProfileInput) (*domain.Profile, error) {
	clean, err := in.Normalize()
	if err != nil {
		return nil, err
	}
	// A saved Discord username can be changed but not removed: captains and
	// accepted players must be able to reach each other.
	if clean.DiscordTag == nil {
		current, err := s.profiles.GetByUserID(ctx, userID)
		switch {
		case err == nil && current.DiscordTag != nil:
			return nil, &domain.FieldError{Field: "discord", Message: "can be changed, but not removed"}
		case err != nil && !errors.Is(err, domain.ErrNotFound):
			return nil, err
		}
	}
	return s.profiles.Upsert(ctx, userID, clean)
}

// GetPublic returns a player's profile by username (in any case), without the
// Discord tag and the birth date. domain.ErrNotFound when there is no such player or they have
// no profile yet.
func (s *ProfileService) GetPublic(ctx context.Context, username string) (*domain.Profile, error) {
	name, err := domain.ValidateUsername(username)
	if err != nil {
		return nil, domain.ErrNotFound // can't exist, so skip the database
	}
	p, err := s.profiles.GetPublicByUsername(ctx, name)
	if err != nil {
		return nil, err
	}
	p.DiscordTag, p.BirthDate = nil, nil // never public, even if the store returned them
	return p, nil
}
