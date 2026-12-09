package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
)

// fakeProfileService returns the configured profile or error.
type fakeProfileService struct {
	profile *domain.Profile
	err     error
	gotID   string
}

func (f *fakeProfileService) GetOwn(_ context.Context, userID string) (*domain.Profile, error) {
	f.gotID = userID
	return f.profile, f.err
}

// getMine calls GetMine as the signed-in user "me" and decodes the JSON.
func getMine(t *testing.T, svc *fakeProfileService) (int, map[string]any) {
	t.Helper()
	h := NewProfile(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/profile", nil)
	req = req.WithContext(httpx.WithAuth(req.Context(), httpx.Auth{UserID: "me", RegistrationComplete: true}))
	rec := httptest.NewRecorder()

	h.GetMine(rec, req)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return rec.Code, body
}

func TestGetMineWithoutProfile(t *testing.T) {
	status, body := getMine(t, &fakeProfileService{err: domain.ErrNotFound})

	if status != http.StatusOK {
		t.Errorf("status = %d, want 200", status)
	}
	if v, ok := body["profile"]; !ok || v != nil {
		t.Errorf("body = %v, want {\"profile\": null}", body)
	}
}

func TestGetMineIncludesDiscord(t *testing.T) {
	tag := "nyxie"
	svc := &fakeProfileService{profile: &domain.Profile{UserID: "me", DiscordTag: &tag, Gender: "FEMALE"}}
	status, body := getMine(t, svc)

	if status != http.StatusOK || svc.gotID != "me" {
		t.Fatalf("status = %d, asked for %q", status, svc.gotID)
	}
	profile := body["profile"].(map[string]any)
	if profile["discord"] != "nyxie" || profile["gender"] != "FEMALE" {
		t.Errorf("profile = %v", profile)
	}
	if _, ok := profile["positions"].([]any); !ok {
		t.Errorf("positions must be [] not null, got %v", profile["positions"])
	}
}

func TestGetMineDatabaseError(t *testing.T) {
	status, body := getMine(t, &fakeProfileService{err: errors.New("connection refused")})

	if status != http.StatusInternalServerError || body["code"] != "internal_error" {
		t.Errorf("status %d, body %v", status, body)
	}
}
