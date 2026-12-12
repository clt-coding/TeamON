package handler

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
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
	want := `{"application":{"id":"a1","listingId":"` + testListingID + `","applicantId":"me","note":"hej","status":"PENDING","createdAt":"2026-12-12T14:00:00Z"}}`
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
