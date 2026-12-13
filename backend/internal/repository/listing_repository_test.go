package repository

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// newCaptain creates a registered player with a saved profile.
func newCaptain(t *testing.T, db *pgxpool.Pool, rank *string, languages, champions []string) (id, username string) {
	t.Helper()
	id, username = newPlayer(t, db)
	division := ptr(2)
	if rank == nil {
		division = nil
	}
	_, err := NewProfileRepository(db).Upsert(context.Background(), id, domain.ProfileInput{
		DiscordTag: ptr("secret_tag"), RankTier: rank, RankDivision: division, Positions: []string{"MID"},
		Languages: languages, Gender: "UNSPECIFIED", VoiceChatPref: "ANY", PlayStyle: "CASUAL",
		FavoriteChampions: champions, Interests: []string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return id, username
}

func listingInput(title string) domain.ListingInput {
	return domain.ListingInput{
		Type: "DUO", Title: title, Description: "Opis", Roles: []string{"SUPPORT"}, Slots: 1,
		GameModes: []string{"SOLO_DUO"}, Languages: []string{}, Commitment: "ONE_DAY",
	}
}

func mustCreate(t *testing.T, listings *ListingRepository, captainID string, in domain.ListingInput) *domain.Listing {
	t.Helper()
	l, err := listings.Create(context.Background(), captainID, in)
	if err != nil {
		t.Fatalf("Create(%q) error = %v", in.Title, err)
	}
	return l
}

func TestListingLifecycle(t *testing.T) {
	db := testDB(t)
	listings := NewListingRepository(db)
	ctx := context.Background()
	captain, username := newCaptain(t, db, ptr("GOLD"), []string{"PL"}, []string{})
	other, _ := newCaptain(t, db, nil, []string{}, []string{})

	in := domain.ListingInput{
		Type: "TEAM", Title: "Szukamy junglera", Description: "Gramy wieczorami", Roles: []string{"JUNGLE", "TOP"},
		Slots: 2, GameModes: []string{"FLEX", "ARAM"}, MinRank: ptr("SILVER"), MaxRank: ptr("PLATINUM"),
		Languages: []string{"PL"}, Commitment: "PERMANENT", VoiceRequired: true,
	}
	created := mustCreate(t, listings, captain, in)
	if !domain.IsUUID(created.ID) || created.Status != domain.ListingActive || created.ClosedAt != nil {
		t.Errorf("created = %+v", created)
	}
	if got := listingInputOf(created); !reflect.DeepEqual(got, in) {
		t.Errorf("created =\n%+v\nwant\n%+v", got, in)
	}
	a := created.Author
	if a.UserID != captain || *a.Username != username || *a.RankTier != "GOLD" || a.DiscordTag != nil {
		t.Errorf("author = %+v; want the public profile without Discord", a)
	}

	got, err := listings.GetByID(ctx, created.ID)
	if err != nil || !reflect.DeepEqual(got, created) {
		t.Errorf("GetByID() = %+v, %v; want %+v", got, err, created)
	}

	// Only the captain may change it.
	changed := listingInput("Jednak duo")
	if _, err := listings.Update(ctx, created.ID, other, changed); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Update() by someone else: error = %v, want ErrNotFound", err)
	}
	updated, err := listings.Update(ctx, created.ID, captain, changed)
	if err != nil || !reflect.DeepEqual(listingInputOf(updated), changed) || !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("Update() = %+v, %v; want %+v", updated, err, changed)
	}

	if _, err := listings.Close(ctx, created.ID, other); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Close() by someone else: error = %v, want ErrNotFound", err)
	}
	closed, err := listings.Close(ctx, created.ID, captain)
	if err != nil || closed.Status != domain.ListingClosed || closed.ClosedAt == nil {
		t.Fatalf("Close() = %+v, %v", closed, err)
	}
	// A closed listing can't be changed or closed again.
	if _, err := listings.Update(ctx, created.ID, captain, changed); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Update() of a closed listing: error = %v, want ErrNotFound", err)
	}
	if _, err := listings.Close(ctx, created.ID, captain); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Close() twice: error = %v, want ErrNotFound", err)
	}

	// Delete doesn't check the author: the service does (captain or admin).
	if err := listings.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := listings.GetByID(ctx, created.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetByID() after Delete: error = %v, want ErrNotFound", err)
	}
	if err := listings.Delete(ctx, created.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Delete() twice: error = %v, want ErrNotFound", err)
	}
}

