package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
)

// ApplicationService is what the application handlers need (implemented by
// *service.ApplicationService).
type ApplicationService interface {
	Apply(ctx context.Context, userID, listingID string, in domain.ApplicationInput) (*domain.Application, error)
	Withdraw(ctx context.Context, userID, id string) (*domain.Application, error)
}

type Application struct {
	svc ApplicationService
	log *slog.Logger
}

func NewApplication(svc ApplicationService, log *slog.Logger) *Application {
	return &Application{svc: svc, log: log}
}

// Apply handles POST /api/v1/listings/{id}/applications. The body is
// optional: {"note": "..."} or nothing at all.
func (h *Application) Apply(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Note *string `json:"note"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}

	a, err := h.svc.Apply(r.Context(), userID, r.PathValue("id"), domain.ApplicationInput{Note: req.Note})
	if err != nil {
		writeServiceError(w, r, h.log, err, "listing not found")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"application": toApplicationJSON(a)})
}

// Withdraw handles POST /api/v1/applications/{id}/withdraw (no body).
func (h *Application) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	a, err := h.svc.Withdraw(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, h.log, err, "application not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"application": toApplicationJSON(a)})
}

type applicationJSON struct {
	ID          string     `json:"id"`
	ListingID   string     `json:"listingId"`
	ApplicantID string     `json:"applicantId"`
	Note        *string    `json:"note"`
	Status      string     `json:"status"`
	RespondedAt *time.Time `json:"respondedAt"`
	CreatedAt   time.Time  `json:"createdAt"`
}

func toApplicationJSON(a *domain.Application) applicationJSON {
	return applicationJSON{
		ID:          a.ID,
		ListingID:   a.ListingID,
		ApplicantID: a.ApplicantID,
		Note:        a.Note,
		Status:      a.Status,
		RespondedAt: a.RespondedAt,
		CreatedAt:   a.CreatedAt,
	}
}
