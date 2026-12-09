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


const profileColumns = `
	p.user_id::text, u.username, p.discord_tag, p.riot_id, p.country_code,
	p.rank_tier::text, p.rank_division, p.preferred_roles::text[], p.languages,
	p.gender::text, p.age, p.years_playing, p.voice_chat_pref::text, p.play_style::text,
	p.bio, p.favorite_champions, p.interests, p.created_at, p.updated_at`

type scanner interface {
	Scan(dest ...any) error
}

func scanProfile(row scanner) (*domain.Profile, error) {
	var p domain.Profile
	err := row.Scan(
		&p.UserID, &p.Username, &p.DiscordTag, &p.RiotID, &p.CountryCode,
		&p.RankTier, &p.RankDivision, &p.Positions, &p.Languages,
		&p.Gender, &p.Age, &p.YearsPlaying, &p.VoiceChatPref, &p.PlayStyle,
		&p.Bio, &p.FavoriteChampions, &p.Interests, &p.CreatedAt, &p.UpdatedAt,
	)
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
		select `+profileColumns+`
		from player_profiles p
		join users u on u.id = p.user_id
		where p.user_id = $1`, userID))
}
