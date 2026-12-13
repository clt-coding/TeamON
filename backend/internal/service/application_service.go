package service

import (
	"context"
	"errors"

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
	Decide(ctx context.Context, id, captainID, status string) (*domain.Application, error)
	Contact(ctx context.Context, userID string) (*domain.Contact, error)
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

// Decide saves the captain's answer, ACCEPTED or REJECTED, to a pending
// application of their listing. Errors: a *domain.FieldError for another
// status, domain.ErrNotFound for an unknown or malformed id,
// domain.ErrNotAuthor when the listing isn't theirs, domain.ErrWithdrawn when
// the player withdrew it and domain.ErrAlreadyAnswered when it was already
// answered. The existing status always stays.
func (s *ApplicationService) Decide(ctx context.Context, userID, id, status string) (*domain.Application, error) {
	decision, err := domain.ParseDecision(status)
	if err != nil {
		return nil, err
	}
	a, err := s.withListing(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Listing.Author.UserID != userID {
		return nil, domain.ErrNotAuthor
	}
	if err := notPending(a.Status); err != nil {
		return nil, err
	}

	decided, err := s.applications.Decide(ctx, id, userID, decision)
	if errors.Is(err, domain.ErrAlreadyAnswered) {
		// Answered or withdrawn a moment ago: say which.
		if now, getErr := s.applications.GetByID(ctx, id); getErr == nil {
			if e := notPending(now.Status); e != nil {
				return nil, e
			}
		}
	}
	return decided, err
}

// Contact returns the other side of an ACCEPTED application, with their
// Discord username: the applicant's for the captain, the captain's for the
// applicant. Errors: domain.ErrNotFound for an unknown or malformed id,
// domain.ErrNotParticipant for anyone else and domain.ErrNotAccepted while
// the application isn't accepted.
func (s *ApplicationService) Contact(ctx context.Context, userID, id string) (*domain.Contact, error) {
	a, err := s.withListing(ctx, id)
	if err != nil {
		return nil, err
	}
	var other string
	switch userID {
	case a.ApplicantID:
		other = a.Listing.Author.UserID
	case a.Listing.Author.UserID:
		other = a.ApplicantID
	default:
		return nil, domain.ErrNotParticipant
	}
	if a.Status != domain.ApplicationAccepted {
		return nil, domain.ErrNotAccepted
	}
	return s.applications.Contact(ctx, other)
}

// withListing returns an application with its listing (for the captain's id).
func (s *ApplicationService) withListing(ctx context.Context, id string) (*domain.Application, error) {
	if !domain.IsUUID(id) {
		return nil, domain.ErrNotFound
	}
	a, err := s.applications.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Listing, err = s.listings.GetByID(ctx, a.ListingID); err != nil {
		return nil, err
	}
	return a, nil
}

// notPending is the error for an application that can't be answered anymore.
func notPending(status string) error {
	switch status {
	case domain.ApplicationPending:
		return nil
	case domain.ApplicationWithdrawn:
		return domain.ErrWithdrawn
	default:
		return domain.ErrAlreadyAnswered
	}
}
