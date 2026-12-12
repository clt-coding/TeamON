package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
	"github.com/clt-coding/TeamON/backend/internal/service"
)

const testListingID = "8b6f0d2e-0000-4000-8000-000000000001"

type fakeListingService struct {
	listing *domain.Listing
	page    *service.ListingPage
	err     error

	gotUserID string
	gotID     string
	gotInput  *domain.ListingInput
	gotPatch  *domain.ListingPatch
	gotQuery  *domain.ListingQuery
}

func (f *fakeListingService) Create(_ context.Context, userID string, in domain.ListingInput) (*domain.Listing, error) {
	f.gotUserID, f.gotInput = userID, &in
	return f.listing, f.err
}

func (f *fakeListingService) Get(_ context.Context, id string) (*domain.Listing, error) {
	f.gotID = id
	return f.listing, f.err
}

func (f *fakeListingService) List(_ context.Context, q domain.ListingQuery) (*service.ListingPage, error) {
	f.gotQuery = &q
	return f.page, f.err
}

func (f *fakeListingService) ListMine(_ context.Context, userID string, q domain.ListingQuery) (*service.ListingPage, error) {
	f.gotUserID, f.gotQuery = userID, &q
	return f.page, f.err
}

func (f *fakeListingService) Update(_ context.Context, userID, id string, in domain.ListingInput) (*domain.Listing, error) {
	f.gotUserID, f.gotID, f.gotInput = userID, id, &in
	return f.listing, f.err
}

func (f *fakeListingService) Patch(_ context.Context, userID, id string, p domain.ListingPatch) (*domain.Listing, error) {
	f.gotUserID, f.gotID, f.gotPatch = userID, id, &p
	return f.listing, f.err
}

func (f *fakeListingService) Close(_ context.Context, userID, id string) (*domain.Listing, error) {
	f.gotUserID, f.gotID = userID, id
	return f.listing, f.err
}

func (f *fakeListingService) Delete(_ context.Context, userID, id string) error {
	f.gotUserID, f.gotID = userID, id
	return f.err
}

func fullListing() *domain.Listing {
	at := time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC)
	closed := at.Add(2 * time.Hour)
	return &domain.Listing{
		ID: testListingID, Type: "TEAM", Title: "Szukamy junglera", Description: "Gramy wieczorami",
		Roles: []string{"JUNGLE"}, Slots: 2, GameModes: []string{"FLEX"}, MinRank: strPtr("SILVER"), MaxRank: strPtr("GOLD"),
		Languages: []string{"PL"}, Commitment: "PERMANENT", VoiceRequired: true, Status: "CLOSED", ClosedAt: &closed,
		CreatedAt: at, UpdatedAt: at.Add(time.Hour), Author: *fullProfile(),
	}
}

type request struct {
	method   string
	target   string
	body     string
	signedIn bool
	id       string // the {id} path value
}

// serve runs a handler, signed in as "me" if r.signedIn.
func serve(t *testing.T, handle http.HandlerFunc, r request) *httptest.ResponseRecorder {
	t.Helper()
	if r.target == "" {
		r.target = "/"
	}
	req := httptest.NewRequest(r.method, r.target, strings.NewReader(r.body))
	if r.signedIn {
		req = req.WithContext(httpx.WithAuth(req.Context(), httpx.Auth{UserID: "me", RegistrationComplete: true}))
	}
	if r.id != "" {
		req.SetPathValue("id", r.id)
	}
	rec := httptest.NewRecorder()
	handle(rec, req)
	return rec
}

func jsonBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return body
}

func newListingHandler(svc ListingService) (*Listing, *bytes.Buffer) {
	var logs bytes.Buffer
	return NewListing(svc, slog.New(slog.NewTextHandler(&logs, nil))), &logs
}

func TestListingJSON(t *testing.T) {
	svc := &fakeListingService{listing: fullListing()}
	h, _ := newListingHandler(svc)
	rec := serve(t, h.Get, request{method: http.MethodGet, signedIn: true, id: testListingID})

	if rec.Code != http.StatusOK || svc.gotID != testListingID {
		t.Fatalf("status = %d, asked for %q", rec.Code, svc.gotID)
	}
	listing := jsonBody(t, rec)["listing"].(map[string]any)
	author := listing["author"].(map[string]any)
	delete(listing, "author")
	want := map[string]any{
		"id": testListingID, "type": "TEAM", "title": "Szukamy junglera", "description": "Gramy wieczorami",
		"roles": []any{"JUNGLE"}, "slots": 2.0, "gameModes": []any{"FLEX"}, "minRank": "SILVER", "maxRank": "GOLD",
		"languages": []any{"PL"}, "commitment": "PERMANENT", "voiceRequired": true, "status": "CLOSED",
		"closedAt": "2026-12-09T16:00:00Z", "createdAt": "2026-12-09T14:00:00Z", "updatedAt": "2026-12-09T15:00:00Z",
	}
	if !reflect.DeepEqual(listing, want) {
		t.Errorf("listing =\n%v\nwant\n%v", listing, want)
	}
	if _, ok := author["discord"]; ok || author["username"] != "nyxie" || author["status"] != "OFFLINE" || len(author) != 21 {
		t.Errorf("author = %v; want the public profile without Discord", author)
	}
}