func TestListingCreateRules(t *testing.T) {
	db := testDB(t)
	listings := NewListingRepository(db)
	ctx := context.Background()

	// A registered player without a profile can't post.
	noProfile, _ := newPlayer(t, db)
	if _, err := listings.Create(ctx, noProfile, listingInput("Bez profilu")); !errors.Is(err, domain.ErrProfileRequired) {
		t.Errorf("without a profile: error = %v, want ErrProfileRequired", err)
	}

	captain, _ := newCaptain(t, db, nil, []string{}, []string{})
	var first *domain.Listing
	for i := range domain.MaxActiveListings {
		l := mustCreate(t, listings, captain, listingInput(fmt.Sprintf("Ogłoszenie %d", i)))
		if first == nil {
			first = l
		}
	}
	if _, err := listings.Create(ctx, captain, listingInput("Jedno za dużo")); !errors.Is(err, domain.ErrTooManyListings) {
		t.Errorf("over the limit: error = %v, want ErrTooManyListings", err)
	}
	// Closed listings don't count.
	if _, err := listings.Close(ctx, first.ID, captain); err != nil {
		t.Fatal(err)
	}
	mustCreate(t, listings, captain, listingInput("Po zamknięciu jednego"))
}

func TestListingDatabaseErrors(t *testing.T) {
	listings := NewListingRepository(testDB(t))
	ctx := cancelled()
	in := listingInput("Anulowane")

	if _, err := listings.Create(ctx, unknownID, in); err == nil || errors.Is(err, domain.ErrProfileRequired) {
		t.Errorf("Create() error = %v, want a database error", err)
	}
	if _, err := listings.GetByID(ctx, unknownID); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetByID() error = %v, want a database error", err)
	}
	if err := listings.Delete(ctx, unknownID); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Delete() error = %v, want a database error", err)
	}
	if _, err := listings.List(ctx, domain.ListingFilter{Statuses: []string{"ACTIVE"}, Limit: 1}); err == nil {
		t.Error("List() with a cancelled context: no error")
	}
}

func TestListingList(t *testing.T) {
	db := testDB(t)
	listings := NewListingRepository(db)
	ctx := context.Background()

	// Every title has the token, and every query searches for it, so listings
	// of other tests (in a reused database) don't get in the way.
	token := "tok" + uniqueName()
	gold, goldName := newCaptain(t, db, ptr("GOLD"), []string{"PL"}, []string{"Lux", "Ahri"})
	diamond, diamondName := newCaptain(t, db, ptr("DIAMOND"), []string{"EN"}, []string{"Yasuo"})
	unranked, _ := newCaptain(t, db, nil, []string{"DE"}, []string{})

	l1 := mustCreate(t, listings, gold, domain.ListingInput{
		Type: "DUO", Title: token + " duo", Roles: []string{"SUPPORT"}, Slots: 1, GameModes: []string{"SOLO_DUO"},
		Languages: []string{}, Commitment: "ONE_DAY",
	})
	l2 := mustCreate(t, listings, gold, domain.ListingInput{
		Type: "TEAM", Title: token + " team", Roles: []string{"TOP", "JUNGLE"}, Slots: 3, GameModes: []string{"FLEX"},
		Languages: []string{"EN"}, Commitment: "PERMANENT", VoiceRequired: true,
	})
	l3 := mustCreate(t, listings, diamond, domain.ListingInput{
		Type: "TOURNAMENT", Title: token + " clash", Roles: []string{"MID"}, Slots: 4, GameModes: []string{"RANKED_5V5"},
		Languages: []string{}, Commitment: "ONE_DAY", VoiceRequired: true,
	})
	l4 := mustCreate(t, listings, unranked, domain.ListingInput{
		Type: "DUO", Title: token + " aram", Roles: []string{"BOT"}, Slots: 1, GameModes: []string{"ARAM"},
		Languages: []string{}, Commitment: "ONE_DAY",
	})
	if _, err := listings.Close(ctx, l4.ID, unranked); err != nil {
		t.Fatal(err)
	}

	active := []string{domain.ListingActive}
	cursor := func(l *domain.Listing) *domain.ListingCursor {
		return &domain.ListingCursor{CreatedAt: l.CreatedAt, ID: l.ID}
	}
	tests := []struct {
		name string
		f    domain.ListingFilter
		want []*domain.Listing
	}{
		{"active, newest first", domain.ListingFilter{}, []*domain.Listing{l3, l2, l1}},
		{"every status", domain.ListingFilter{Statuses: []string{"ACTIVE", "CLOSED"}}, []*domain.Listing{l4, l3, l2, l1}},
		{"oldest first", domain.ListingFilter{Oldest: true}, []*domain.Listing{l1, l2, l3}},
		{"type", domain.ListingFilter{Type: "TEAM"}, []*domain.Listing{l2}},
		{"any of the game modes", domain.ListingFilter{GameModes: []string{"FLEX", "RANKED_5V5"}}, []*domain.Listing{l3, l2}},
		{"any of the roles", domain.ListingFilter{Roles: []string{"MID", "SUPPORT"}}, []*domain.Listing{l3, l1}},
		{"author's rank from", domain.ListingFilter{MinRank: "PLATINUM"}, []*domain.Listing{l3}},
		{"author's rank up to", domain.ListingFilter{MaxRank: "GOLD"}, []*domain.Listing{l2, l1}},
		{"author speaks or listing requires EN", domain.ListingFilter{Language: "EN"}, []*domain.Listing{l3, l2}},
		{"author speaks PL", domain.ListingFilter{Language: "PL"}, []*domain.Listing{l2, l1}},
		{"voice required", domain.ListingFilter{VoiceRequired: ptr(true)}, []*domain.Listing{l3, l2}},
		{"voice not required", domain.ListingFilter{VoiceRequired: ptr(false)}, []*domain.Listing{l1}},
		{"author's champions, any case", domain.ListingFilter{Champions: []string{"lux", "Zed"}}, []*domain.Listing{l2, l1}},
		{"author by username", domain.ListingFilter{Author: strings.ToUpper(diamondName)}, []*domain.Listing{l3}},
		{"author by id", domain.ListingFilter{AuthorID: gold}, []*domain.Listing{l2, l1}},
		{"first page", domain.ListingFilter{Limit: 2}, []*domain.Listing{l3, l2}},
		{"next page", domain.ListingFilter{Limit: 2, After: cursor(l2)}, []*domain.Listing{l1}},
		{"next page, oldest first", domain.ListingFilter{Oldest: true, After: cursor(l1)}, []*domain.Listing{l2, l3}},
		{"% is not a wildcard", domain.ListingFilter{Query: token + "%"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.f
			if f.Statuses == nil {
				f.Statuses = active
			}
			if f.Limit == 0 {
				f.Limit = 50
			}
			if f.Query == "" {
				f.Query = token
			}
			got, err := listings.List(ctx, f)
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if gotIDs, wantIDs := listingIDs(got), listingIDsOf(tt.want); !reflect.DeepEqual(gotIDs, wantIDs) {
				t.Errorf("List() = %v, want %v", gotIDs, wantIDs)
			}
		})
	}

	// The search also finds the author's username (no title has it).
	got, err := listings.List(ctx, domain.ListingFilter{Statuses: active, Limit: 50, Query: goldName})
	if err != nil || !reflect.DeepEqual(listingIDs(got), listingIDsOf([]*domain.Listing{l2, l1})) {
		t.Errorf("search by username = %v, %v", listingIDs(got), err)
	}
	// Listed rows are complete, author included.
	if len(got) > 0 && !reflect.DeepEqual(&got[0], l2) {
		t.Errorf("listed =\n%+v\nwant\n%+v", got[0], *l2)
	}
}

