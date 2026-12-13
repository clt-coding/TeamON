package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
)

// ApplicationService is what the application handlers need (implemented by
// *service.ApplicationService).
type ApplicationService interface {
	Apply(ctx context.Context, userID, listingID string, in domain.ApplicationInput) (*domain.Application, error)
	Withdraw(ctx context.Context, userID, id string) (*domain.Application, error)
	ListMine(ctx context.Context, userID string, status []string) ([]domain.Application, error)
	ListForListing(ctx context.Context, userID, listingID string, status []string) ([]domain.Application, error)
	Decide(ctx context.Context, userID, id, status string) (*domain.Application, error)
	Contact(ctx context.Context, userID, id string) (*domain.Contact, error)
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

// ListMine handles GET /api/v1/me/applications: the player's own
// applications with their listings, every status unless ?status= says
// otherwise.
func (h *Application) ListMine(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	list, err := h.svc.ListMine(r.Context(), userID, queryList(r, "status"))
	if err != nil {
		writeServiceError(w, r, h.log, err, "application not found")
		return
	}
	out := make([]myApplicationJSON, len(list))
	for i := range list {
		out[i] = myApplicationJSON{applicationJSON: toApplicationJSON(&list[i]), Listing: toListingJSON(list[i].Listing)}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"applications": out})
}

// ListForListing handles GET /api/v1/listings/{id}/applications: the
// applications to the author's listing with the applicants' public profiles
// (never Discord). Without ?status= withdrawn ones are left out.
func (h *Application) ListForListing(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	list, err := h.svc.ListForListing(r.Context(), userID, r.PathValue("id"), queryList(r, "status"))
	if err != nil {
		writeServiceError(w, r, h.log, err, "listing not found")
		return
	}
	out := make([]receivedApplicationJSON, len(list))
	for i := range list {
		out[i] = receivedApplicationJSON{applicationJSON: toApplicationJSON(&list[i]), Applicant: toPublicProfileJSON(list[i].Applicant)}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"applications": out})
}

// Decide handles PATCH /api/v1/applications/{id}/decision: the captain's
// answer, {"status": "ACCEPTED"} or {"status": "REJECTED"}.
func (h *Application) Decide(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	a, err := h.svc.Decide(r.Context(), userID, r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, r, h.log, err, "application not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"application": toApplicationJSON(a)})
}

// Contact handles GET /api/v1/applications/{id}/contact: the other side's
// Discord username, only for an ACCEPTED application.
func (h *Application) Contact(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	c, err := h.svc.Contact(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, h.log, err, "application not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"contact": contactJSON{
		UserID: c.UserID, Username: c.Username, Discord: c.Discord,
	}})
}

type contactJSON struct {
	UserID   string  `json:"userId"`
	Username *string `json:"username"`
	Discord  *string `json:"discord"` // null if they haven't saved one
}

// queryList reads a list parameter given as "a,b" or repeated.
func queryList(r *http.Request, key string) []string {
	var out []string
	for _, v := range r.URL.Query()[key] {
		out = append(out, strings.Split(v, ",")...)
	}
	return out
}

// An application in the player's own list, with its listing. Embedding puts
// the application's fields next to "listing" in the JSON.
type myApplicationJSON struct {
	applicationJSON
	Listing listingJSON `json:"listing"`
}

// An application in the captain's list, with the applicant.
type receivedApplicationJSON struct {
	applicationJSON
	Applicant publicProfileJSON `json:"applicant"`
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
