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

func (f *fakeListings) Delete(_ context.Context, id, captainID string) error {
	f.calls = append(f.calls, "Delete")
	f.gotID, f.gotUserID = id, captainID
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
	got, err := NewListingService(store).Create(context.Background(), "u1", validInput())
	if err != nil || got != store.listing {
		t.Fatalf("Create() = %v, %v", got, err)
	}
	if in := store.gotInput; store.gotUserID != "u1" || in.Title != "Duo na wieczór" || in.Roles[0] != "MID" || in.Slots != 1 {
		t.Errorf("saved %+v for %q, want the normalized input", in, store.gotUserID)
	}

	store = &fakeListings{}
	_, err = NewListingService(store).Create(context.Background(), "u1", domain.ListingInput{})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || len(store.calls) != 0 {
		t.Errorf("invalid input: error = %v, calls %v; want a FieldError and no save", err, store.calls)
	}
}

func TestListingGet(t *testing.T) {
	store := &fakeListings{listing: listingBy("u1", "CLOSED")}
	svc := NewListingService(store)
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
	page, err := NewListingService(store).List(context.Background(), domain.ListingQuery{Limit: "2", Status: []string{"CLOSED"}})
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
	page, err = NewListingService(store).List(context.Background(), domain.ListingQuery{Limit: "2"})
	if err != nil || len(page.Listings) != 2 || page.NextCursor != "" {
		t.Errorf("last page = %+v, %v; want 2 listings and no cursor", page, err)
	}
}

func TestListingListErrors(t *testing.T) {
	store := &fakeListings{}
	_, err := NewListingService(store).List(context.Background(), domain.ListingQuery{Limit: "0"})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || len(store.calls) != 0 {
		t.Errorf("invalid query: error = %v, calls %v", err, store.calls)
	}

	store = &fakeListings{err: errBoom}
	if _, err := NewListingService(store).List(context.Background(), domain.ListingQuery{}); !errors.Is(err, errBoom) {
		t.Errorf("database error = %v, want errBoom", err)
	}
}

func TestListingListMine(t *testing.T) {
	store := &fakeListings{list: []domain.Listing{}}
	svc := NewListingService(store)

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
	got, err := NewListingService(store).Update(context.Background(), "u1", listingID, validInput())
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
			_, err := NewListingService(tt.store).Update(context.Background(), "u1", tt.id, tt.in)
			if !tt.check(err) || slices.Contains(tt.store.calls, "Update") {
				t.Errorf("Update() error = %v, calls %v", err, tt.store.calls)
			}
		})
	}
}

func TestListingClose(t *testing.T) {
	store := &fakeListings{listing: listingBy("u1", "ACTIVE")}
	if got, err := NewListingService(store).Close(context.Background(), "u1", listingID); err != nil || got != store.listing || !slices.Contains(store.calls, "Close") {
		t.Errorf("Close() = %v, %v, calls %v", got, err, store.calls)
	}

	// Already closed: returned as it is.
	store = &fakeListings{listing: listingBy("u1", "CLOSED")}
	if got, err := NewListingService(store).Close(context.Background(), "u1", listingID); err != nil || got != store.listing || slices.Contains(store.calls, "Close") {
		t.Errorf("Close() of a closed listing = %v, %v, calls %v", got, err, store.calls)
	}

	store = &fakeListings{listing: listingBy("u2", "ACTIVE")}
	if _, err := NewListingService(store).Close(context.Background(), "u1", listingID); !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("Close() of someone else's: error = %v, want ErrNotOwner", err)
	}
}

func TestListingDelete(t *testing.T) {
	store := &fakeListings{listing: listingBy("u1", "CLOSED")}
	if err := NewListingService(store).Delete(context.Background(), "u1", listingID); err != nil || !slices.Contains(store.calls, "Delete") || store.gotUserID != "u1" {
		t.Errorf("Delete() error = %v, calls %v", err, store.calls)
	}

	store = &fakeListings{listing: listingBy("u2", "ACTIVE")}
	if err := NewListingService(store).Delete(context.Background(), "u1", listingID); !errors.Is(err, domain.ErrNotOwner) || slices.Contains(store.calls, "Delete") {
		t.Errorf("Delete() of someone else's: error = %v, calls %v", err, store.calls)
	}
}
