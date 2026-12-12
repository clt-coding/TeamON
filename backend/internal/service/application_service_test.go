package service

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// fakeApplications records what it was asked and returns the configured values.
type fakeApplications struct {
	application *domain.Application
	noDiscord   bool
	discordErr  error
	createErr   error

	stored      *domain.Application // returned by GetByID
	getErr      error
	withdrawErr error

	calls      []string
	gotID      string
	gotListing string
	gotUser    string
	gotNote    *string
}

func (f *fakeApplications) Create(_ context.Context, listingID, applicantID string, note *string) (*domain.Application, error) {
	f.calls = append(f.calls, "Create")
	f.gotListing, f.gotUser, f.gotNote = listingID, applicantID, note
	if f.createErr != nil {
		return nil, f.createErr
	}
	return f.application, nil
}

func (f *fakeApplications) HasDiscord(_ context.Context, userID string) (bool, error) {
	f.calls = append(f.calls, "HasDiscord")
	return !f.noDiscord, f.discordErr
}

func (f *fakeApplications) GetByID(_ context.Context, id string) (*domain.Application, error) {
	f.calls = append(f.calls, "GetByID")
	f.gotID = id
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.stored, nil
}

func (f *fakeApplications) Withdraw(_ context.Context, id, applicantID string) (*domain.Application, error) {
	f.calls = append(f.calls, "Withdraw")
	f.gotID, f.gotUser = id, applicantID
	if f.withdrawErr != nil {
		return nil, f.withdrawErr
	}
	return f.application, nil
}

func TestApplicationApply(t *testing.T) {
	apps := &fakeApplications{application: &domain.Application{ID: "a1", Status: domain.ApplicationPending}}
	listings := &fakeListings{listing: listingBy("captain", domain.ListingActive)}
	svc := NewApplicationService(apps, listings)

	got, err := svc.Apply(context.Background(), "player", listingID, domain.ApplicationInput{Note: strPtr("  hej ")})
	if err != nil || got != apps.application {
		t.Fatalf("Apply() = %v, %v", got, err)
	}
	if apps.gotListing != listingID || apps.gotUser != "player" || *apps.gotNote != "hej" {
		t.Errorf("saved listing %q, user %q, note %v; want the trimmed note", apps.gotListing, apps.gotUser, apps.gotNote)
	}
}

func TestApplicationApplyErrors(t *testing.T) {
	tests := []struct {
		name      string
		listingID string
		listing   *domain.Listing
		getErr    error
		apps      fakeApplications
		note      *string
		want      error
		wantCalls []string // of the application store
	}{
		{name: "malformed id", listingID: "nope", want: domain.ErrNotFound},
		{name: "unknown listing", getErr: domain.ErrNotFound, want: domain.ErrNotFound},
		{name: "own listing", listing: listingBy("player", domain.ListingActive), want: domain.ErrOwnListing},
		{name: "closed listing", listing: listingBy("captain", domain.ListingClosed), want: domain.ErrListingClosed},
		{name: "no Discord", apps: fakeApplications{noDiscord: true}, want: domain.ErrDiscordRequired, wantCalls: []string{"HasDiscord"}},
		{name: "Discord check fails", apps: fakeApplications{discordErr: errBoom}, want: errBoom, wantCalls: []string{"HasDiscord"}},
		{name: "already applied", apps: fakeApplications{createErr: domain.ErrAlreadyApplied}, want: domain.ErrAlreadyApplied, wantCalls: []string{"HasDiscord", "Create"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.listingID == "" {
				tt.listingID = listingID
			}
			if tt.listing == nil {
				tt.listing = listingBy("captain", domain.ListingActive)
			}
			listings := &fakeListings{listing: tt.listing, getErr: tt.getErr}
			_, err := NewApplicationService(&tt.apps, listings).Apply(context.Background(), "player", tt.listingID, domain.ApplicationInput{})
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if !reflect.DeepEqual(tt.apps.calls, tt.wantCalls) {
				t.Errorf("store calls = %v, want %v", tt.apps.calls, tt.wantCalls)
			}
		})
	}

	// A too long note is rejected before anything is read.
	apps, listings := &fakeApplications{}, &fakeListings{}
	_, err := NewApplicationService(apps, listings).Apply(context.Background(), "player", listingID,
		domain.ApplicationInput{Note: strPtr(strings.Repeat("a", domain.MaxApplicationNoteLength+1))})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != "note" || len(apps.calls)+len(listings.calls) != 0 {
		t.Errorf("long note: error = %v, calls %v %v", err, apps.calls, listings.calls)
	}
}

const applicationID = "a1a1a1a1-0000-4000-8000-000000000003"

func applicationOf(applicant, status string) *domain.Application {
	return &domain.Application{ID: applicationID, ApplicantID: applicant, Status: status}
}

func TestApplicationWithdraw(t *testing.T) {
	withdrawn := applicationOf("player", domain.ApplicationWithdrawn)
	apps := &fakeApplications{stored: applicationOf("player", domain.ApplicationPending), application: withdrawn}
	got, err := NewApplicationService(apps, nil).Withdraw(context.Background(), "player", applicationID)
	if err != nil || got != withdrawn || apps.gotID != applicationID || apps.gotUser != "player" {
		t.Fatalf("Withdraw() = %v, %v; id %q user %q", got, err, apps.gotID, apps.gotUser)
	}

	// Already withdrawn: returned unchanged.
	apps = &fakeApplications{stored: withdrawn}
	got, err = NewApplicationService(apps, nil).Withdraw(context.Background(), "player", applicationID)
	if err != nil || got != withdrawn || !reflect.DeepEqual(apps.calls, []string{"GetByID"}) {
		t.Errorf("Withdraw(withdrawn) = %v, %v; calls %v", got, err, apps.calls)
	}
}

func TestApplicationWithdrawErrors(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		apps      fakeApplications
		want      error
		wantCalls []string
	}{
		{name: "malformed id", id: "nope", want: domain.ErrNotFound},
		{name: "unknown", apps: fakeApplications{getErr: domain.ErrNotFound}, want: domain.ErrNotFound, wantCalls: []string{"GetByID"}},
		{name: "someone else's", apps: fakeApplications{stored: applicationOf("other", domain.ApplicationPending)}, want: domain.ErrNotApplicant, wantCalls: []string{"GetByID"}},
		{name: "accepted", apps: fakeApplications{stored: applicationOf("player", "ACCEPTED")}, want: domain.ErrAlreadyAnswered, wantCalls: []string{"GetByID"}},
		{name: "rejected", apps: fakeApplications{stored: applicationOf("player", "REJECTED")}, want: domain.ErrAlreadyAnswered, wantCalls: []string{"GetByID"}},
		{name: "answered meanwhile", apps: fakeApplications{stored: applicationOf("player", domain.ApplicationPending), withdrawErr: domain.ErrAlreadyAnswered}, want: domain.ErrAlreadyAnswered, wantCalls: []string{"GetByID", "Withdraw"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.id == "" {
				tt.id = applicationID
			}
			_, err := NewApplicationService(&tt.apps, nil).Withdraw(context.Background(), "player", tt.id)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if !reflect.DeepEqual(tt.apps.calls, tt.wantCalls) {
				t.Errorf("store calls = %v, want %v", tt.apps.calls, tt.wantCalls)
			}
		})
	}
}
