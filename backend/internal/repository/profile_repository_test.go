package repository

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

const testHash = "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaGhhc2g"

// newRegisteredUser creates a user who finished signing up.
func newRegisteredUser(t *testing.T, db *pgxpool.Pool) string {
	t.Helper()
	users := NewUserRepository(db)
	u, err := users.UpsertVerified(context.Background(), uniqueEmail())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := users.CompleteRegistration(context.Background(), u.ID, uniqueName(), testHash); err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func TestProfileGetByUserID(t *testing.T) {
	db := testDB(t)
	profiles := NewProfileRepository(db)
	ctx := context.Background()
	id := newRegisteredUser(t, db)

	if _, err := profiles.GetByUserID(ctx, id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("no profile yet: error = %v, want ErrNotFound", err)
	}

	_, err := db.Exec(ctx, `
		insert into player_profiles (user_id, discord_tag, country_code, rank_tier, rank_division, preferred_roles, languages)
		values ($1, 'nyxie', 'PL', 'GOLD', 2, '{MID,TOP}', '{PL}')`, id)
	if err != nil {
		t.Fatal(err)
	}

	p, err := profiles.GetByUserID(ctx, id)
	if err != nil {
		t.Fatalf("GetByUserID() error = %v", err)
	}
	if p.UserID != id || p.Username == nil || *p.DiscordTag != "nyxie" || *p.CountryCode != "PL" || *p.RankTier != "GOLD" ||
		*p.RankDivision != 2 || !slices.Equal(p.Positions, []string{"MID", "TOP"}) || p.Gender != "UNSPECIFIED" {
		t.Errorf("profile = %+v", p)
	}
}
