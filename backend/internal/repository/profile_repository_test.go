package repository

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

const testHash = "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaGhhc2g"

// newRegisteredUser creates a user who finished signing up.
func newRegisteredUser(t *testing.T, db *pgxpool.Pool) string {
	t.Helper()
	id, _ := newPlayer(t, db)
	return id
}

// newPlayer creates a user who finished signing up and returns their id and
// username.
func newPlayer(t *testing.T, db *pgxpool.Pool) (id, username string) {
	t.Helper()
	users := NewUserRepository(db)
	u, err := users.UpsertVerified(context.Background(), uniqueEmail())
	if err != nil {
		t.Fatal(err)
	}
	username = uniqueName()
	if _, err := users.CompleteRegistration(context.Background(), u.ID, username, testHash, nil); err != nil {
		t.Fatal(err)
	}
	return u.ID, username
}

func ptr[T any](v T) *T { return &v }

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

func TestProfileGetByUserIDError(t *testing.T) {
	profiles := NewProfileRepository(testDB(t))
	if _, err := profiles.GetByUserID(cancelled(), unknownID); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("cancelled context: error = %v, want a database error", err)
	}
}

func TestProfileUpsert(t *testing.T) {
	db := testDB(t)
	profiles := NewProfileRepository(db)
	ctx := context.Background()
	id, username := newPlayer(t, db)

	full := domain.ProfileInput{
		DiscordTag:        ptr("nyxie"),
		RiotID:            ptr("Nyx#EUW"),
		CountryCode:       ptr("PL"),
		RankTier:          ptr("DIAMOND"),
		RankDivision:      ptr(4),
		Positions:         []string{"SUPPORT", "MID"},
		Languages:         []string{"PL", "EN"},
		Gender:            "FEMALE",
		BirthDate:         ptr("2004-02-29"),
		YearsPlaying:      ptr(5),
		VoiceChatPref:     "VOICE",
		PlayStyle:         "RANKED_DUO",
		LookingNow:        true,
		Bio:               ptr("Supportka z Krakowa."),
		FavoriteChampions: []string{"Lux", "Kai'Sa"},
		Interests:         []string{"Anime"},
	}

	// The first save creates the profile.
	created, err := profiles.Upsert(ctx, id, full)
	if err != nil {
		t.Fatalf("Upsert() create error = %v", err)
	}
	if created.UserID != id || created.Username == nil || *created.Username != username {
		t.Errorf("created profile of %v / %v, want %s / %s", created.UserID, created.Username, id, username)
	}
	if got := inputOf(created); !reflect.DeepEqual(got, full) {
		t.Errorf("created =\n%+v\nwant\n%+v", got, full)
	}

	// The next one replaces every field; nil lists are stored as empty.
	minimal := domain.ProfileInput{RankTier: ptr("MASTER"), Gender: "UNSPECIFIED", VoiceChatPref: "ANY", PlayStyle: "CASUAL"}
	updated, err := profiles.Upsert(ctx, id, minimal)
	if err != nil {
		t.Fatalf("Upsert() update error = %v", err)
	}
	wantMinimal := minimal
	wantMinimal.Positions, wantMinimal.Languages, wantMinimal.FavoriteChampions, wantMinimal.Interests = []string{}, []string{}, []string{}, []string{}
	if got := inputOf(updated); !reflect.DeepEqual(got, wantMinimal) {
		t.Errorf("updated =\n%+v\nwant\n%+v", got, wantMinimal)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) || updated.UpdatedAt.Before(created.UpdatedAt) {
		t.Errorf("timestamps: created %v → %v, updated %v → %v", created.CreatedAt, updated.CreatedAt, created.UpdatedAt, updated.UpdatedAt)
	}

	stored, err := profiles.GetByUserID(ctx, id)
	if err != nil || !reflect.DeepEqual(stored, updated) {
		t.Errorf("GetByUserID() = %+v, %v; want what Upsert returned: %+v", stored, err, updated)
	}
}

func TestProfileUpsertErrors(t *testing.T) {
	profiles := NewProfileRepository(testDB(t))
	in := domain.ProfileInput{Gender: "UNSPECIFIED", VoiceChatPref: "ANY", PlayStyle: "CASUAL"}

	if _, err := profiles.Upsert(context.Background(), unknownID, in); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown user: error = %v, want ErrNotFound", err)
	}
	if _, err := profiles.Upsert(cancelled(), unknownID, in); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("cancelled context: error = %v, want a database error", err)
	}
}

