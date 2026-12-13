package handler

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

type fakeApplicationService struct {
	application *domain.Application
	err         error

	gotUserID string
	gotID     string
	gotInput  *domain.ApplicationInput
	list      []domain.Application
	gotStatus []string
	contact   *domain.Contact
	gotDecide string
}

func (f *fakeApplicationService) Decide(_ context.Context, userID, id, status string) (*domain.Application, error) {
	f.gotUserID, f.gotID, f.gotDecide = userID, id, status
	return f.application, f.err
}

func (f *fakeApplicationService) Contact(_ context.Context, userID, id string) (*domain.Contact, error) {
	f.gotUserID, f.gotID = userID, id
	return f.contact, f.err
}

func (f *fakeApplicationService) ListMine(_ context.Context, userID string, status []string) ([]domain.Application, error) {
	f.gotUserID, f.gotStatus = userID, status
	return f.list, f.err
}

func (f *fakeApplicationService) ListForListing(_ context.Context, userID, listingID string, status []string) ([]domain.Application, error) {
	f.gotUserID, f.gotID, f.gotStatus = userID, listingID, status
	return f.list, f.err
}

func (f *fakeApplicationService) Withdraw(_ context.Context, userID, id string) (*domain.Application, error) {
	f.gotUserID, f.gotID = userID, id
	return f.application, f.err
}

func (f *fakeApplicationService) Apply(_ context.Context, userID, listingID string, in domain.ApplicationInput) (*domain.Application, error) {
	f.gotUserID, f.gotID, f.gotInput = userID, listingID, &in
	return f.application, f.err
}

func newApplicationHandler(svc ApplicationService) *Application {
	return NewApplication(svc, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
}

func TestApplicationApply(t *testing.T) {
	at := time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC)
	svc := &fakeApplicationService{application: &domain.Application{
		ID: "a1", ListingID: testListingID, ApplicantID: "me", Note: strPtr("hej"), Status: "PENDING", CreatedAt: at,
	}}
	h := newApplicationHandler(svc)

	rec := serve(t, h.Apply, request{method: http.MethodPost, body: `{"note": "hej"}`, signedIn: true, id: testListingID})
	if rec.Code != http.StatusCreated || svc.gotUserID != "me" || svc.gotID != testListingID || *svc.gotInput.Note != "hej" {
		t.Fatalf("status %d, user %q, id %q, input %+v", rec.Code, svc.gotUserID, svc.gotID, svc.gotInput)
	}
	want := `{"application":{"id":"a1","listingId":"` + testListingID + `","applicantId":"me","note":"hej","status":"PENDING","respondedAt":null,"createdAt":"2026-12-12T14:00:00Z"}}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body =\n%s\nwant\n%s", got, want)
	}

	// The body is optional.
	for _, body := range []string{"", "{}"} {
		rec = serve(t, h.Apply, request{method: http.MethodPost, body: body, signedIn: true, id: testListingID})
		if rec.Code != http.StatusCreated || svc.gotInput.Note != nil {
			t.Errorf("body %q: status %d, note %v", body, rec.Code, svc.gotInput.Note)
		}
	}
}

func TestApplicationApplyErrors(t *testing.T) {
	tests := []struct {
		name       string
		r          request
		err        error
		wantStatus int
		wantCode   string
	}{
		{"not signed in", request{method: "POST"}, nil, 401, "unauthorized"},
		{"not JSON", request{method: "POST", body: "{", signedIn: true}, nil, 400, "invalid_json"},
		{"note not a string", request{method: "POST", body: `{"note": 1}`, signedIn: true}, nil, 400, "invalid_json"},
		{"note too long", request{method: "POST", signedIn: true}, &domain.FieldError{Field: "note", Message: "bad"}, 400, "invalid_field"},
		{"unknown listing", request{method: "POST", signedIn: true}, domain.ErrNotFound, 404, "not_found"},
		{"own listing", request{method: "POST", signedIn: true}, domain.ErrOwnListing, 403, "own_listing"},
		{"closed listing", request{method: "POST", signedIn: true}, domain.ErrListingClosed, 409, "listing_closed"},
		{"no Discord", request{method: "POST", signedIn: true}, domain.ErrDiscordRequired, 409, "discord_required"},
		{"already applied", request{method: "POST", signedIn: true}, domain.ErrAlreadyApplied, 409, "already_applied"},
		{"database", request{method: "POST", signedIn: true}, errors.New("boom"), 500, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.r.id = testListingID
			rec := serve(t, newApplicationHandler(&fakeApplicationService{err: tt.err}).Apply, tt.r)
			body := jsonBody(t, rec)
			if rec.Code != tt.wantStatus || body["code"] != tt.wantCode {
				t.Errorf("status %d, body %v; want %d %s", rec.Code, body, tt.wantStatus, tt.wantCode)
			}
			if msg, _ := body["error"].(string); msg == "" || strings.Contains(msg, "boom") {
				t.Errorf("error message = %q", msg)
			}
		})
	}
}

func TestApplicationWithdraw(t *testing.T) {
	at := time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC)
	later := at.Add(time.Hour)
	svc := &fakeApplicationService{application: &domain.Application{
		ID: "a1", ListingID: testListingID, ApplicantID: "me", Status: "WITHDRAWN", RespondedAt: &later, CreatedAt: at,
	}}
	rec := serve(t, newApplicationHandler(svc).Withdraw, request{method: http.MethodPost, signedIn: true, id: "a1"})
	if rec.Code != http.StatusOK || svc.gotUserID != "me" || svc.gotID != "a1" {
		t.Fatalf("status %d, user %q, id %q", rec.Code, svc.gotUserID, svc.gotID)
	}
	want := `{"application":{"id":"a1","listingId":"` + testListingID + `","applicantId":"me","note":null,"status":"WITHDRAWN","respondedAt":"2026-12-12T15:00:00Z","createdAt":"2026-12-12T14:00:00Z"}}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body =\n%s\nwant\n%s", got, want)
	}
}

