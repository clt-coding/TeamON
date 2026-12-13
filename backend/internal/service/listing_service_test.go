package service

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

const listingID = "8b6f0d2e-0000-4000-8000-000000000001"

// fakeListings records what it was asked and returns the configured values.
type fakeListings struct {
	listing *domain.Listing
	list    []domain.Listing
	err     error // of every call
	getErr  error // of GetByID only

	noProfile, noDiscord bool  // answers of ProfileStatus
	statusErr            error // of ProfileStatus only

	calls     []string
	gotID     string
	gotUserID string
	gotInput  *domain.ListingInput
	gotFilter *domain.ListingFilter
}

func (f *fakeListings) Create(_ context.Context, captainID string, in domain.ListingInput) (*domain.Listing, error) {
	f.calls = append(f.calls, "Create")
	f.gotUserID, f.gotInput = captainID, &in
	return f.listing, f.err
}

func (f *fakeListings) ProfileStatus(context.Context, string) (bool, bool, error) {
	f.calls = append(f.calls, "ProfileStatus")
	return !f.noProfile, !f.noProfile && !f.noDiscord, f.statusErr
}

func (f *fakeListings) GetByID(_ context.Context, id string) (*domain.Listing, error) {
	f.calls = append(f.calls, "GetByID")
	f.gotID = id
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.listing, nil
}

func (f *fakeListings) Update(_ context.Context, id, captainID string, in domain.ListingInput) (*domain.Listing, error) {
	f.calls = append(f.calls, "Update")
	f.gotID, f.gotUserID, f.gotInput = id, captainID, &in
	return f.listing, f.err
}

func (f *fakeListings) Close(_ context.Context, id, captainID string) (*domain.Listing, error) {
	f.calls = append(f.calls, "Close")
	f.gotID, f.gotUserID = id, captainID
	return f.listing, f.err
}

func (f *fakeListings) Delete(_ context.Context, id string) error {
	f.calls = append(f.calls, "Delete")
	f.gotID = id
	return f.err
}

func (f *fakeListings) List(_ context.Context, filter domain.ListingFilter) ([]domain.Listing, error) {
	f.calls = append(f.calls, "List")
	f.gotFilter = &filter
	return f.list, f.err
}

func listingBy(authorID, status string) *domain.Listing {
	return &domain.Listing{ID: listingID, Status: status, Author: domain.Profile{UserID: authorID}}
}

func validInput() domain.ListingInput {
	return domain.ListingInput{Title: "  Duo na wieczór ", Roles: []string{"mid"}, Commitment: "one_day"}
}

func TestListingCreate(t *testing.T) {
	store := &fakeListings{listing: listingBy("u1", "ACTIVE")}
	got, err := NewListingService(store, nil).Create(context.Background(), "u1", validInput())
	if err != nil || got != store.listing {
		t.Fatalf("Create() = %v, %v", got, err)
	}
	if in := store.gotInput; store.gotUserID != "u1" || in.Title != "Duo na wieczór" || in.Roles[0] != "MID" || in.Slots != 1 {
		t.Errorf("saved %+v for %q, want the normalized input", in, store.gotUserID)
	}

	store = &fakeListings{}
	_, err = NewListingService(store, nil).Create(context.Background(), "u1", domain.ListingInput{})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || len(store.calls) != 0 {
		t.Errorf("invalid input: error = %v, calls %v; want a FieldError and no save", err, store.calls)
	}
}

func TestListingGet(t *testing.T) {
	store := &fakeListings{listing: listingBy("u1", "CLOSED")}
	svc := NewListingService(store, nil)
	if got, err := svc.Get(context.Background(), listingID); err != nil || got != store.listing || store.gotID != listingID {
		t.Errorf("Get() = %v, %v", got, err)
	}
	store.calls = nil
	if _, err := svc.Get(context.Background(), "not-a-uuid"); !errors.Is(err, domain.ErrNotFound) || len(store.calls) != 0 {
		t.Errorf("Get(not a UUID) error = %v, calls %v; want ErrNotFound without asking the database", err, store.calls)
	}
}