func TestProfileGetPublicByUsername(t *testing.T) {
	db := testDB(t)
	profiles := NewProfileRepository(db)
	ctx := context.Background()
	id, username := newPlayer(t, db)

	// Registered, but no profile yet.
	if _, err := profiles.GetPublicByUsername(ctx, username); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("no profile yet: error = %v, want ErrNotFound", err)
	}

	saved, err := profiles.Upsert(ctx, id, domain.ProfileInput{
		DiscordTag: ptr("secret"), BirthDate: ptr(yearsAgo(20)), CountryCode: ptr("PL"), Positions: []string{"MID"},
		Gender: "UNSPECIFIED", VoiceChatPref: "ANY", PlayStyle: "CASUAL",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Found in any case, without the Discord tag and the birth date.
	p, err := profiles.GetPublicByUsername(ctx, strings.ToUpper(username))
	if err != nil {
		t.Fatalf("GetPublicByUsername() error = %v", err)
	}
	if p.DiscordTag != nil {
		t.Errorf("public profile has the Discord tag %q", *p.DiscordTag)
	}
	if p.BirthDate != nil {
		t.Errorf("public profile has the birth date %q", *p.BirthDate)
	}
	if p.Age == nil || *p.Age != 20 {
		t.Errorf("public age = %v, want 20", p.Age)
	}
	saved.DiscordTag, saved.BirthDate = nil, nil
	if !reflect.DeepEqual(p, saved) {
		t.Errorf("public profile =\n%+v\nwant\n%+v", p, saved)
	}

	if _, err := profiles.GetPublicByUsername(ctx, uniqueName()); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown username: error = %v, want ErrNotFound", err)
	}
	if _, err := profiles.GetPublicByUsername(cancelled(), username); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("cancelled context: error = %v, want a database error", err)
	}
}

// yearsAgo is today's date n years ago: someone born then is n years old.
func yearsAgo(n int) string {
	return time.Now().UTC().AddDate(-n, 0, 0).Format(time.DateOnly)
}

func TestProfileAge(t *testing.T) {
	db := testDB(t)
	profiles := NewProfileRepository(db)
	ctx := context.Background()
	id := newRegisteredUser(t, db)
	in := domain.ProfileInput{Gender: "UNSPECIFIED", VoiceChatPref: "ANY", PlayStyle: "CASUAL"}

	dayAfter := time.Now().UTC().AddDate(-20, 0, 1).Format(time.DateOnly)
	for date, want := range map[string]int{
		yearsAgo(13): 13, // the youngest allowed
		yearsAgo(20): 20, // birthday today
		dayAfter:     19, // birthday tomorrow
	} {
		in.BirthDate = &date
		p, err := profiles.Upsert(ctx, id, in)
		if err != nil {
			t.Fatalf("born %s: %v", date, err)
		}
		if p.Age == nil || *p.Age != want || p.BirthDate == nil || *p.BirthDate != date {
			t.Errorf("born %s: age %v, birth date %v; want age %d", date, p.Age, p.BirthDate, want)
		}
	}

	in.BirthDate = nil
	if p, err := profiles.Upsert(ctx, id, in); err != nil || p.Age != nil || p.BirthDate != nil {
		t.Errorf("no birth date: %+v, %v; want no age", p, err)
	}

	// The database has the last word too.
	for _, date := range []string{yearsAgo(12), yearsAgo(-1)} {
		in.BirthDate = &date
		if _, err := profiles.Upsert(ctx, id, in); err == nil {
			t.Errorf("born %s: saved, want the check constraint to refuse it", date)
		}
	}
}

// inputOf returns the editable fields of a profile.
func inputOf(p *domain.Profile) domain.ProfileInput {
	return domain.ProfileInput{
		DiscordTag: p.DiscordTag, RiotID: p.RiotID, CountryCode: p.CountryCode,
		RankTier: p.RankTier, RankDivision: p.RankDivision, Positions: p.Positions,
		Languages: p.Languages, Gender: p.Gender, BirthDate: p.BirthDate, YearsPlaying: p.YearsPlaying,
		VoiceChatPref: p.VoiceChatPref, PlayStyle: p.PlayStyle, LookingNow: p.LookingNow,
		Bio: p.Bio, FavoriteChampions: p.FavoriteChampions, Interests: p.Interests,
	}
}
