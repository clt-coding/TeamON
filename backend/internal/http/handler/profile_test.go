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
)

// fakeProfileService returns the configured profile or error and records
// what it was asked.
type fakeProfileService struct {
	profile *domain.Profile
	err     error

	gotID       string
	gotUsername string
	gotInput    *domain.ProfileInput
}

func (f *fakeProfileService) GetOwn(_ context.Context, userID string) (*domain.Profile, error) {
	f.gotID = userID
	return f.profile, f.err
}

func (f *fakeProfileService) UpdateOwn(_ context.Context, userID string, in domain.ProfileInput) (*domain.Profile, error) {
	f.gotID, f.gotInput = userID, &in
	return f.profile, f.err
}

func (f *fakeProfileService) GetPublic(_ context.Context, username string) (*domain.Profile, error) {
	f.gotUsername = username
	return f.profile, f.err
}

func strPtr(s string) *string { return &s }
func intPtr(n int) *int       { return &n }

// fullProfile has every field set.
func fullProfile() *domain.Profile {
	at := time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC)
	return &domain.Profile{
		UserID: "me", Username: strPtr("nyxie"), DiscordTag: strPtr("nyxie_dc"),
		RiotID: strPtr("Nyx#EUW"), CountryCode: strPtr("PL"), RankTier: strPtr("GOLD"), RankDivision: intPtr(2),
		Positions: []string{"MID", "TOP"}, Languages: []string{"PL", "EN"}, Gender: "FEMALE",
		BirthDate: strPtr("2005-03-14"), Age: intPtr(21), YearsPlaying: intPtr(3), VoiceChatPref: "VOICE", PlayStyle: "TRYHARD", LookingNow: true,
		Bio: strPtr("hej"), FavoriteChampions: []string{"Lux"}, Interests: []string{"Anime"},
		AvatarID:  strPtr("8b6f0d2e-0000-4000-8000-0000000000aa"),
		Presence:  domain.Presence{Chosen: domain.StatusInvisible, Connected: true},
		CreatedAt: at, UpdatedAt: at.Add(time.Hour),
	}
}

// callProfile runs a profile handler, signed in as "me" unless signedIn is
// false, and decodes the JSON answer.
func callProfile(t *testing.T, svc *fakeProfileService, handle func(*Profile) http.HandlerFunc, method, body string, signedIn bool, mutate ...func(*http.Request)) (int, map[string]any, string) {
	t.Helper()
	var logs bytes.Buffer
	h := NewProfile(svc, slog.New(slog.NewTextHandler(&logs, nil)))
	req := httptest.NewRequest(method, "/", strings.NewReader(body))
	if signedIn {
		req = req.WithContext(httpx.WithAuth(req.Context(), httpx.Auth{UserID: "me", RegistrationComplete: true}))
	}
	for _, m := range mutate {
		m(req)
	}
	rec := httptest.NewRecorder()

	handle(h)(rec, req)

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return rec.Code, resp, logs.String()
}

var (
	getMine    = func(h *Profile) http.HandlerFunc { return h.GetMine }
	updateMine = func(h *Profile) http.HandlerFunc { return h.UpdateMine }
	getPlayer  = func(h *Profile) http.HandlerFunc { return h.GetPlayer }
)

func withUsername(name string) func(*http.Request) {
	return func(r *http.Request) { r.SetPathValue("username", name) }
}

// --- GET /me/profile -----------------------------------------------------------

func TestGetMineWithoutProfile(t *testing.T) {
	status, body, _ := callProfile(t, &fakeProfileService{err: domain.ErrNotFound}, getMine, http.MethodGet, "", true)

	if status != http.StatusOK {
		t.Errorf("status = %d, want 200", status)
	}
	if v, ok := body["profile"]; !ok || v != nil {
		t.Errorf("body = %v, want {\"profile\": null}", body)
	}
}