func TestApplicationWithdrawErrors(t *testing.T) {
	tests := []struct {
		name       string
		signedIn   bool
		err        error
		wantStatus int
		wantCode   string
	}{
		{"not signed in", false, nil, 401, "unauthorized"},
		{"unknown", true, domain.ErrNotFound, 404, "not_found"},
		{"someone else's", true, domain.ErrNotApplicant, 403, "not_applicant"},
		{"answered", true, domain.ErrAlreadyAnswered, 409, "already_answered"},
		{"database", true, errors.New("boom"), 500, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newApplicationHandler(&fakeApplicationService{err: tt.err}).Withdraw,
				request{method: "POST", signedIn: tt.signedIn, id: "a1"})
			body := jsonBody(t, rec)
			if rec.Code != tt.wantStatus || body["code"] != tt.wantCode {
				t.Errorf("status %d, body %v; want %d %s", rec.Code, body, tt.wantStatus, tt.wantCode)
			}
			if msg, _ := body["error"].(string); msg == "" || strings.Contains(msg, "boom") {
				t.Errorf("error message = %q", msg)
			}
		})
	}
}

func TestApplicationListMine(t *testing.T) {
	at := time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC)
	svc := &fakeApplicationService{list: []domain.Application{{
		ID: "a1", ListingID: testListingID, ApplicantID: "me", Status: "PENDING", CreatedAt: at, Listing: fullListing(),
	}}}
	h := newApplicationHandler(svc)
	rec := serve(t, h.ListMine, request{method: http.MethodGet, target: "/?status=PENDING,accepted&status=REJECTED", signedIn: true})
	if rec.Code != http.StatusOK || svc.gotUserID != "me" || !reflect.DeepEqual(svc.gotStatus, []string{"PENDING", "accepted", "REJECTED"}) {
		t.Fatalf("status %d, user %q, status filter %v", rec.Code, svc.gotUserID, svc.gotStatus)
	}
	a := jsonBody(t, rec)["applications"].([]any)[0].(map[string]any)
	listing, _ := a["listing"].(map[string]any)
	if a["id"] != "a1" || a["status"] != "PENDING" || a["createdAt"] != "2026-12-12T14:00:00Z" || listing["id"] != testListingID {
		t.Errorf("application = %v", a)
	}
	if author, _ := listing["author"].(map[string]any); author == nil || author["discord"] != nil {
		t.Errorf("listing author = %v; want a public profile without Discord", listing["author"])
	}
	if _, ok := a["applicant"]; ok {
		t.Error("the player's own list has an applicant field")
	}

	// No applications: an empty list, not null.
	rec = serve(t, newApplicationHandler(&fakeApplicationService{list: []domain.Application{}}).ListMine,
		request{method: http.MethodGet, signedIn: true})
	if got := strings.TrimSpace(rec.Body.String()); got != `{"applications":[]}` {
		t.Errorf("empty list body = %s", got)
	}
}

