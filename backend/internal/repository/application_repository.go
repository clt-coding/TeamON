package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

type ApplicationRepository struct {
	db DBTX
}

func NewApplicationRepository(db DBTX) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}

// Create saves a PENDING application of the player to an ACTIVE listing; the
// database sets the id and the submission time. Errors:
//   - domain.ErrListingClosed: the listing is not active (anymore);
//   - domain.ErrOwnListing: the player is its captain (applications_not_own_listing);
//   - domain.ErrAlreadyApplied: the player already has a PENDING or ACCEPTED
//     application to it (applications_open_key).
func (r *ApplicationRepository) Create(ctx context.Context, listingID, applicantID string, note *string) (*domain.Application, error) {
	var a domain.Application
	// "select … where status = 'ACTIVE'" inserts nothing for a closed listing,
	// even if it was closed a moment after the service checked it.
	err := r.db.QueryRow(ctx, `
		insert into applications (listing_id, applicant_id, initial_note)
		select l.id, $2, $3
		from listings l
		where l.id = $1 and l.status = 'ACTIVE'
		returning id::text, listing_id::text, applicant_id::text, initial_note, status::text, created_at`,
		listingID, applicantID, note,
	).Scan(&a.ID, &a.ListingID, &a.ApplicantID, &a.Note, &a.Status, &a.CreatedAt)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, domain.ErrListingClosed
	case isCheckViolation(err, "applications_not_own_listing"):
		return nil, domain.ErrOwnListing
	case isUniqueViolation(err, "applications_open_key"):
		return nil, domain.ErrAlreadyApplied
	case err != nil:
		return nil, err
	}
	return &a, nil
}

// HasDiscord reports whether the player saved a Discord username in their
// profile. No profile: false.
func (r *ApplicationRepository) HasDiscord(ctx context.Context, userID string) (bool, error) {
	var has bool
	err := r.db.QueryRow(ctx, `
		select exists (
			select 1 from player_profiles
			where user_id = $1 and discord_tag is not null and btrim(discord_tag) <> ''
		)`, userID).Scan(&has)
	return has, err
}
