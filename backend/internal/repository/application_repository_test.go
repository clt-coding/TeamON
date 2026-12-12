package repository

import (
	"context"
	"errors"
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
