package repository

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

func TestApplicationCreate(t *testing.T) {
	db := testDB(t)
	apps := NewApplicationRepository(db)
	listings := NewListingRepository(db)
	ctx := context.Background()
	captain, _ := newCaptain(t, db, nil, []string{}, []string{})
	player, _ := newCaptain(t, db, nil, []string{}, []string{})
	listing := mustCreate(t, listings, captain, listingInput("Duo"))

	before := time.Now().Add(-time.Minute)
	a, err := apps.Create(ctx, listing.ID, player, ptr("Gram supportem"))
	if err != nil {
		t.Fatal(err)
	}
	if !domain.IsUUID(a.ID) || a.ListingID != listing.ID || a.ApplicantID != player ||
		a.Status != domain.ApplicationPending || *a.Note != "Gram supportem" || a.CreatedAt.Before(before) {
		t.Errorf("created = %+v", a)
	}

	// Only one open application per player and listing.
	if _, err := apps.Create(ctx, listing.ID, player, nil); !errors.Is(err, domain.ErrAlreadyApplied) {
		t.Errorf("second application: error = %v, want ErrAlreadyApplied", err)
	}
	// After it is withdrawn the player may apply again.
	exec(t, db, `update applications set status = 'WITHDRAWN', responded_at = now() where id = $1`, a.ID)
	if _, err := apps.Create(ctx, listing.ID, player, nil); err != nil {
		t.Errorf("application after withdrawing: %v", err)
	}

	if _, err := apps.Create(ctx, listing.ID, captain, nil); !errors.Is(err, domain.ErrOwnListing) {
		t.Errorf("own listing: error = %v, want ErrOwnListing", err)
	}

	if _, err := listings.Close(ctx, listing.ID, captain); err != nil {
		t.Fatal(err)
	}
	other, _ := newCaptain(t, db, nil, []string{}, []string{})
	if _, err := apps.Create(ctx, listing.ID, other, nil); !errors.Is(err, domain.ErrListingClosed) {
		t.Errorf("closed listing: error = %v, want ErrListingClosed", err)
	}

	if _, err := apps.Create(cancelled(), listing.ID, other, nil); err == nil {
		t.Error("cancelled context: no error")
	}
}

func TestApplicationHasDiscord(t *testing.T) {
	db := testDB(t)
	apps := NewApplicationRepository(db)
	ctx := context.Background()

	withTag, _ := newCaptain(t, db, nil, []string{}, []string{}) // saves "secret_tag"
	if has, err := apps.HasDiscord(ctx, withTag); err != nil || !has {
		t.Errorf("HasDiscord(with a tag) = %v, %v; want true", has, err)
	}
	exec(t, db, `update player_profiles set discord_tag = null where user_id = $1`, withTag)
	if has, err := apps.HasDiscord(ctx, withTag); err != nil || has {
		t.Errorf("HasDiscord(without a tag) = %v, %v; want false", has, err)
	}
	noProfile, _ := newPlayer(t, db)
	if has, err := apps.HasDiscord(ctx, noProfile); err != nil || has {
		t.Errorf("HasDiscord(no profile) = %v, %v; want false", has, err)
	}
}

