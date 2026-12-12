package service

import (
	"context"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// ApplicationStore is what the application service needs from the database
// (implemented by *repository.ApplicationRepository).
type ApplicationStore interface {
	Create(ctx context.Context, listingID, applicantID string, note *string) (*domain.Application, error)
	HasDiscord(ctx context.Context, userID string) (bool, error)
}

// ListingReader reads one listing (implemented by
// *repository.ListingRepository).
type ListingReader interface {
	GetByID(ctx context.Context, id string) (*domain.Listing, error)
}

type ApplicationService struct {
	applications ApplicationStore
	listings     ListingReader
}

func NewApplicationService(applications ApplicationStore, listings ListingReader) *ApplicationService {
	return &ApplicationService{applications: applications, listings: listings}
}

// Apply saves a PENDING application of the signed-in player to a listing.
// Errors: a *domain.FieldError for a too long note, domain.ErrNotFound for
// an unknown listing, domain.ErrOwnListing, domain.ErrListingClosed,
// domain.ErrDiscordRequired (no Discord username in the profile) and
// domain.ErrAlreadyApplied (a PENDING or ACCEPTED application already
// exists). The database checks the last three again, so two requests at
// once can't get around them.
func (s *ApplicationService) Apply(ctx context.Context, userID, listingID string, in domain.ApplicationInput) (*domain.Application, error) {
	clean, err := in.Normalize()
	if err != nil {
		return nil, err
	}
	if !domain.IsUUID(listingID) {
		return nil, domain.ErrNotFound
	}
	l, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		return nil, err
	}
	switch {
	case l.Author.UserID == userID:
		return nil, domain.ErrOwnListing
	case l.Status != domain.ListingActive:
		return nil, domain.ErrListingClosed
	}

	hasDiscord, err := s.applications.HasDiscord(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !hasDiscord {
		return nil, domain.ErrDiscordRequired
	}
	return s.applications.Create(ctx, listingID, userID, clean.Note)
}
