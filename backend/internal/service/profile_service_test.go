package service

import (
	"context"
	"errors"
	"testing"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// fakeProfiles records what it was asked and returns the configured profile.
type fakeProfiles struct {
	profile *domain.Profile
	err     error
	getErr  error // of GetByUserID only

	gotUserID   string
	gotUsername string
	gotInput    *domain.ProfileInput
}

func (f *fakeProfiles) GetByUserID(_ context.Context, userID string) (*domain.Profile, error) {
	f.gotUserID = userID
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.profile, f.err
}

func (f *fakeProfiles) GetPublicByUsername(_ context.Context, username string) (*domain.Profile, error) {
	f.gotUsername = username
	return f.profile, f.err
}

func (f *fakeProfiles) Upsert(_ context.Context, userID string, in domain.ProfileInput) (*domain.Profile, error) {
	f.gotUserID, f.gotInput = userID, &in
	return f.profile, f.err
}

func strPtr(s string) *string { return &s }

func TestProfileGetOwn(t *testing.T) {
	want := &domain.Profile{UserID: "u1", DiscordTag: strPtr("nyxie")}
	store := &fakeProfiles{profile: want}

	got, err := NewProfileService(store).GetOwn(context.Background(), "u1")
	if err != nil || got != want || store.gotUserID != "u1" {
		t.Errorf("GetOwn() = %v, %v; asked for %q", got, err, store.gotUserID)
	}
}

func TestProfileUpdateOwnSavesTheNormalizedInput(t *testing.T) {
	saved := &domain.Profile{UserID: "u1"}
	store := &fakeProfiles{profile: saved}

	got, err := NewProfileService(store).UpdateOwn(context.Background(), "u1", domain.ProfileInput{
		DiscordTag: strPtr("  nyxie "), CountryCode: strPtr("pl"),
	})
	if err != nil || got != saved {
		t.Fatalf("UpdateOwn() = %v, %v", got, err)
	}
	in := store.gotInput
	if store.gotUserID != "u1" || in == nil || *in.DiscordTag != "nyxie" || *in.CountryCode != "PL" || in.Gender != "UNSPECIFIED" {
		t.Errorf("saved %+v for %q, want the normalized input for u1", in, store.gotUserID)
	}
}

func TestProfileUpdateOwnInvalid(t *testing.T) {
	store := &fakeProfiles{}

	_, err := NewProfileService(store).UpdateOwn(context.Background(), "u1", domain.ProfileInput{CountryCode: strPtr("Poland")})

	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != "countryCode" {
		t.Errorf("error = %v, want a FieldError for countryCode", err)
	}
	if store.gotInput != nil {
		t.Error("an invalid profile was saved")
	}
}

func TestProfileUpdateOwnStoreError(t *testing.T) {
	_, err := NewProfileService(&fakeProfiles{err: errBoom}).UpdateOwn(context.Background(), "u1", domain.ProfileInput{})
	if !errors.Is(err, errBoom) {
		t.Errorf("error = %v, want the store's error", err)
	}
}

func TestProfileGetPublic(t *testing.T) {
	store := &fakeProfiles{profile: &domain.Profile{UserID: "u1", DiscordTag: strPtr("secret"), BirthDate: strPtr("2005-03-14")}}

	got, err := NewProfileService(store).GetPublic(context.Background(), " Nyxie ")
	if err != nil {
		t.Fatalf("GetPublic() error = %v", err)
	}
	if store.gotUsername != "Nyxie" {
		t.Errorf("looked up %q, want the trimmed username", store.gotUsername)
	}
	if got.UserID != "u1" || got.DiscordTag != nil || got.BirthDate != nil {
		t.Errorf("GetPublic() = %+v, want the profile without Discord and the birth date", got)
	}
}

func TestProfileGetPublicErrors(t *testing.T) {
	// A username that can't exist doesn't reach the database.
	store := &fakeProfiles{err: errBoom}
	if _, err := NewProfileService(store).GetPublic(context.Background(), "no spaces allowed"); !errors.Is(err, domain.ErrNotFound) || store.gotUsername != "" {
		t.Errorf("invalid username: error = %v, looked up %q; want ErrNotFound without a lookup", err, store.gotUsername)
	}

	for _, storeErr := range []error{domain.ErrNotFound, errBoom} {
		if _, err := NewProfileService(&fakeProfiles{err: storeErr}).GetPublic(context.Background(), "nyxie"); !errors.Is(err, storeErr) {
			t.Errorf("error = %v, want %v", err, storeErr)
		}
	}
}

func TestProfileUpdateOwnKeepsDiscord(t *testing.T) {
	// A saved Discord can't be removed…
	store := &fakeProfiles{profile: &domain.Profile{UserID: "u1", DiscordTag: strPtr("nyxie")}}
	_, err := NewProfileService(store).UpdateOwn(context.Background(), "u1", domain.ProfileInput{DiscordTag: strPtr("  ")})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != "discord" || store.gotInput != nil {
		t.Errorf("removing Discord: error = %v, saved %v; want a FieldError for discord and no save", err, store.gotInput)
	}

	// …but it can be changed.
	if _, err := NewProfileService(store).UpdateOwn(context.Background(), "u1", domain.ProfileInput{DiscordTag: strPtr("nyx2")}); err != nil {
		t.Errorf("changing Discord: %v", err)
	}

	// Without one saved, it may stay empty (also for a new profile).
	for _, store := range []*fakeProfiles{
		{profile: &domain.Profile{UserID: "u1"}},
		{profile: &domain.Profile{UserID: "u1"}, getErr: domain.ErrNotFound},
	} {
		if _, err := NewProfileService(store).UpdateOwn(context.Background(), "u1", domain.ProfileInput{}); err != nil || store.gotInput == nil {
			t.Errorf("no Discord before or after: %v", err)
		}
	}
}