func TestApplicationWithdraw(t *testing.T) {
	db := testDB(t)
	apps := NewApplicationRepository(db)
	ctx := context.Background()
	captain, _ := newCaptain(t, db, nil, []string{}, []string{})
	player, _ := newCaptain(t, db, nil, []string{}, []string{})
	listing := mustCreate(t, NewListingRepository(db), captain, listingInput("Duo"))
	a, err := apps.Create(ctx, listing.ID, player, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.RespondedAt != nil {
		t.Errorf("new application: respondedAt = %v, want nil", a.RespondedAt)
	}

	got, err := apps.GetByID(ctx, a.ID)
	if err != nil || got.ID != a.ID || got.Status != domain.ApplicationPending || got.ApplicantID != player {
		t.Errorf("GetByID() = %+v, %v", got, err)
	}
	if _, err := apps.GetByID(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetByID(unknown) error = %v, want ErrNotFound", err)
	}

	// Only the applicant's own pending application.
	if _, err := apps.Withdraw(ctx, a.ID, captain); !errors.Is(err, domain.ErrAlreadyAnswered) {
		t.Errorf("Withdraw(someone else's) error = %v, want ErrAlreadyAnswered", err)
	}
	w, err := apps.Withdraw(ctx, a.ID, player)
	if err != nil || w.Status != domain.ApplicationWithdrawn || w.RespondedAt == nil {
		t.Fatalf("Withdraw() = %+v, %v", w, err)
	}
	if _, err := apps.Withdraw(ctx, a.ID, player); !errors.Is(err, domain.ErrAlreadyAnswered) {
		t.Errorf("Withdraw(twice) error = %v, want ErrAlreadyAnswered", err)
	}

	// The captain's answer stays.
	b, err := apps.Create(ctx, listing.ID, player, nil)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, db, `update applications set status = 'ACCEPTED', responded_at = now() where id = $1`, b.ID)
	if _, err := apps.Withdraw(ctx, b.ID, player); !errors.Is(err, domain.ErrAlreadyAnswered) {
		t.Errorf("Withdraw(accepted) error = %v, want ErrAlreadyAnswered", err)
	}
	if got, _ := apps.GetByID(ctx, b.ID); got.Status != "ACCEPTED" {
		t.Errorf("accepted application is now %s", got.Status)
	}
}