func TestGetMineIncludesDiscord(t *testing.T) {
	svc := &fakeProfileService{profile: fullProfile()}
	status, body, _ := callProfile(t, svc, getMine, http.MethodGet, "", true)

	if status != http.StatusOK || svc.gotID != "me" {
		t.Fatalf("status = %d, asked for %q", status, svc.gotID)
	}
	want := map[string]any{
		"userId": "me", "username": "nyxie", "discord": "nyxie_dc", "riotId": "Nyx#EUW", "countryCode": "PL",
		"rank": "GOLD", "rankDivision": 2.0, "positions": []any{"MID", "TOP"}, "languages": []any{"PL", "EN"},
		"gender": "FEMALE", "birthDate": "2005-03-14", "age": 21.0, "yearsPlaying": 3.0, "voiceChat": "VOICE", "playStyle": "TRYHARD",
		"lookingNow": true, "bio": "hej", "favoriteChampions": []any{"Lux"}, "interests": []any{"Anime"},
		"status": "OFFLINE", "presenceStatus": "INVISIBLE",
		"avatarUrl": "/api/v1/avatars/8b6f0d2e-0000-4000-8000-0000000000aa", "createdAt": "2026-12-09T14:00:00Z", "updatedAt": "2026-12-09T15:00:00Z",
	}
	if !reflect.DeepEqual(body["profile"], want) {
		t.Errorf("profile =\n%v\nwant\n%v", body["profile"], want)
	}
}

func TestGetMineEmptyListsAreArrays(t *testing.T) {
	_, body, _ := callProfile(t, &fakeProfileService{profile: &domain.Profile{UserID: "me"}}, getMine, http.MethodGet, "", true)

	profile := body["profile"].(map[string]any)
	for _, key := range []string{"positions", "languages", "favoriteChampions", "interests"} {
		if list, ok := profile[key].([]any); !ok || len(list) != 0 {
			t.Errorf("%s = %v, want []", key, profile[key])
		}
	}
	for _, key := range []string{"discord", "birthDate", "age", "avatarUrl"} {
		if v, ok := profile[key]; !ok || v != nil {
			t.Errorf("%s = %v, want null", key, v)
		}
	}
}

func TestGetMineErrors(t *testing.T) {
	status, body, logs := callProfile(t, &fakeProfileService{err: errors.New("connection refused")}, getMine, http.MethodGet, "", true)
	if status != http.StatusInternalServerError || body["code"] != "internal_error" || !strings.Contains(logs, "connection refused") {
		t.Errorf("database error: status %d, body %v, logs %q", status, body, logs)
	}

	status, body, _ = callProfile(t, &fakeProfileService{}, getMine, http.MethodGet, "", false)
	if status != http.StatusUnauthorized || body["code"] != "unauthorized" {
		t.Errorf("not signed in: status %d, body %v", status, body)
	}
}

// --- PUT /me/profile -----------------------------------------------------------

func TestUpdateMine(t *testing.T) {
	svc := &fakeProfileService{profile: fullProfile()}
	body := `{
		"discord": "nyxie_dc", "riotId": "Nyx#EUW", "countryCode": "PL", "rank": "GOLD", "rankDivision": 2,
		"positions": ["MID", "TOP"], "languages": ["PL", "EN"], "gender": "FEMALE", "birthDate": "2005-03-14",
		"yearsPlaying": 3, "voiceChat": "VOICE", "playStyle": "TRYHARD", "lookingNow": true, "bio": "hej",
		"favoriteChampions": ["Lux"], "interests": ["Anime"],
		"userId": "someone-else", "username": "ignored", "age": 50, "createdAt": "2020-01-01T00:00:00Z"
	}`
	status, resp, _ := callProfile(t, svc, updateMine, http.MethodPut, body, true)

	if status != http.StatusOK {
		t.Fatalf("status = %d, body %v", status, resp)
	}
	want := domain.ProfileInput{
		DiscordTag: strPtr("nyxie_dc"), RiotID: strPtr("Nyx#EUW"), CountryCode: strPtr("PL"),
		RankTier: strPtr("GOLD"), RankDivision: intPtr(2), Positions: []string{"MID", "TOP"},
		Languages: []string{"PL", "EN"}, Gender: "FEMALE", BirthDate: strPtr("2005-03-14"), YearsPlaying: intPtr(3),
		VoiceChatPref: "VOICE", PlayStyle: "TRYHARD", LookingNow: true, Bio: strPtr("hej"),
		FavoriteChampions: []string{"Lux"}, Interests: []string{"Anime"},
	}
	if svc.gotID != "me" || svc.gotInput == nil || !reflect.DeepEqual(*svc.gotInput, want) {
		t.Errorf("saved for %q:\n%+v\nwant\n%+v", svc.gotID, svc.gotInput, want)
	}
	if p := resp["profile"].(map[string]any); p["discord"] != "nyxie_dc" || p["userId"] != "me" {
		t.Errorf("profile = %v, want the saved one with Discord", p)
	}
}

