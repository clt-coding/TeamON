package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

type ProfileRepository struct {
	db DBTX
}

func NewProfileRepository(db DBTX) *ProfileRepository {
	return &ProfileRepository{db: db}
}

// Columns after the private ones, in the order profileDest reads them.
const profileTailColumns = `
	p.riot_id, p.country_code, p.rank_tier::text, p.rank_division, p.preferred_roles::text[],
	p.languages, p.gender::text, date_part('year', age(p.birth_date))::int, p.years_playing, p.voice_chat_pref::text,
	p.play_style::text, p.looking_now, p.bio, p.favorite_champions, p.interests,
	a.id::text, p.created_at, p.updated_at,` + presenceColumns

const (
	// The owner's view, with the Discord tag and the birth date.
	ownProfileColumns = `p.user_id::text, u.username, p.discord_tag, to_char(p.birth_date, 'YYYY-MM-DD'),` + profileTailColumns
	// Everyone else's view: the Discord tag and the birth date are never read.
	publicProfileColumns = `p.user_id::text, u.username, null::text, null::text,` + profileTailColumns
)

// The tables of the profile columns, after "from player_profiles p".
const profileJoins = `
	join users u on u.id = p.user_id
	left join avatars a on a.user_id = p.user_id`

type scanner interface {
	Scan(dest ...any) error
}

// profileDest returns where to scan the profile columns.
func profileDest(p *domain.Profile) []any {
	return append([]any{
		&p.UserID, &p.Username, &p.DiscordTag, &p.BirthDate,
		&p.RiotID, &p.CountryCode, &p.RankTier, &p.RankDivision, &p.Positions,
		&p.Languages, &p.Gender, &p.Age, &p.YearsPlaying, &p.VoiceChatPref,
		&p.PlayStyle, &p.LookingNow, &p.Bio, &p.FavoriteChampions, &p.Interests,
		&p.AvatarID, &p.CreatedAt, &p.UpdatedAt,
	}, presenceDest(&p.Presence)...)
}

func scanProfile(row scanner) (*domain.Profile, error) {
	var p domain.Profile
	err := row.Scan(profileDest(&p)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetByUserID returns the profile of a user, or domain.ErrNotFound.
func (r *ProfileRepository) GetByUserID(ctx context.Context, userID string) (*domain.Profile, error) {
	return scanProfile(r.db.QueryRow(ctx, `
		select `+ownProfileColumns+`
		from player_profiles p`+profileJoins+`
		where p.user_id = $1`, userID))
}

// GetPublicByUsername returns the profile of a registered player, found by
// username in any case ("Nyxie" = "nyxie"), without the Discord tag and the birth date.
// domain.ErrNotFound when there is no such player or they have no profile.
func (r *ProfileRepository) GetPublicByUsername(ctx context.Context, username string) (*domain.Profile, error) {
	return scanProfile(r.db.QueryRow(ctx, `
		select `+publicProfileColumns+`
		from player_profiles p`+profileJoins+`
		where lower(u.username) = lower($1)
		  and u.registration_completed_at is not null`, username))
}

// Upsert creates or replaces the profile of a user and returns it as saved.
// The input must already be normalized (domain.ProfileInput.Normalize).
// domain.ErrNotFound when the user doesn't exist (e.g. deleted meanwhile).
func (r *ProfileRepository) Upsert(ctx context.Context, userID string, in domain.ProfileInput) (*domain.Profile, error) {
	p, err := scanProfile(r.db.QueryRow(ctx, `
		with saved as (
			insert into player_profiles (
				user_id, discord_tag, riot_id, country_code, rank_tier, rank_division,
				preferred_roles, languages, gender, birth_date, years_playing,
				voice_chat_pref, play_style, looking_now, bio, favorite_champions, interests)
			values (
				$1, $2, $3, $4, $5::lol_rank, $6,
				coalesce($7::text[], '{}')::lol_position[], coalesce($8::text[], '{}'), $9::gender_type, $10::date, $11,
				$12::voice_pref, $13::play_style, $14, $15, coalesce($16::text[], '{}'), coalesce($17::text[], '{}'))
			on conflict (user_id) do update set
				discord_tag        = excluded.discord_tag,
				riot_id            = excluded.riot_id,
				country_code       = excluded.country_code,
				rank_tier          = excluded.rank_tier,
				rank_division      = excluded.rank_division,
				preferred_roles    = excluded.preferred_roles,
				languages          = excluded.languages,
				gender             = excluded.gender,
				birth_date         = excluded.birth_date,
				years_playing      = excluded.years_playing,
				voice_chat_pref    = excluded.voice_chat_pref,
				play_style         = excluded.play_style,
				looking_now        = excluded.looking_now,
				bio                = excluded.bio,
				favorite_champions = excluded.favorite_champions,
				interests          = excluded.interests
			returning *
		)
		select `+ownProfileColumns+`
		from saved p`+profileJoins,
		userID, in.DiscordTag, in.RiotID, in.CountryCode, in.RankTier, in.RankDivision,
		in.Positions, in.Languages, in.Gender, in.BirthDate, in.YearsPlaying,
		in.VoiceChatPref, in.PlayStyle, in.LookingNow, in.Bio, in.FavoriteChampions, in.Interests,
	))
	if isForeignKeyViolation(err, "player_profiles_user_id_fkey") {
		return nil, domain.ErrNotFound
	}
	return p, err
}