func TestEscapeLike(t *testing.T) {
	if got := escapeLike(`50%_off\`); got != `50\%\_off\\` {
		t.Errorf("escapeLike() = %q", got)
	}
}

func listingIDs(list []domain.Listing) []string {
	ids := []string{}
	for _, l := range list {
		ids = append(ids, l.ID)
	}
	return ids
}

func listingIDsOf(list []*domain.Listing) []string {
	ids := []string{}
	for _, l := range list {
		ids = append(ids, l.ID)
	}
	return ids
}

// listingInputOf returns the fields the author writes.
func listingInputOf(l *domain.Listing) domain.ListingInput {
	return domain.ListingInput{
		Type: l.Type, Title: l.Title, Description: l.Description, Roles: l.Roles, Slots: l.Slots,
		GameModes: l.GameModes, MinRank: l.MinRank, MaxRank: l.MaxRank, Languages: l.Languages,
		Commitment: l.Commitment, VoiceRequired: l.VoiceRequired,
	}
}

func TestListingProfileStatus(t *testing.T) {
	db := testDB(t)
	listings := NewListingRepository(db)
	ctx := context.Background()

	withTag, _ := newCaptain(t, db, nil, []string{}, []string{}) // saves "secret_tag"
	if p, d, err := listings.ProfileStatus(ctx, withTag); err != nil || !p || !d {
		t.Errorf("ProfileStatus(with Discord) = %v, %v, %v; want true, true", p, d, err)
	}
	exec(t, db, `update player_profiles set discord_tag = null where user_id = $1`, withTag)
	if p, d, err := listings.ProfileStatus(ctx, withTag); err != nil || !p || d {
		t.Errorf("ProfileStatus(without Discord) = %v, %v, %v; want true, false", p, d, err)
	}
	noProfile, _ := newPlayer(t, db)
	if p, d, err := listings.ProfileStatus(ctx, noProfile); err != nil || p || d {
		t.Errorf("ProfileStatus(no profile) = %v, %v, %v; want false, false", p, d, err)
	}
	if _, _, err := listings.ProfileStatus(cancelled(), withTag); err == nil {
		t.Error("ProfileStatus(cancelled) gave no error")
	}
}
