package service

import (
	"context"
	"errors"
	"reflect"
	"slices"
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
	list        []domain.Application
	listErr     error
	gotStatuses []string
	decideErr   error
	contactErr  error
	gotDecision string
	afterDecide *domain.Application // returned by GetByID after Decide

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
	if f.afterDecide != nil && slices.Contains(f.calls, "Decide") {
		return f.afterDecide, nil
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

func (f *fakeApplications) ListByApplicant(_ context.Context, applicantID string, statuses []string) ([]domain.Application, error) {
	f.calls = append(f.calls, "ListByApplicant")
	f.gotUser, f.gotStatuses = applicantID, statuses
	return f.list, f.listErr
}

func (f *fakeApplications) ListByListing(_ context.Context, listingID string, statuses []string) ([]domain.Application, error) {
	f.calls = append(f.calls, "ListByListing")
	f.gotListing, f.gotStatuses = listingID, statuses
	return f.list, f.listErr
}

func (f *fakeApplications) Decide(_ context.Context, id, captainID, status string) (*domain.Application, error) {
	f.calls = append(f.calls, "Decide")
	f.gotID, f.gotUser, f.gotDecision = id, captainID, status
	if f.decideErr != nil {
		return nil, f.decideErr
	}
	return f.application, nil
}

func (f *fakeApplications) Contact(_ context.Context, userID string) (*domain.Contact, error) {
	f.calls = append(f.calls, "Contact")
	f.gotUser = userID
	return &domain.Contact{UserID: userID}, f.contactErr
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

func TestApplicationListMine(t *testing.T) {
	apps := &fakeApplications{list: []domain.Application{{ID: "a1"}}}
	svc := NewApplicationService(apps, nil)
	got, err := svc.ListMine(context.Background(), "player", nil)
	if err != nil || len(got) != 1 || apps.gotUser != "player" ||
		!reflect.DeepEqual(apps.gotStatuses, []string{"PENDING", "ACCEPTED", "REJECTED", "WITHDRAWN"}) {
		t.Errorf("ListMine() = %v, %v; user %q, statuses %v; want every status", got, err, apps.gotUser, apps.gotStatuses)
	}
	if _, err := svc.ListMine(context.Background(), "player", []string{"pending"}); err != nil ||
		!reflect.DeepEqual(apps.gotStatuses, []string{"PENDING"}) {
		t.Errorf("ListMine(pending): statuses %v, %v", apps.gotStatuses, err)
	}

	apps = &fakeApplications{}
	_, err = NewApplicationService(apps, nil).ListMine(context.Background(), "player", []string{"nope"})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != "status" || len(apps.calls) != 0 {
		t.Errorf("invalid status: error = %v, calls %v", err, apps.calls)
	}
}

func TestApplicationListForListing(t *testing.T) {
	apps := &fakeApplications{list: []domain.Application{{ID: "a1"}}}
	listings := &fakeListings{listing: listingBy("captain", domain.ListingClosed)}
	svc := NewApplicationService(apps, listings)
	got, err := svc.ListForListing(context.Background(), "captain", listingID, nil)
	if err != nil || len(got) != 1 || apps.gotListing != listingID ||
		!reflect.DeepEqual(apps.gotStatuses, []string{"PENDING", "ACCEPTED", "REJECTED"}) {
		t.Errorf("ListForListing() = %v, %v; listing %q, statuses %v; want all but WITHDRAWN",
			got, err, apps.gotListing, apps.gotStatuses)
	}
	if _, err := svc.ListForListing(context.Background(), "captain", listingID, []string{"PENDING"}); err != nil ||
		!reflect.DeepEqual(apps.gotStatuses, []string{"PENDING"}) {
		t.Errorf("ListForListing(PENDING): statuses %v, %v", apps.gotStatuses, err)
	}
}

func TestApplicationListForListingErrors(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		status []string
		getErr error
		author string
		want   error
	}{
		{name: "malformed id", id: "nope", want: domain.ErrNotFound},
		{name: "unknown listing", getErr: domain.ErrNotFound, want: domain.ErrNotFound},
		{name: "someone else's listing", author: "other", want: domain.ErrNotAuthor},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.id == "" {
				tt.id = listingID
			}
			if tt.author == "" {
				tt.author = "captain"
			}
			apps := &fakeApplications{}
			listings := &fakeListings{listing: listingBy(tt.author, domain.ListingActive), getErr: tt.getErr}
			_, err := NewApplicationService(apps, listings).ListForListing(context.Background(), "captain", tt.id, tt.status)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if len(apps.calls) != 0 {
				t.Errorf("store calls = %v, want none", apps.calls)
			}
		})
	}

	_, err := NewApplicationService(&fakeApplications{}, &fakeListings{}).ListForListing(context.Background(), "captain", listingID, []string{"x"})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != "status" {
		t.Errorf("invalid status: error = %v, want a FieldError", err)
	}
}

// storedApplication is an application to listingID (by "captain") from "player".
func storedApplication(status string) *domain.Application {
	return &domain.Application{ID: applicationID, ListingID: listingID, ApplicantID: "player", Status: status}
}