func TestUpdateMineEmptyBody(t *testing.T) {
	svc := &fakeProfileService{profile: &domain.Profile{UserID: "me"}}
	status, _, _ := callProfile(t, svc, updateMine, http.MethodPut, `{}`, true)

	if status != http.StatusOK || svc.gotInput == nil || !reflect.DeepEqual(*svc.gotInput, domain.ProfileInput{}) {
		t.Errorf("status %d, input %+v; want the zero input (the service fills in defaults)", status, svc.gotInput)
	}
}

func TestUpdateMineErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		signedIn   bool
		err        error
		wantStatus int
		wantCode   string
		wantField  any
	}{
		{"not signed in", `{}`, false, nil, http.StatusUnauthorized, "unauthorized", nil},
		{"not JSON", `{`, true, nil, http.StatusBadRequest, "invalid_json", nil},
		{"wrong type", `{"birthDate": 20050314}`, true, nil, http.StatusBadRequest, "invalid_json", nil},
		{"invalid field", `{}`, true, &domain.FieldError{Field: "riotId", Message: "bad"}, http.StatusBadRequest, "invalid_field", "riotId"},
		{"user gone", `{}`, true, domain.ErrNotFound, http.StatusNotFound, "not_found", nil},
		{"database error", `{}`, true, errors.New("boom"), http.StatusInternalServerError, "internal_error", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body, _ := callProfile(t, &fakeProfileService{err: tt.err}, updateMine, http.MethodPut, tt.body, tt.signedIn)

			if status != tt.wantStatus || body["code"] != tt.wantCode || body["field"] != tt.wantField {
				t.Errorf("status %d, body %v; want %d %s field %v", status, body, tt.wantStatus, tt.wantCode, tt.wantField)
			}
			if msg, _ := body["error"].(string); msg == "" {
				t.Errorf("no error message in %v", body)
			}
		})
	}
}

// --- GET /players/{username} -------------------------------------------------

func TestGetPlayerHidesDiscord(t *testing.T) {
	svc := &fakeProfileService{profile: fullProfile()}
	status, body, _ := callProfile(t, svc, getPlayer, http.MethodGet, "", true, withUsername("Nyxie"))

	if status != http.StatusOK || svc.gotUsername != "Nyxie" {
		t.Fatalf("status = %d, looked up %q", status, svc.gotUsername)
	}
	profile := body["profile"].(map[string]any)
	for _, private := range []string{"discord", "birthDate", "presenceStatus"} {
		if _, ok := profile[private]; ok {
			t.Errorf("public profile has a %s key: %v", private, profile)
		}
	}
	if profile["status"] != "OFFLINE" {
		t.Errorf("status of an invisible player = %v, want OFFLINE", profile["status"])
	}
	if profile["username"] != "nyxie" || profile["rank"] != "GOLD" || profile["age"] != 21.0 || profile["lookingNow"] != true || len(profile) != 21 {
		t.Errorf("profile = %v (%d keys), want all 21 public fields", profile, len(profile))
	}
}

func TestGetPlayerErrors(t *testing.T) {
	status, body, _ := callProfile(t, &fakeProfileService{err: domain.ErrNotFound}, getPlayer, http.MethodGet, "", true, withUsername("nobody"))
	if status != http.StatusNotFound || body["code"] != "not_found" {
		t.Errorf("unknown player: status %d, body %v", status, body)
	}

	status, body, logs := callProfile(t, &fakeProfileService{err: errors.New("timeout")}, getPlayer, http.MethodGet, "", true, withUsername("nyxie"))
	if status != http.StatusInternalServerError || body["code"] != "internal_error" || !strings.Contains(logs, "timeout") {
		t.Errorf("database error: status %d, body %v, logs %q", status, body, logs)
	}
	if strings.Contains(body["error"].(string), "timeout") {
		t.Error("the internal error reached the client")
	}
}