func TestListingListPages(t *testing.T) {
	at := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	three := []domain.Listing{
		{ID: "a", CreatedAt: at}, {ID: "b", CreatedAt: at.Add(-time.Minute)}, {ID: "c", CreatedAt: at.Add(-2 * time.Minute)},
	}

	// One more than the limit: there is a next page.
	store := &fakeListings{list: three}
	page, err := NewListingService(store, nil).List(context.Background(), domain.ListingQuery{Limit: "2", Status: []string{"CLOSED"}})
	if err != nil {
		t.Fatal(err)
	}
	f := store.gotFilter
	if f.Limit != 3 || !reflect.DeepEqual(f.Statuses, []string{"ACTIVE"}) {
		t.Errorf("filter = %+v; want limit 3 and only ACTIVE listings", f)
	}
	wantCursor := domain.ListingCursor{CreatedAt: three[1].CreatedAt, ID: "b"}.Encode()
	if len(page.Listings) != 2 || page.Listings[1].ID != "b" || page.NextCursor != wantCursor {
		t.Errorf("page = %+v, want a, b and a cursor after b", page)
	}

	// The last page.
	store = &fakeListings{list: three[:2]}
	page, err = NewListingService(store, nil).List(context.Background(), domain.ListingQuery{Limit: "2"})
	if err != nil || len(page.Listings) != 2 || page.NextCursor != "" {
		t.Errorf("last page = %+v, %v; want 2 listings and no cursor", page, err)
	}
}

func TestListingListErrors(t *testing.T) {
	store := &fakeListings{}
	_, err := NewListingService(store, nil).List(context.Background(), domain.ListingQuery{Limit: "0"})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || len(store.calls) != 0 {
		t.Errorf("invalid query: error = %v, calls %v", err, store.calls)
	}

	store = &fakeListings{err: errBoom}
	if _, err := NewListingService(store, nil).List(context.Background(), domain.ListingQuery{}); !errors.Is(err, errBoom) {
		t.Errorf("database error = %v, want errBoom", err)
	}
}