func TestApplicationListForListing(t *testing.T) {
	at := time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC)
	applicant := fullListing().Author
	svc := &fakeApplicationService{list: []domain.Application{{
		ID: "a1", ListingID: testListingID, ApplicantID: applicant.UserID, Note: strPtr("hej"), Status: "PENDING", CreatedAt: at, Applicant: &applicant,
	}}}
	rec := serve(t, newApplicationHandler(svc).ListForListing,
		request{method: http.MethodGet, target: "/?status=PENDING", signedIn: true, id: testListingID})
	if rec.Code != http.StatusOK || svc.gotUserID != "me" || svc.gotID != testListingID || !reflect.DeepEqual(svc.gotStatus, []string{"PENDING"}) {
		t.Fatalf("status %d, user %q, id %q, status filter %v", rec.Code, svc.gotUserID, svc.gotID, svc.gotStatus)
	}
	a := jsonBody(t, rec)["applications"].([]any)[0].(map[string]any)
	p, _ := a["applicant"].(map[string]any)
	if a["id"] != "a1" || a["note"] != "hej" || p == nil || p["userId"] != applicant.UserID {
		t.Errorf("application = %v", a)
	}
	if _, ok := p["discord"]; ok {
		t.Errorf("applicant = %v; the Discord tag must stay private", p)
	}
	if _, ok := a["listing"]; ok {
		t.Error("the captain's list has a listing field")
	}
}

func TestApplicationListErrors(t *testing.T) {
	tests := []struct {
		name       string
		forListing bool // ListForListing, else ListMine
		signedIn   bool
		err        error
		wantStatus int
		wantCode   string
	}{
		{"mine, not signed in", false, false, nil, 401, "unauthorized"},
		{"mine, invalid status", false, true, &domain.FieldError{Field: "status", Message: "bad"}, 400, "invalid_field"},
		{"mine, database", false, true, errors.New("boom"), 500, "internal_error"},
		{"listing, not signed in", true, false, nil, 401, "unauthorized"},
		{"listing, unknown", true, true, domain.ErrNotFound, 404, "not_found"},
		{"listing, someone else's", true, true, domain.ErrNotAuthor, 403, "not_owner"},
		{"listing, invalid status", true, true, &domain.FieldError{Field: "status", Message: "bad"}, 400, "invalid_field"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newApplicationHandler(&fakeApplicationService{err: tt.err})
			handle := h.ListMine
			if tt.forListing {
				handle = h.ListForListing
			}
			rec := serve(t, handle, request{method: "GET", signedIn: tt.signedIn, id: testListingID})
			body := jsonBody(t, rec)
			if rec.Code != tt.wantStatus || body["code"] != tt.wantCode {
				t.Errorf("status %d, body %v; want %d %s", rec.Code, body, tt.wantStatus, tt.wantCode)
			}
			if msg, _ := body["error"].(string); msg == "" || strings.Contains(msg, "boom") {
				t.Errorf("error message = %q", msg)
			}
		})
	}
}

