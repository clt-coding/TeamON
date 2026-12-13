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

// The columns of an application ("applications ap"; "a" is the avatar of
// the profile columns).
const applicationColumns = `
	ap.id::text, ap.listing_id::text, ap.applicant_id::text, ap.initial_note, ap.status::text,
	ap.responded_at, ap.created_at`

// applicationDest returns where to scan applicationColumns.
func applicationDest(a *domain.Application) []any {
	return []any{&a.ID, &a.ListingID, &a.ApplicantID, &a.Note, &a.Status, &a.RespondedAt, &a.CreatedAt}
}

func scanApplication(row pgx.Row) (*domain.Application, error) {
	var a domain.Application
	if err := row.Scan(applicationDest(&a)...); err != nil {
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
		insert into applications as ap (listing_id, applicant_id, initial_note)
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
		from applications ap
		where ap.id = $1`, id))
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
		update applications as ap set status = 'WITHDRAWN', responded_at = now()
		where ap.id = $1 and ap.applicant_id = $2 and ap.status = 'PENDING'
		returning `+applicationColumns, id, applicantID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrAlreadyAnswered
	}
	return a, err
}

// Decide saves the captain's answer (ACCEPTED or REJECTED) to a PENDING
// application of their listing and records when it was given.
// domain.ErrAlreadyAnswered when there is no such pending application of
// theirs (it was answered or withdrawn a moment ago): an existing status is
// never overwritten.
func (r *ApplicationRepository) Decide(ctx context.Context, id, captainID, status string) (*domain.Application, error) {
	a, err := scanApplication(r.db.QueryRow(ctx, `
		update applications as ap set status = $3::application_status, responded_at = now()
		where ap.id = $1 and ap.status = 'PENDING'
		  and exists (select 1 from listings l where l.id = ap.listing_id and l.captain_id = $2)
		returning `+applicationColumns, id, captainID, status))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrAlreadyAnswered
	}
	return a, err
}

// Contact returns a player's username and the Discord username saved in
// their profile (nil without one). Only for the other side of an ACCEPTED
// application: the service checks it. domain.ErrNotFound for an unknown user.
func (r *ApplicationRepository) Contact(ctx context.Context, userID string) (*domain.Contact, error) {
	var c domain.Contact
	err := r.db.QueryRow(ctx, `
		select u.id::text, u.username, p.discord_tag
		from users u
		left join player_profiles p on p.user_id = u.id
		where u.id = $1`, userID).Scan(&c.UserID, &c.Username, &c.Discord)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// ListByApplicant returns the player's applications in the given statuses,
// newest first, each with its listing (the author's public profile, never
// the Discord tag).
func (r *ApplicationRepository) ListByApplicant(ctx context.Context, applicantID string, statuses []string) ([]domain.Application, error) {
	rows, _ := r.db.Query(ctx, `
		select `+applicationColumns+`, `+listingColumns+`
		from applications ap
		join listings l on l.id = ap.listing_id`+listingJoins+`
		where ap.applicant_id = $1 and ap.status = any($2::application_status[])
		order by ap.created_at desc, ap.id desc`, applicantID, statuses)
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Application, error) {
		var a domain.Application
		var l domain.Listing
		err := row.Scan(append(applicationDest(&a), listingDest(&l)...)...)
		a.Listing = &l
		return a, err
	})
}

// ListByListing returns the applications to a listing in the given statuses,
// newest first, each with the applicant's public profile (never the Discord
// tag). It doesn't check who asks: the service does.
func (r *ApplicationRepository) ListByListing(ctx context.Context, listingID string, statuses []string) ([]domain.Application, error) {
	rows, _ := r.db.Query(ctx, `
		select `+applicationColumns+`, `+publicProfileColumns+`
		from applications ap
		join player_profiles p on p.user_id = ap.applicant_id`+profileJoins+`
		where ap.listing_id = $1 and ap.status = any($2::application_status[])
		order by ap.created_at desc, ap.id desc`, listingID, statuses)
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Application, error) {
		var a domain.Application
		var p domain.Profile
		err := row.Scan(append(applicationDest(&a), profileDest(&p)...)...)
		a.Applicant = &p
		return a, err
	})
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