func TestListingListMine(t *testing.T) {
	store := &fakeListings{list: []domain.Listing{}}
	svc := NewListingService(store, nil)

	page, err := svc.ListMine(context.Background(), "u1", domain.ListingQuery{Author: "someone"})
	if err != nil || len(page.Listings) != 0 || page.NextCursor != "" {
		t.Fatalf("ListMine() = %+v, %v", page, err)
	}
	f := store.gotFilter
	if f.AuthorID != "u1" || f.Author != "" || !reflect.DeepEqual(f.Statuses, []string{"ACTIVE", "CLOSED"}) {
		t.Errorf("filter = %+v; want u1's listings of every status", f)
	}

	if _, err := svc.ListMine(context.Background(), "u1", domain.ListingQuery{Status: []string{"closed"}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(store.gotFilter.Statuses, []string{"CLOSED"}) {
		t.Errorf("statuses = %v, want CLOSED", store.gotFilter.Statuses)
	}

	var fe *domain.FieldError
	if _, err := svc.ListMine(context.Background(), "u1", domain.ListingQuery{Sort: "random"}); !errors.As(err, &fe) {
		t.Errorf("invalid query: error = %v, want a FieldError", err)
	}
}

func TestListingUpdate(t *testing.T) {
	store := &fakeListings{listing: listingBy("u1", "ACTIVE")}
	got, err := NewListingService(store, nil).Update(context.Background(), "u1", listingID, validInput())
	if err != nil || got != store.listing || store.gotID != listingID || store.gotUserID != "u1" || store.gotInput.Title != "Duo na wieczór" {
		t.Errorf("Update() = %v, %v; saved %+v", got, err, store.gotInput)
	}
}

func TestListingUpdateErrors(t *testing.T) {
	var fe *domain.FieldError
	tests := []struct {
		name  string
		store *fakeListings
		id    string
		in    domain.ListingInput
		check func(error) bool
	}{
		{"invalid input", &fakeListings{}, listingID, domain.ListingInput{}, func(err error) bool { return errors.As(err, &fe) }},
		{"not a UUID", &fakeListings{}, "1", validInput(), func(err error) bool { return errors.Is(err, domain.ErrNotFound) }},
		{"unknown", &fakeListings{getErr: domain.ErrNotFound}, listingID, validInput(), func(err error) bool { return errors.Is(err, domain.ErrNotFound) }},
		{"someone else's", &fakeListings{listing: listingBy("u2", "ACTIVE")}, listingID, validInput(), func(err error) bool { return errors.Is(err, domain.ErrNotOwner) }},
		{"closed", &fakeListings{listing: listingBy("u1", "CLOSED")}, listingID, validInput(), func(err error) bool { return errors.Is(err, domain.ErrListingClosed) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewListingService(tt.store, nil).Update(context.Background(), "u1", tt.id, tt.in)
			if !tt.check(err) || slices.Contains(tt.store.calls, "Update") {
				t.Errorf("Update() error = %v, calls %v", err, tt.store.calls)
			}
		})
	}
}

func TestListingClose(t *testing.T) {
	store := &fakeListings{listing: listingBy("u1", "ACTIVE")}
	if got, err := NewListingService(store, nil).Close(context.Background(), "u1", listingID); err != nil || got != store.listing || !slices.Contains(store.calls, "Close") {
		t.Errorf("Close() = %v, %v, calls %v", got, err, store.calls)
	}

	// Already closed: returned as it is.
	store = &fakeListings{listing: listingBy("u1", "CLOSED")}
	if got, err := NewListingService(store, nil).Close(context.Background(), "u1", listingID); err != nil || got != store.listing || slices.Contains(store.calls, "Close") {
		t.Errorf("Close() of a closed listing = %v, %v, calls %v", got, err, store.calls)
	}

	store = &fakeListings{listing: listingBy("u2", "ACTIVE")}
	if _, err := NewListingService(store, nil).Close(context.Background(), "u1", listingID); !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("Close() of someone else's: error = %v, want ErrNotOwner", err)
	}
}

func TestListingDelete(t *testing.T) {
	player := &fakeUsers{user: &domain.User{ID: "u1", Role: domain.RolePlayer}}
	admin := &fakeUsers{user: &domain.User{ID: "u1", Role: domain.RoleAdmin}}

	tests := []struct {
		name       string
		listing    *domain.Listing
		users      *fakeUsers
		storeErr   error
		wantErr    error
		wantDelete bool
	}{
		{name: "own active listing", listing: listingBy("u1", "ACTIVE"), users: player, wantDelete: true},
		{name: "own closed listing", listing: listingBy("u1", "CLOSED"), users: player, wantDelete: true},
		{name: "someone else's, by a player", listing: listingBy("u2", "ACTIVE"), users: player, wantErr: domain.ErrNotOwner},
		{name: "someone else's, by an admin", listing: listingBy("u2", "ACTIVE"), users: admin, wantDelete: true},
		{name: "role lookup fails", listing: listingBy("u2", "ACTIVE"), users: &fakeUsers{getErr: errBoom}, wantErr: errBoom},
		{name: "database error", listing: listingBy("u1", "ACTIVE"), users: player, storeErr: errBoom, wantErr: errBoom, wantDelete: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeListings{listing: tt.listing, err: tt.storeErr}
			err := NewListingService(store, tt.users).Delete(context.Background(), "u1", listingID)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Delete() error = %v, want %v", err, tt.wantErr)
			}
			if deleted := slices.Contains(store.calls, "Delete"); deleted != tt.wantDelete {
				t.Errorf("store.Delete called = %v, want %v (calls %v)", deleted, tt.wantDelete, store.calls)
			}
			if tt.wantDelete && store.gotID != listingID {
				t.Errorf("deleted id = %q, want %q", store.gotID, listingID)
			}
		})
	}

	// The owner doesn't need a role lookup (users is nil here).
	store := &fakeListings{listing: listingBy("u1", "ACTIVE")}
	if err := NewListingService(store, nil).Delete(context.Background(), "u1", listingID); err != nil {
		t.Errorf("Delete() by the owner without users: error = %v", err)
	}

	// Unknown and malformed ids are 404 before anything else.
	store = &fakeListings{getErr: domain.ErrNotFound}
	if err := NewListingService(store, admin).Delete(context.Background(), "u1", listingID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Delete() of an unknown listing: error = %v, want ErrNotFound", err)
	}
	store = &fakeListings{}
	if err := NewListingService(store, admin).Delete(context.Background(), "u1", "nie-uuid"); !errors.Is(err, domain.ErrNotFound) || len(store.calls) != 0 {
		t.Errorf("Delete() with a malformed id: error = %v, calls %v", err, store.calls)
	}
}

// activeListing is a full ACTIVE listing of u1.
func activeListing() *domain.Listing {
	return &domain.Listing{
		ID: listingID, Type: "TEAM", Title: "Szukamy junglera", Description: "Gramy wieczorami",
		Roles: []string{"JUNGLE"}, Slots: 2, GameModes: []string{"FLEX"}, MinRank: strPtr("SILVER"), MaxRank: strPtr("GOLD"),
		Languages: []string{"PL"}, Commitment: "PERMANENT", VoiceRequired: true, Status: "ACTIVE",
		Author: domain.Profile{UserID: "u1"},
	}
}