func TestListingEmptyListsAreArrays(t *testing.T) {
	h, _ := newListingHandler(&fakeListingService{listing: &domain.Listing{ID: testListingID}})
	rec := serve(t, h.Get, request{method: http.MethodGet, signedIn: true, id: testListingID})
	listing := jsonBody(t, rec)["listing"].(map[string]any)
	for _, key := range []string{"roles", "gameModes", "languages"} {
		if list, ok := listing[key].([]any); !ok || len(list) != 0 {
			t.Errorf("%s = %v, want []", key, listing[key])
		}
	}
	if v, ok := listing["closedAt"]; !ok || v != nil {
		t.Errorf("closedAt = %v, want null", v)
	}
}

func TestListingList(t *testing.T) {
	svc := &fakeListingService{page: &service.ListingPage{Listings: []domain.Listing{*fullListing()}, NextCursor: "abc"}}
	h, _ := newListingHandler(svc)
	rec := serve(t, h.List, request{
		method: http.MethodGet, signedIn: true,
		target: "/?type=duo&gameModes=FLEX,ARAM&gameModes=CLASSIC&roles=MID&minRank=GOLD&maxRank=DIAMOND&language=PL" +
			"&voiceRequired=true&champions=Lux,Ahri&q=wiecz%C3%B3r&author=nyxie&status=CLOSED&sort=oldest&limit=5&cursor=xyz",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	want := domain.ListingQuery{
		Type: "duo", GameModes: []string{"FLEX", "ARAM", "CLASSIC"}, Roles: []string{"MID"}, MinRank: "GOLD", MaxRank: "DIAMOND",
		Language: "PL", VoiceRequired: "true", Champions: []string{"Lux", "Ahri"}, Query: "wieczór", Author: "nyxie",
		Status: []string{"CLOSED"}, Sort: "oldest", Limit: "5", Cursor: "xyz",
	}
	if !reflect.DeepEqual(*svc.gotQuery, want) {
		t.Errorf("query =\n%+v\nwant\n%+v", *svc.gotQuery, want)
	}
	body := jsonBody(t, rec)
	if list := body["listings"].([]any); len(list) != 1 || body["nextCursor"] != "abc" {
		t.Errorf("body = %v", body)
	}
}

func TestListingListLastPage(t *testing.T) {
	svc := &fakeListingService{page: &service.ListingPage{Listings: []domain.Listing{}}}
	h, _ := newListingHandler(svc)
	rec := serve(t, h.List, request{method: http.MethodGet, signedIn: true})
	body := jsonBody(t, rec)
	if list, ok := body["listings"].([]any); !ok || len(list) != 0 || body["nextCursor"] != nil {
		t.Errorf("body = %v, want no listings and a null cursor", body)
	}
	if v, ok := body["nextCursor"]; !ok || v != nil {
		t.Errorf("nextCursor = %v, want null", v)
	}
}

func TestListingListMine(t *testing.T) {
	svc := &fakeListingService{page: &service.ListingPage{Listings: []domain.Listing{}}}
	h, _ := newListingHandler(svc)
	rec := serve(t, h.ListMine, request{method: http.MethodGet, target: "/?status=ACTIVE", signedIn: true})
	if rec.Code != http.StatusOK || svc.gotUserID != "me" || svc.gotQuery.Status[0] != "ACTIVE" {
		t.Errorf("status %d, user %q, query %+v", rec.Code, svc.gotUserID, svc.gotQuery)
	}
}

func TestListingCreateUpdate(t *testing.T) {
	body := `{"type": "TEAM", "title": "Szukamy", "description": "Opis", "roles": ["JUNGLE"], "slots": 2,
		"gameModes": ["FLEX"], "minRank": "SILVER", "maxRank": null, "languages": ["PL"], "commitment": "PERMANENT",
		"voiceRequired": true, "id": "ignored", "author": {}}`
	want := domain.ListingInput{
		Type: "TEAM", Title: "Szukamy", Description: "Opis", Roles: []string{"JUNGLE"}, Slots: 2,
		GameModes: []string{"FLEX"}, MinRank: strPtr("SILVER"), Languages: []string{"PL"}, Commitment: "PERMANENT",
		VoiceRequired: true,
	}

	svc := &fakeListingService{listing: fullListing()}
	h, _ := newListingHandler(svc)
	rec := serve(t, h.Create, request{method: http.MethodPost, body: body, signedIn: true})
	if rec.Code != http.StatusCreated || svc.gotUserID != "me" || !reflect.DeepEqual(*svc.gotInput, want) {
		t.Errorf("Create: status %d, user %q, input %+v", rec.Code, svc.gotUserID, svc.gotInput)
	}
	if jsonBody(t, rec)["listing"].(map[string]any)["id"] != testListingID {
		t.Errorf("Create: body %s", rec.Body)
	}

	svc = &fakeListingService{listing: fullListing()}
	h, _ = newListingHandler(svc)
	rec = serve(t, h.Update, request{method: http.MethodPut, body: body, signedIn: true, id: testListingID})
	if rec.Code != http.StatusOK || svc.gotID != testListingID || svc.gotUserID != "me" || !reflect.DeepEqual(*svc.gotInput, want) {
		t.Errorf("Update: status %d, id %q, input %+v", rec.Code, svc.gotID, svc.gotInput)
	}
}

func TestListingCloseDelete(t *testing.T) {
	svc := &fakeListingService{listing: fullListing()}
	h, _ := newListingHandler(svc)
	rec := serve(t, h.Close, request{method: http.MethodPost, signedIn: true, id: testListingID})
	if rec.Code != http.StatusOK || svc.gotID != testListingID || svc.gotUserID != "me" {
		t.Errorf("Close: status %d, id %q", rec.Code, svc.gotID)
	}

	svc = &fakeListingService{}
	h, _ = newListingHandler(svc)
	rec = serve(t, h.Delete, request{method: http.MethodDelete, signedIn: true, id: testListingID})
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 || svc.gotID != testListingID || svc.gotUserID != "me" {
		t.Errorf("Delete: status %d, body %q, id %q", rec.Code, rec.Body, svc.gotID)
	}
}

func TestListingErrors(t *testing.T) {
	h := func(err error) *Listing {
		l, _ := newListingHandler(&fakeListingService{err: err})
		return l
	}
	tests := []struct {
		name       string
		handle     func(*Listing) http.HandlerFunc
		r          request
		err        error
		wantStatus int
		wantCode   string
	}{
		{"list, invalid query", func(l *Listing) http.HandlerFunc { return l.List }, request{method: "GET", signedIn: true}, &domain.FieldError{Field: "limit", Message: "bad"}, 400, "invalid_field"},
		{"mine, not signed in", func(l *Listing) http.HandlerFunc { return l.ListMine }, request{method: "GET"}, nil, 401, "unauthorized"},
		{"mine, database", func(l *Listing) http.HandlerFunc { return l.ListMine }, request{method: "GET", signedIn: true}, errors.New("boom"), 500, "internal_error"},
		{"get, unknown", func(l *Listing) http.HandlerFunc { return l.Get }, request{method: "GET", signedIn: true, id: "x"}, domain.ErrNotFound, 404, "not_found"},
		{"create, not signed in", func(l *Listing) http.HandlerFunc { return l.Create }, request{method: "POST", body: "{}"}, nil, 401, "unauthorized"},
		{"create, not JSON", func(l *Listing) http.HandlerFunc { return l.Create }, request{method: "POST", body: "{", signedIn: true}, nil, 400, "invalid_json"},
		{"create, no profile", func(l *Listing) http.HandlerFunc { return l.Create }, request{method: "POST", body: "{}", signedIn: true}, domain.ErrProfileRequired, 409, "profile_required"},
		{"create, too many", func(l *Listing) http.HandlerFunc { return l.Create }, request{method: "POST", body: "{}", signedIn: true}, domain.ErrTooManyListings, 409, "too_many_listings"},
		{"update, not signed in", func(l *Listing) http.HandlerFunc { return l.Update }, request{method: "PUT", body: "{}"}, nil, 401, "unauthorized"},
		{"update, not JSON", func(l *Listing) http.HandlerFunc { return l.Update }, request{method: "PUT", body: `{"slots": "2"}`, signedIn: true}, nil, 400, "invalid_json"},
		{"update, someone else's", func(l *Listing) http.HandlerFunc { return l.Update }, request{method: "PUT", body: "{}", signedIn: true}, domain.ErrNotOwner, 403, "not_owner"},
		{"update, closed", func(l *Listing) http.HandlerFunc { return l.Update }, request{method: "PUT", body: "{}", signedIn: true}, domain.ErrListingClosed, 409, "listing_closed"},
		{"patch, not signed in", func(l *Listing) http.HandlerFunc { return l.Patch }, request{method: "PATCH", body: "{}"}, nil, 401, "unauthorized"},
		{"patch, not JSON", func(l *Listing) http.HandlerFunc { return l.Patch }, request{method: "PATCH", body: "[1]", signedIn: true}, nil, 400, "invalid_json"},
		{"patch, someone else's", func(l *Listing) http.HandlerFunc { return l.Patch }, request{method: "PATCH", body: "{}", signedIn: true}, domain.ErrNotOwner, 403, "not_owner"},
		{"patch, closed", func(l *Listing) http.HandlerFunc { return l.Patch }, request{method: "PATCH", body: "{}", signedIn: true}, domain.ErrListingClosed, 409, "listing_closed"},
		{"patch, invalid", func(l *Listing) http.HandlerFunc { return l.Patch }, request{method: "PATCH", body: "{}", signedIn: true}, &domain.FieldError{Field: "title", Message: "bad"}, 400, "invalid_field"},
		{"close, not signed in", func(l *Listing) http.HandlerFunc { return l.Close }, request{method: "POST"}, nil, 401, "unauthorized"},
		{"close, unknown", func(l *Listing) http.HandlerFunc { return l.Close }, request{method: "POST", signedIn: true}, domain.ErrNotFound, 404, "not_found"},
		{"delete, not signed in", func(l *Listing) http.HandlerFunc { return l.Delete }, request{method: "DELETE"}, nil, 401, "unauthorized"},
		{"delete, someone else's", func(l *Listing) http.HandlerFunc { return l.Delete }, request{method: "DELETE", signedIn: true}, domain.ErrNotOwner, 403, "not_owner"},
		{"delete, unknown", func(l *Listing) http.HandlerFunc { return l.Delete }, request{method: "DELETE", signedIn: true}, domain.ErrNotFound, 404, "not_found"},
		{"delete, database", func(l *Listing) http.HandlerFunc { return l.Delete }, request{method: "DELETE", signedIn: true}, errors.New("boom"), 500, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, tt.handle(h(tt.err)), tt.r)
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

func TestListingPatch(t *testing.T) {
	svc := &fakeListingService{listing: fullListing()}
	h, _ := newListingHandler(svc)
	body := `{"title": "Nowy tytuł", "slots": 3, "maxRank": null, "roles": ["MID", "TOP"], "voiceRequired": false}`
	rec := serve(t, h.Patch, request{method: http.MethodPatch, body: body, signedIn: true, id: testListingID})
	want := domain.ListingPatch{
		Title:         domain.Optional[string]{Set: true, Value: "Nowy tytuł"},
		Slots:         domain.Optional[int]{Set: true, Value: 3},
		MaxRank:       domain.Optional[*string]{Set: true},
		Roles:         domain.Optional[[]string]{Set: true, Value: []string{"MID", "TOP"}},
		VoiceRequired: domain.Optional[bool]{Set: true},
	}
	if rec.Code != http.StatusOK || svc.gotUserID != "me" || svc.gotID != testListingID || !reflect.DeepEqual(*svc.gotPatch, want) {
		t.Errorf("status %d, id %q, patch %+v", rec.Code, svc.gotID, svc.gotPatch)
	}
	if jsonBody(t, rec)["listing"].(map[string]any)["id"] != testListingID {
		t.Errorf("body %s", rec.Body)
	}
}

func TestListingPatchRejectedFields(t *testing.T) {
	tests := []struct {
		body, field, message string
	}{
		{`{"captainId": "someone-else"}`, "captainId", "cannot be changed"},
		{`{"author": {"userId": "x"}}`, "author", "cannot be changed"},
		{`{"teamId": "x", "title": "Ok tytuł"}`, "teamId", "cannot be changed"},
		{`{"status": "CLOSED"}`, "status", "cannot be changed"},
		{`{"id": "x"}`, "id", "cannot be changed"},
		{`{"titel": "literówka"}`, "titel", "unknown field"},
		{`{"title": null}`, "title", "cannot be null"},
		{`{"roles": null}`, "roles", "cannot be null"},
		{`{"slots": "2"}`, "slots", "must be a whole number"},
		{`{"slots": 1.5}`, "slots", "must be a whole number"},
		{`{"roles": "MID"}`, "roles", "must be a list of strings"},
		{`{"voiceRequired": "yes"}`, "voiceRequired", "must be true or false"},
		{`{"minRank": 3}`, "minRank", "must be a string or null"},
	}
	for _, tt := range tests {
		t.Run(tt.body, func(t *testing.T) {
			svc := &fakeListingService{listing: fullListing()}
			h, _ := newListingHandler(svc)
			rec := serve(t, h.Patch, request{method: http.MethodPatch, body: tt.body, signedIn: true, id: testListingID})
			body := jsonBody(t, rec)
			if rec.Code != http.StatusBadRequest || body["code"] != "invalid_field" || body["field"] != tt.field || body["error"] != tt.message {
				t.Errorf("status %d, body %v; want 400 %s: %s", rec.Code, body, tt.field, tt.message)
			}
			if svc.gotPatch != nil {
				t.Error("the service was called")
			}
		})
	}
}
