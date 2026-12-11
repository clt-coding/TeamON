package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
)

// PresenceService is what the presence handlers need (implemented by
// *service.PresenceService).
type PresenceService interface {
	Heartbeat(ctx context.Context, userID string, idle bool) (domain.Presence, error)
	SetStatus(ctx context.Context, userID, status string) (domain.Presence, error)
}

type Presence struct {
	svc PresenceService
	log *slog.Logger
}

func NewPresence(svc PresenceService, log *slog.Logger) *Presence {
	return &Presence{svc: svc, log: log}
}

// Heartbeat handles POST /api/v1/me/heartbeat {"idle"}. The frontend calls
// it about once a minute, and whenever idle changes.
func (h *Presence) Heartbeat(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Idle *bool `json:"idle"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Idle == nil {
		h.write(w, r, domain.Presence{}, &domain.FieldError{Field: "idle", Message: "must be true or false"})
		return
	}
	p, err := h.svc.Heartbeat(r.Context(), userID, *req.Idle)
	h.write(w, r, p, err)
}

// SetStatus handles PUT /api/v1/me/status {"status"}.
func (h *Presence) SetStatus(w http.ResponseWriter, r *http.Request) {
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
	p, err := h.svc.SetStatus(r.Context(), userID, req.Status)
	h.write(w, r, p, err)
}

// presenceJSON is the player's own status. Only they may get it: it shows
// that they are INVISIBLE.
type presenceJSON struct {
	Status         string `json:"status"`         // what others see
	PresenceStatus string `json:"presenceStatus"` // what the player picked
}

func (h *Presence) write(w http.ResponseWriter, r *http.Request, p domain.Presence, err error) {
	if err != nil {
		writeServiceError(w, r, h.log, err, "player not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, presenceJSON{Status: p.Status(), PresenceStatus: p.Chosen})
}