func TestListingPatch(t *testing.T) {
	store := &fakeListings{listing: activeListing()}
	p := domain.ListingPatch{
		Title:   domain.Optional[string]{Set: true, Value: "  Nowy tytuł "},
		Roles:   domain.Optional[[]string]{Set: true, Value: []string{"mid", "top"}},
		MaxRank: domain.Optional[*string]{Set: true}, // null: no upper limit
	}
	got, err := NewListingService(store, nil).Patch(context.Background(), "u1", listingID, p)
	if err != nil || got != store.listing || store.gotID != listingID || store.gotUserID != "u1" {
		t.Fatalf("Patch() = %v, %v; id %q user %q", got, err, store.gotID, store.gotUserID)
	}
	// Changed fields are cleaned, the others keep their values.
	want := domain.ListingInput{
		Type: "TEAM", Title: "Nowy tytuł", Description: "Gramy wieczorami", Roles: []string{"MID", "TOP"}, Slots: 2,
		GameModes: []string{"FLEX"}, MinRank: strPtr("SILVER"), Languages: []string{"PL"}, Commitment: "PERMANENT",
		VoiceRequired: true,
	}
	if !reflect.DeepEqual(*store.gotInput, want) {
		t.Errorf("saved %+v\nwant  %+v", *store.gotInput, want)
	}
}

func TestListingPatchEmpty(t *testing.T) {
	store := &fakeListings{listing: activeListing()}
	got, err := NewListingService(store, nil).Patch(context.Background(), "u1", listingID, domain.ListingPatch{})
	if err != nil || got != store.listing || slices.Contains(store.calls, "Update") {
		t.Errorf("Patch({}) = %v, %v, calls %v", got, err, store.calls)
	}
}

func TestListingPatchErrors(t *testing.T) {
	var fe *domain.FieldError
	isField := func(name string) func(error) bool {
		return func(err error) bool { return errors.As(err, &fe) && fe.Field == name }
	}
	title := domain.ListingPatch{Title: domain.Optional[string]{Set: true, Value: "Nowy tytuł"}}
	closed := activeListing()
	closed.Status = "CLOSED"
	someoneElses := activeListing()
	someoneElses.Author.UserID = "u2"

	tests := []struct {
		name  string
		store *fakeListings
		id    string
		p     domain.ListingPatch
		check func(error) bool
	}{
		{"not a UUID", &fakeListings{}, "1", title, func(err error) bool { return errors.Is(err, domain.ErrNotFound) }},
		{"unknown", &fakeListings{getErr: domain.ErrNotFound}, listingID, title, func(err error) bool { return errors.Is(err, domain.ErrNotFound) }},
		{"someone else's", &fakeListings{listing: someoneElses}, listingID, title, func(err error) bool { return errors.Is(err, domain.ErrNotOwner) }},
		{"closed", &fakeListings{listing: closed}, listingID, title, func(err error) bool { return errors.Is(err, domain.ErrListingClosed) }},
		{"short title", &fakeListings{listing: activeListing()}, listingID,
			domain.ListingPatch{Title: domain.Optional[string]{Set: true, Value: " a "}}, isField("title")},
		{"no roles", &fakeListings{listing: activeListing()}, listingID,
			domain.ListingPatch{Roles: domain.Optional[[]string]{Set: true, Value: []string{}}}, isField("roles")},
		{"unknown game mode", &fakeListings{listing: activeListing()}, listingID,
			domain.ListingPatch{GameModes: domain.Optional[[]string]{Set: true, Value: []string{"URF2"}}}, isField("gameModes")},
		{"0 slots", &fakeListings{listing: activeListing()}, listingID,
			domain.ListingPatch{Slots: domain.Optional[int]{Set: true, Value: 0}}, isField("slots")},
		// The listing has 2 slots: a DUO needs slots 1 in the same patch.
		{"DUO with the old 2 slots", &fakeListings{listing: activeListing()}, listingID,
			domain.ListingPatch{Type: domain.Optional[string]{Set: true, Value: "DUO"}}, isField("slots")},
		// The listing's maxRank is GOLD.
		{"minRank above the old maxRank", &fakeListings{listing: activeListing()}, listingID,
			domain.ListingPatch{MinRank: domain.Optional[*string]{Set: true, Value: strPtr("DIAMOND")}}, isField("maxRank")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewListingService(tt.store, nil).Patch(context.Background(), "u1", tt.id, tt.p)
			if !tt.check(err) || slices.Contains(tt.store.calls, "Update") {
				t.Errorf("Patch() error = %v, calls %v", err, tt.store.calls)
			}
		})
	}
}

func TestListingCreateNeedsProfileAndDiscord(t *testing.T) {
	tests := []struct {
		name  string
		store *fakeListings
		want  error
	}{
		{"no profile", &fakeListings{noProfile: true}, domain.ErrProfileRequired},
		{"no Discord", &fakeListings{noDiscord: true}, domain.ErrDiscordRequired},
		{"database", &fakeListings{statusErr: errBoom}, errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewListingService(tt.store, nil).Create(context.Background(), "u1", validInput())
			if !errors.Is(err, tt.want) || slices.Contains(tt.store.calls, "Create") {
				t.Errorf("error = %v, calls %v; want %v and no save", err, tt.store.calls, tt.want)
			}
		})
	}
}
