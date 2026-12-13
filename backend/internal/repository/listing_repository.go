package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

type ListingRepository struct {
	db DBTX
}

func NewListingRepository(db DBTX) *ListingRepository {
	return &ListingRepository{db: db}
}

// A listing and its author's public profile (never the Discord tag).
const listingColumns = `
	l.id::text, l.listing_type::text, l.title, l.description, l.needed_roles::text[], l.slots,
	l.game_modes::text[], l.min_rank::text, l.max_rank::text, l.required_languages,
	l.commitment_type::text, l.voice_required, l.status::text, l.closed_at, l.created_at,
	l.updated_at, ` + publicProfileColumns

// The tables of listingColumns, after "from listings l" (or a CTE named l).
const listingJoins = `
	join player_profiles p on p.user_id = l.captain_id` + profileJoins

// listingDest returns where to scan listingColumns.
func listingDest(l *domain.Listing) []any {
	return append([]any{
		&l.ID, &l.Type, &l.Title, &l.Description, &l.Roles, &l.Slots,
		&l.GameModes, &l.MinRank, &l.MaxRank, &l.Languages,
		&l.Commitment, &l.VoiceRequired, &l.Status, &l.ClosedAt, &l.CreatedAt,
		&l.UpdatedAt,
	}, profileDest(&l.Author)...)
}

func scanListing(row scanner) (domain.Listing, error) {
	var l domain.Listing
	err := row.Scan(listingDest(&l)...)
	return l, err
}

