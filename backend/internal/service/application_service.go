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
	GetByID(ctx context.Context, id string) (*domain.Application, error)
	Withdraw(ctx context.Context, id, applicantID string) (*domain.Application, error)
	ListByApplicant(ctx context.Context, applicantID string, statuses []string) ([]domain.Application, error)
	ListByListing(ctx context.Context, listingID string, statuses []string) ([]domain.Application, error)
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

// Withdraw sets the player's own PENDING application to WITHDRAWN, so it is
// no longer waiting for the captain. Withdrawing a withdrawn application
// returns it unchanged. Errors: domain.ErrNotFound for an unknown or
// malformed id, domain.ErrNotApplicant for someone else's application and
// domain.ErrAlreadyAnswered when the captain has already accepted or
// rejected it (the answer stays).
func (s *ApplicationService) Withdraw(ctx context.Context, userID, id string) (*domain.Application, error) {
	if !domain.IsUUID(id) {
		return nil, domain.ErrNotFound
	}
	a, err := s.applications.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	switch {
	case a.ApplicantID != userID:
		return nil, domain.ErrNotApplicant
	case a.Status == domain.ApplicationWithdrawn:
		return a, nil
	case a.Status != domain.ApplicationPending:
		return nil, domain.ErrAlreadyAnswered
	}
	return s.applications.Withdraw(ctx, id, userID)
}

// ListMine lists the player's own applications, each with its listing,
// newest first. Without a status filter every status is listed, so the
// player can see how each one ended. An invalid status is a
// *domain.FieldError.
func (s *ApplicationService) ListMine(ctx context.Context, userID string, status []string) ([]domain.Application, error) {
	statuses, err := domain.ParseApplicationStatuses(status, domain.AllApplicationStatuses())
	if err != nil {
		return nil, err
	}
	return s.applications.ListByApplicant(ctx, userID, statuses)
}

// ListForListing lists the applications to the player's own listing, each
// with the applicant's public profile (no Discord), newest first. Without
// a status filter withdrawn ones are left out. Errors: domain.ErrNotFound for
// an unknown or malformed listing id, domain.ErrNotAuthor for someone else's
// listing and a *domain.FieldError for an invalid status.
func (s *ApplicationService) ListForListing(ctx context.Context, userID, listingID string, status []string) ([]domain.Application, error) {
	statuses, err := domain.ParseApplicationStatuses(status,
		[]string{domain.ApplicationPending, domain.ApplicationAccepted, domain.ApplicationRejected})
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
	if l.Author.UserID != userID {
		return nil, domain.ErrNotAuthor
	}
	return s.applications.ListByListing(ctx, listingID, statuses)
}