func TestApplicationLists(t *testing.T) {
	db := testDB(t)
	apps := NewApplicationRepository(db)
	listings := NewListingRepository(db)
	ctx := context.Background()
	captain, captainName := newCaptain(t, db, nil, []string{}, []string{})
	player, playerName := newCaptain(t, db, ptr("GOLD"), []string{"PL"}, []string{})
	other, _ := newCaptain(t, db, nil, []string{}, []string{})
	first := mustCreate(t, listings, captain, listingInput("Pierwsze"))
	second := mustCreate(t, listings, captain, listingInput("Drugie"))

	a1, err := apps.Create(ctx, first.ID, player, ptr("hej"))
	if err != nil {
		t.Fatal(err)
	}
	a2, err := apps.Create(ctx, second.ID, player, nil)
	if err != nil {
		t.Fatal(err)
	}
	a3, err := apps.Create(ctx, first.ID, other, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := apps.Withdraw(ctx, a2.ID, player); err != nil {
		t.Fatal(err)
	}
	all := []string{"PENDING", "ACCEPTED", "REJECTED", "WITHDRAWN"}

	// The player's own applications, newest first, with their listings.
	mine, err := apps.ListByApplicant(ctx, player, all)
	if err != nil {
		t.Fatal(err)
	}
	if got := applicationIDs(mine); !reflect.DeepEqual(got, []string{a2.ID, a1.ID}) {
		t.Fatalf("ListByApplicant() = %v, want [%s %s]", got, a2.ID, a1.ID)
	}
	l := mine[1].Listing
	if l == nil || l.ID != first.ID || l.Title != "Pierwsze" || *l.Author.Username != captainName || l.Author.DiscordTag != nil {
		t.Errorf("listing = %+v; want the first listing with a public author", l)
	}
	if mine[0].Status != "WITHDRAWN" || *mine[1].Note != "hej" || mine[1].Applicant != nil {
		t.Errorf("applications = %+v", mine)
	}
	pending, err := apps.ListByApplicant(ctx, player, []string{"PENDING"})
	if err != nil || !reflect.DeepEqual(applicationIDs(pending), []string{a1.ID}) {
		t.Errorf("ListByApplicant(PENDING) = %v, %v", applicationIDs(pending), err)
	}

	// The applications to a listing, with the applicants' public profiles.
	received, err := apps.ListByListing(ctx, first.ID, all)
	if err != nil {
		t.Fatal(err)
	}
	if got := applicationIDs(received); !reflect.DeepEqual(got, []string{a3.ID, a1.ID}) {
		t.Fatalf("ListByListing() = %v, want [%s %s]", got, a3.ID, a1.ID)
	}
	p := received[1].Applicant
	if p == nil || p.UserID != player || *p.Username != playerName || *p.RankTier != "GOLD" || p.DiscordTag != nil {
		t.Errorf("applicant = %+v; want the public profile without Discord", p)
	}
	none, err := apps.ListByListing(ctx, second.ID, []string{"PENDING"})
	if err != nil || len(none) != 0 || none == nil {
		t.Errorf("ListByListing(no match) = %#v, %v; want an empty list", none, err)
	}

	if _, err := apps.ListByApplicant(cancelled(), player, all); err == nil {
		t.Error("ListByApplicant(cancelled) gave no error")
	}
	if _, err := apps.ListByListing(cancelled(), first.ID, all); err == nil {
		t.Error("ListByListing(cancelled) gave no error")
	}
}

func applicationIDs(list []domain.Application) []string {
	ids := make([]string, len(list))
	for i, a := range list {
		ids[i] = a.ID
	}
	return ids
}

func TestApplicationDecide(t *testing.T) {
	db := testDB(t)
	apps := NewApplicationRepository(db)
	ctx := context.Background()
	captain, _ := newCaptain(t, db, nil, []string{}, []string{})
	player, _ := newCaptain(t, db, nil, []string{}, []string{})
	other, _ := newCaptain(t, db, nil, []string{}, []string{})
	listing := mustCreate(t, NewListingRepository(db), captain, listingInput("Duo"))
	a, err := apps.Create(ctx, listing.ID, player, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Only the listing's captain.
	if _, err := apps.Decide(ctx, a.ID, other, "ACCEPTED"); !errors.Is(err, domain.ErrAlreadyAnswered) {
		t.Errorf("Decide(not the captain) error = %v, want ErrAlreadyAnswered", err)
	}
	got, err := apps.Decide(ctx, a.ID, captain, "ACCEPTED")
	if err != nil || got.Status != "ACCEPTED" || got.RespondedAt == nil {
		t.Fatalf("Decide() = %+v, %v", got, err)
	}
	// The answer stays.
	if _, err := apps.Decide(ctx, a.ID, captain, "REJECTED"); !errors.Is(err, domain.ErrAlreadyAnswered) {
		t.Errorf("Decide(again) error = %v, want ErrAlreadyAnswered", err)
	}
	if got, _ := apps.GetByID(ctx, a.ID); got.Status != "ACCEPTED" {
		t.Errorf("status after a second decision = %s, want ACCEPTED", got.Status)
	}

	// A withdrawn application can't be answered.
	b, err := apps.Create(ctx, listing.ID, other, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := apps.Withdraw(ctx, b.ID, other); err != nil {
		t.Fatal(err)
	}
	if _, err := apps.Decide(ctx, b.ID, captain, "REJECTED"); !errors.Is(err, domain.ErrAlreadyAnswered) {
		t.Errorf("Decide(withdrawn) error = %v, want ErrAlreadyAnswered", err)
	}
}

func TestApplicationContact(t *testing.T) {
	db := testDB(t)
	apps := NewApplicationRepository(db)
	ctx := context.Background()

	withTag, name := newCaptain(t, db, nil, []string{}, []string{}) // saves "secret_tag"
	c, err := apps.Contact(ctx, withTag)
	if err != nil || c.UserID != withTag || *c.Username != name || c.Discord == nil || *c.Discord != "secret_tag" {
		t.Errorf("Contact() = %+v, %v", c, err)
	}
	noProfile, _ := newPlayer(t, db)
	if c, err := apps.Contact(ctx, noProfile); err != nil || c.Discord != nil {
		t.Errorf("Contact(no profile) = %+v, %v; want no Discord", c, err)
	}
	if _, err := apps.Contact(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Contact(unknown) error = %v, want ErrNotFound", err)
	}
}
