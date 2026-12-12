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

// The columns of an application, read by scanApplication.
const applicationColumns = `
	id::text, listing_id::text, applicant_id::text, initial_note, status::text, responded_at, created_at`

func scanApplication(row pgx.Row) (*domain.Application, error) {
	var a domain.Application
	err := row.Scan(&a.ID, &a.ListingID, &a.ApplicantID, &a.Note, &a.Status, &a.RespondedAt, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// Create saves a PENDING application of the player to an ACTIVE listing; the
// database sets the id and the submission time. Errors:
//   - domain.ErrListingClosed: the listing is not active (anymore);
//   - domain.ErrOwnListing: the player is its captain (applications_not_own_listing);
//   - domain.ErrAlreadyApplied: the player already has a PENDING or ACCEPTED
//     application to it (applications_open_key).
func (r *ApplicationRepository) Create(ctx context.Context, listingID, applicantID string, note *string) (*domain.Application, error) {
	// "select … where status = 'ACTIVE'" inserts nothing for a closed listing,
	// even if it was closed a moment after the service checked it.
	a, err := scanApplication(r.db.QueryRow(ctx, `
		insert into applications (listing_id, applicant_id, initial_note)
		select l.id, $2, $3
		from listings l
		where l.id = $1 and l.status = 'ACTIVE'
		returning `+applicationColumns,
		listingID, applicantID, note,
	))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, domain.ErrListingClosed
	case isCheckViolation(err, "applications_not_own_listing"):
		return nil, domain.ErrOwnListing
	case isUniqueViolation(err, "applications_open_key"):
		return nil, domain.ErrAlreadyApplied
	}
	return a, err
}

// GetByID returns an application in any status, or domain.ErrNotFound. id
// must be a UUID (domain.IsUUID).
func (r *ApplicationRepository) GetByID(ctx context.Context, id string) (*domain.Application, error) {
	a, err := scanApplication(r.db.QueryRow(ctx, `
		select `+applicationColumns+`
		from applications
		where id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return a, err
}

// Withdraw sets the applicant's PENDING application to WITHDRAWN.
// domain.ErrAlreadyAnswered when it is not theirs or not PENDING anymore
// (the captain may have answered it a moment ago): an answer is never
// overwritten.
func (r *ApplicationRepository) Withdraw(ctx context.Context, id, applicantID string) (*domain.Application, error) {
	a, err := scanApplication(r.db.QueryRow(ctx, `
		update applications set status = 'WITHDRAWN', responded_at = now()
		where id = $1 and applicant_id = $2 and status = 'PENDING'
		returning `+applicationColumns, id, applicantID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrAlreadyAnswered
	}
	return a, err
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