func TestApplicationDecide(t *testing.T) {
	at := time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC)
	later := at.Add(time.Hour)
	svc := &fakeApplicationService{application: &domain.Application{
		ID: "a1", ListingID: testListingID, ApplicantID: "p1", Status: "ACCEPTED", RespondedAt: &later, CreatedAt: at,
	}}
	rec := serve(t, newApplicationHandler(svc).Decide, request{method: http.MethodPatch, body: `{"status": "ACCEPTED"}`, signedIn: true, id: "a1"})
	if rec.Code != http.StatusOK || svc.gotUserID != "me" || svc.gotID != "a1" || svc.gotDecide != "ACCEPTED" {
		t.Fatalf("status %d, user %q, id %q, decision %q", rec.Code, svc.gotUserID, svc.gotID, svc.gotDecide)
	}
	a := jsonBody(t, rec)["application"].(map[string]any)
	if a["status"] != "ACCEPTED" || a["respondedAt"] != "2026-12-12T15:00:00Z" {
		t.Errorf("application = %v", a)
	}
}

func TestApplicationContact(t *testing.T) {
	svc := &fakeApplicationService{contact: &domain.Contact{UserID: "p1", Username: strPtr("nyxie"), Discord: strPtr("nyx_tag")}}
	rec := serve(t, newApplicationHandler(svc).Contact, request{method: http.MethodGet, signedIn: true, id: "a1"})
	want := `{"contact":{"userId":"p1","username":"nyxie","discord":"nyx_tag"}}`
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != want || svc.gotID != "a1" || svc.gotUserID != "me" {
		t.Errorf("status %d, body %s; want %s", rec.Code, got, want)
	}
}

func TestApplicationDecideContactErrors(t *testing.T) {
	tests := []struct {
		name       string
		contact    bool // Contact, else Decide
		r          request
		err        error
		wantStatus int
		wantCode   string
	}{
		{"decide, not signed in", false, request{method: "PATCH", body: "{}"}, nil, 401, "unauthorized"},
		{"decide, not JSON", false, request{method: "PATCH", body: "{", signedIn: true}, nil, 400, "invalid_json"},
		{"decide, invalid status", false, request{method: "PATCH", body: "{}", signedIn: true}, &domain.FieldError{Field: "status", Message: "bad"}, 400, "invalid_field"},
		{"decide, unknown", false, request{method: "PATCH", body: "{}", signedIn: true}, domain.ErrNotFound, 404, "not_found"},
		{"decide, not the captain", false, request{method: "PATCH", body: "{}", signedIn: true}, domain.ErrNotAuthor, 403, "not_owner"},
		{"decide, withdrawn", false, request{method: "PATCH", body: "{}", signedIn: true}, domain.ErrWithdrawn, 409, "application_withdrawn"},
		{"decide, answered", false, request{method: "PATCH", body: "{}", signedIn: true}, domain.ErrAlreadyAnswered, 409, "already_answered"},
		{"contact, not signed in", true, request{method: "GET"}, nil, 401, "unauthorized"},
		{"contact, unknown", true, request{method: "GET", signedIn: true}, domain.ErrNotFound, 404, "not_found"},
		{"contact, someone else", true, request{method: "GET", signedIn: true}, domain.ErrNotParticipant, 403, "not_participant"},
		{"contact, not accepted", true, request{method: "GET", signedIn: true}, domain.ErrNotAccepted, 403, "not_accepted"},
		{"contact, database", true, request{method: "GET", signedIn: true}, errors.New("boom"), 500, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newApplicationHandler(&fakeApplicationService{err: tt.err})
			handle := h.Decide
			if tt.contact {
				handle = h.Contact
			}
			tt.r.id = "a1"
			rec := serve(t, handle, tt.r)
			body := jsonBody(t, rec)
			if rec.Code != tt.wantStatus || body["code"] != tt.wantCode {
				t.Errorf("status %d, body %v; want %d %s", rec.Code, body, tt.wantStatus, tt.wantCode)
			}
			if msg, _ := body["error"].(string); msg == "" || strings.Contains(msg, "boom") {
				t.Errorf("error message = %q", msg)
			}
		})
	}
}