// oneListing reads a single listing; no row is domain.ErrNotFound.
func oneListing(row pgx.Row) (*domain.Listing, error) {
	l, err := scanListing(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

// Create posts a listing (normalized input). The database checks that the
// captain has a profile and fewer than domain.MaxActiveListings active
// listings: domain.ErrProfileRequired / domain.ErrTooManyListings.
func (r *ListingRepository) Create(ctx context.Context, captainID string, in domain.ListingInput) (*domain.Listing, error) {
	l, err := oneListing(r.db.QueryRow(ctx, `
		with l as (
			insert into listings (
				captain_id, listing_type, title, description, needed_roles, slots, game_modes,
				min_rank, max_rank, required_languages, commitment_type, voice_required)
			values (
				$1, $2::listing_type, $3, $4, coalesce($5::text[], '{}')::lol_position[], $6,
				coalesce($7::text[], '{}')::lol_game_mode[], $8::lol_rank, $9::lol_rank,
				coalesce($10::text[], '{}'), $11::commitment_type, $12)
			returning *
		)
		select `+listingColumns+`
		from l`+listingJoins,
		captainID, in.Type, in.Title, in.Description, in.Roles, in.Slots, in.GameModes,
		in.MinRank, in.MaxRank, in.Languages, in.Commitment, in.VoiceRequired,
	))
	switch {
	case isCheckViolation(err, "listings_captain_has_profile"):
		return nil, domain.ErrProfileRequired
	case isCheckViolation(err, "listings_active_limit"):
		return nil, domain.ErrTooManyListings
	}
	return l, err
}

// ProfileStatus reports whether the player saved a profile and a Discord
// username in it (both are needed to post a listing).
func (r *ListingRepository) ProfileStatus(ctx context.Context, userID string) (hasProfile, hasDiscord bool, err error) {
	err = r.db.QueryRow(ctx, `
		select true, coalesce(btrim(discord_tag) <> '', false)
		from player_profiles
		where user_id = $1`, userID).Scan(&hasProfile, &hasDiscord)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	return hasProfile, hasDiscord, err
}

// GetByID returns a listing in any status, or domain.ErrNotFound. id must be
// a UUID (domain.IsUUID).
func (r *ListingRepository) GetByID(ctx context.Context, id string) (*domain.Listing, error) {
	return oneListing(r.db.QueryRow(ctx, `
		select `+listingColumns+`
		from listings l`+listingJoins+`
		where l.id = $1`, id))
}

// Update replaces the fields of an ACTIVE listing of the captain.
// domain.ErrNotFound when there is no such active listing of theirs.
func (r *ListingRepository) Update(ctx context.Context, id, captainID string, in domain.ListingInput) (*domain.Listing, error) {
	return oneListing(r.db.QueryRow(ctx, `
		with l as (
			update listings set
				listing_type       = $3::listing_type,
				title              = $4,
				description        = $5,
				needed_roles       = coalesce($6::text[], '{}')::lol_position[],
				slots              = $7,
				game_modes         = coalesce($8::text[], '{}')::lol_game_mode[],
				min_rank           = $9::lol_rank,
				max_rank           = $10::lol_rank,
				required_languages = coalesce($11::text[], '{}'),
				commitment_type    = $12::commitment_type,
				voice_required     = $13
			where id = $1 and captain_id = $2 and status = 'ACTIVE'
			returning *
		)
		select `+listingColumns+`
		from l`+listingJoins,
		id, captainID, in.Type, in.Title, in.Description, in.Roles, in.Slots, in.GameModes,
		in.MinRank, in.MaxRank, in.Languages, in.Commitment, in.VoiceRequired,
	))
}

// Close closes an ACTIVE listing of the captain. domain.ErrNotFound when
// there is no such active listing of theirs.
func (r *ListingRepository) Close(ctx context.Context, id, captainID string) (*domain.Listing, error) {
	return oneListing(r.db.QueryRow(ctx, `
		with l as (
			update listings set status = 'CLOSED', closed_at = now()
			where id = $1 and captain_id = $2 and status = 'ACTIVE'
			returning *
		)
		select `+listingColumns+`
		from l`+listingJoins, id, captainID))
}

// Delete removes a listing; the database removes its applications and their
// chats with it (on delete cascade). It doesn't check who asks: the service
// does (the captain or an admin). domain.ErrNotFound for an unknown id.
func (r *ListingRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `delete from listings where id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// List returns up to f.Limit listings matching the filter, newest first
// (oldest first with f.Oldest), after f.After. The query is built only from
// fixed strings; every value is a parameter.
func (r *ListingRepository) List(ctx context.Context, f domain.ListingFilter) ([]domain.Listing, error) {
	var where []string
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}

	where = append(where, "l.status = any("+arg(f.Statuses)+"::listing_status[])")
	if f.Type != "" {
		where = append(where, "l.listing_type = "+arg(f.Type)+"::listing_type")
	}
	if len(f.GameModes) > 0 {
		where = append(where, "l.game_modes && "+arg(f.GameModes)+"::lol_game_mode[]")
	}
	if len(f.Roles) > 0 {
		where = append(where, "l.needed_roles && "+arg(f.Roles)+"::lol_position[]")
	}
	if f.MinRank != "" {
		where = append(where, "p.rank_tier >= "+arg(f.MinRank)+"::lol_rank")
	}
	if f.MaxRank != "" {
		where = append(where, "p.rank_tier <= "+arg(f.MaxRank)+"::lol_rank")
	}
	if f.Language != "" {
		lang := arg([]string{f.Language})
		where = append(where, "(p.languages @> "+lang+"::text[] or l.required_languages @> "+lang+"::text[])")
	}
	if f.VoiceRequired != nil {
		where = append(where, "l.voice_required = "+arg(*f.VoiceRequired))
	}
	if len(f.Champions) > 0 {
		lower := make([]string, len(f.Champions))
		for i, c := range f.Champions {
			lower[i] = strings.ToLower(c)
		}
		where = append(where, "exists (select 1 from unnest(p.favorite_champions) c where lower(c) = any("+arg(lower)+"::text[]))")
	}
	if f.Query != "" {
		q := arg("%" + escapeLike(f.Query) + "%")
		where = append(where, "(l.title ilike "+q+" or l.description ilike "+q+" or u.username ilike "+q+")")
	}
	if f.Author != "" {
		where = append(where, "lower(u.username) = lower("+arg(f.Author)+")")
	}
	if f.AuthorID != "" {
		where = append(where, "l.captain_id = "+arg(f.AuthorID))
	}

	order, after := "desc", "<"
	if f.Oldest {
		order, after = "asc", ">"
	}
	if f.After != nil {
		where = append(where, "(l.created_at, l.id) "+after+" ("+arg(f.After.CreatedAt)+", "+arg(f.After.ID)+"::uuid)")
	}

	rows, _ := r.db.Query(ctx, `
		select `+listingColumns+`
		from listings l`+listingJoins+`
		where `+strings.Join(where, " and ")+`
		order by l.created_at `+order+`, l.id `+order+`
		limit `+arg(f.Limit), args...)
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Listing, error) {
		return scanListing(row)
	})
}

// escapeLike makes s match literally inside a LIKE pattern.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