func TestApplicationDecide(t *testing.T) {
	decided := storedApplication("ACCEPTED")
	apps := &fakeApplications{stored: storedApplication("PENDING"), application: decided}
	listings := &fakeListings{listing: listingBy("captain", domain.ListingActive)}
	got, err := NewApplicationService(apps, listings).Decide(context.Background(), "captain", applicationID, "accepted")
	if err != nil || got != decided || apps.gotID != applicationID || apps.gotUser != "captain" || apps.gotDecision != "ACCEPTED" {
		t.Fatalf("Decide() = %v, %v; id %q captain %q decision %q", got, err, apps.gotID, apps.gotUser, apps.gotDecision)
	}
	if listings.gotID != listingID {
		t.Errorf("read listing %q, want %q", listings.gotID, listingID)
	}
}

func TestApplicationDecideErrors(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		status    string
		stored    string // status of the stored application
		author    string
		getErr    error
		decideErr error
		after     string // status read again after Decide fails
		want      error
	}{
		{name: "invalid decision", status: "PENDING", want: nil},
		{name: "malformed id", id: "nope", want: domain.ErrNotFound},
		{name: "unknown", getErr: domain.ErrNotFound, want: domain.ErrNotFound},
		{name: "someone else's listing", author: "other", want: domain.ErrNotAuthor},
		{name: "withdrawn", stored: "WITHDRAWN", want: domain.ErrWithdrawn},
		{name: "accepted", stored: "ACCEPTED", want: domain.ErrAlreadyAnswered},
		{name: "rejected", stored: "REJECTED", want: domain.ErrAlreadyAnswered},
		{name: "withdrawn meanwhile", decideErr: domain.ErrAlreadyAnswered, after: "WITHDRAWN", want: domain.ErrWithdrawn},
		{name: "answered meanwhile", decideErr: domain.ErrAlreadyAnswered, after: "REJECTED", want: domain.ErrAlreadyAnswered},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.id == "" {
				tt.id = applicationID
			}
			if tt.status == "" {
				tt.status = "REJECTED"
			}
			if tt.stored == "" {
				tt.stored = "PENDING"
			}
			if tt.author == "" {
				tt.author = "captain"
			}
			apps := &fakeApplications{stored: storedApplication(tt.stored), getErr: tt.getErr, decideErr: tt.decideErr}
			if tt.after != "" {
				// GetByID answers PENDING first, then the status after the race.
				apps.stored = storedApplication("PENDING")
				apps.afterDecide = storedApplication(tt.after)
			}
			listings := &fakeListings{listing: listingBy(tt.author, domain.ListingActive)}
			_, err := NewApplicationService(apps, listings).Decide(context.Background(), "captain", tt.id, tt.status)
			if tt.want == nil {
				var fe *domain.FieldError
				if !errors.As(err, &fe) || fe.Field != "status" || len(apps.calls) != 0 {
					t.Errorf("error = %v, calls %v; want a FieldError and no reads", err, apps.calls)
				}
				return
			}
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if tt.decideErr == nil && slices.Contains(apps.calls, "Decide") {
				t.Errorf("calls %v: nothing should be saved", apps.calls)
			}
		})
	}
}

func TestApplicationContact(t *testing.T) {
	listings := &fakeListings{listing: listingBy("captain", domain.ListingClosed)}
	for user, want := range map[string]string{"captain": "player", "player": "captain"} {
		apps := &fakeApplications{stored: storedApplication("ACCEPTED")}
		c, err := NewApplicationService(apps, listings).Contact(context.Background(), user, applicationID)
		if err != nil || c.UserID != want {
			t.Errorf("Contact() for %s = %+v, %v; want the contact of %s", user, c, err, want)
		}
	}
}

func TestApplicationContactErrors(t *testing.T) {
	tests := []struct {
		name   string
		user   string
		id     string
		stored string
		getErr error
		want   error
	}{
		{name: "malformed id", id: "nope", want: domain.ErrNotFound},
		{name: "unknown", getErr: domain.ErrNotFound, want: domain.ErrNotFound},
		{name: "someone else", user: "other", want: domain.ErrNotParticipant},
		{name: "pending, captain", stored: "PENDING", want: domain.ErrNotAccepted},
		{name: "rejected, player", user: "player", stored: "REJECTED", want: domain.ErrNotAccepted},
		{name: "withdrawn, player", user: "player", stored: "WITHDRAWN", want: domain.ErrNotAccepted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.id == "" {
				tt.id = applicationID
			}
			if tt.user == "" {
				tt.user = "captain"
			}
			if tt.stored == "" {
				tt.stored = "ACCEPTED"
			}
			apps := &fakeApplications{stored: storedApplication(tt.stored), getErr: tt.getErr}
			listings := &fakeListings{listing: listingBy("captain", domain.ListingActive)}
			_, err := NewApplicationService(apps, listings).Contact(context.Background(), tt.user, tt.id)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if slices.Contains(apps.calls, "Contact") {
				t.Errorf("calls %v: no contact should be read", apps.calls)
			}
		})
	}
}
