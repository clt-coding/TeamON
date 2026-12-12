package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
	"github.com/clt-coding/TeamON/backend/internal/service"
)

// ListingService is what the listing handlers need (implemented by
// *service.ListingService).
type ListingService interface {
	Create(ctx context.Context, userID string, in domain.ListingInput) (*domain.Listing, error)
	Get(ctx context.Context, id string) (*domain.Listing, error)
	List(ctx context.Context, q domain.ListingQuery) (*service.ListingPage, error)
	ListMine(ctx context.Context, userID string, q domain.ListingQuery) (*service.ListingPage, error)
	Update(ctx context.Context, userID, id string, in domain.ListingInput) (*domain.Listing, error)
	Patch(ctx context.Context, userID, id string, p domain.ListingPatch) (*domain.Listing, error)
	Close(ctx context.Context, userID, id string) (*domain.Listing, error)
	Delete(ctx context.Context, userID, id string) error
}

type Listing struct {
	svc ListingService
	log *slog.Logger
}

func NewListing(svc ListingService, log *slog.Logger) *Listing {
	return &Listing{svc: svc, log: log}
}

// List handles GET /api/v1/listings: active listings matching the query.
func (h *Listing) List(w http.ResponseWriter, r *http.Request) {
	page, err := h.svc.List(r.Context(), listingQuery(r))
	h.writePage(w, r, page, err)
}

// ListMine handles GET /api/v1/me/listings: the player's own listings,
// active and closed.
func (h *Listing) ListMine(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	page, err := h.svc.ListMine(r.Context(), userID, listingQuery(r))
	h.writePage(w, r, page, err)
}

// Get handles GET /api/v1/listings/{id}, in any status.
func (h *Listing) Get(w http.ResponseWriter, r *http.Request) {
	l, err := h.svc.Get(r.Context(), r.PathValue("id"))
	h.writeListing(w, r, http.StatusOK, l, err)
}

// Create handles POST /api/v1/listings.
func (h *Listing) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	var req listingRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	l, err := h.svc.Create(r.Context(), userID, req.toInput())
	h.writeListing(w, r, http.StatusCreated, l, err)
}

// Update handles PUT /api/v1/listings/{id}: replaces every field of the
// author's active listing.
func (h *Listing) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	var req listingRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	l, err := h.svc.Update(r.Context(), userID, r.PathValue("id"), req.toInput())
	h.writeListing(w, r, http.StatusOK, l, err)
}

// Patch handles PATCH /api/v1/listings/{id}: changes only the fields in the
// body of the author's active listing.
func (h *Listing) Patch(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	var body map[string]json.RawMessage
	if !decodeJSON(w, r, &body) {
		return
	}
	p, err := parseListingPatch(body)
	if err != nil {
		writeServiceError(w, r, h.log, err, "listing not found")
		return
	}
	l, err := h.svc.Patch(r.Context(), userID, r.PathValue("id"), p)
	h.writeListing(w, r, http.StatusOK, l, err)
}

// Close handles POST /api/v1/listings/{id}/close.
func (h *Listing) Close(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	l, err := h.svc.Close(r.Context(), userID, r.PathValue("id"))
	h.writeListing(w, r, http.StatusOK, l, err)
}

// Delete handles DELETE /api/v1/listings/{id}.
func (h *Listing) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), userID, r.PathValue("id")); err != nil {
		writeServiceError(w, r, h.log, err, "listing not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Listing) writeListing(w http.ResponseWriter, r *http.Request, status int, l *domain.Listing, err error) {
	if err != nil {
		writeServiceError(w, r, h.log, err, "listing not found")
		return
	}
	httpx.WriteJSON(w, status, map[string]any{"listing": toListingJSON(l)})
}

func (h *Listing) writePage(w http.ResponseWriter, r *http.Request, page *service.ListingPage, err error) {
	if err != nil {
		writeServiceError(w, r, h.log, err, "listing not found")
		return
	}
	list := make([]listingJSON, len(page.Listings))
	for i := range page.Listings {
		list[i] = toListingJSON(&page.Listings[i])
	}
	var next *string
	if page.NextCursor != "" {
		next = &page.NextCursor
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"listings": list, "nextCursor": next})
}

// listingQuery reads the search parameters. Lists may be given as "a,b" or
// as repeated parameters.
func listingQuery(r *http.Request) domain.ListingQuery {
	q := r.URL.Query()
	list := func(key string) []string {
		var out []string
		for _, v := range q[key] {
			out = append(out, strings.Split(v, ",")...)
		}
		return out
	}
	return domain.ListingQuery{
		Type:          q.Get("type"),
		GameModes:     list("gameModes"),
		Roles:         list("roles"),
		MinRank:       q.Get("minRank"),
		MaxRank:       q.Get("maxRank"),
		Language:      q.Get("language"),
		VoiceRequired: q.Get("voiceRequired"),
		Champions:     list("champions"),
		Query:         q.Get("q"),
		Author:        q.Get("author"),
		Status:        list("status"),
		Sort:          q.Get("sort"),
		Limit:         q.Get("limit"),
		Cursor:        q.Get("cursor"),
	}
}

// listingRequest is the body of POST /listings and PUT /listings/{id}. It
// uses the field names of the response; the others are ignored.
type listingRequest struct {
	Type          string   `json:"type"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Roles         []string `json:"roles"`
	Slots         int      `json:"slots"`
	GameModes     []string `json:"gameModes"`
	MinRank       *string  `json:"minRank"`
	MaxRank       *string  `json:"maxRank"`
	Languages     []string `json:"languages"`
	Commitment    string   `json:"commitment"`
	VoiceRequired bool     `json:"voiceRequired"`
}

func (req listingRequest) toInput() domain.ListingInput {
	return domain.ListingInput{
		Type:          req.Type,
		Title:         req.Title,
		Description:   req.Description,
		Roles:         req.Roles,
		Slots:         req.Slots,
		GameModes:     req.GameModes,
		MinRank:       req.MinRank,
		MaxRank:       req.MaxRank,
		Languages:     req.Languages,
		Commitment:    req.Commitment,
		VoiceRequired: req.VoiceRequired,
	}
}

// listingJSON is a listing with its author's public profile (never the
// Discord tag).
type listingJSON struct {
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Title         string            `json:"title"`
	Description   string            `json:"description"`
	Roles         []string          `json:"roles"`
	Slots         int               `json:"slots"`
	GameModes     []string          `json:"gameModes"`
	MinRank       *string           `json:"minRank"`
	MaxRank       *string           `json:"maxRank"`
	Languages     []string          `json:"languages"`
	Commitment    string            `json:"commitment"`
	VoiceRequired bool              `json:"voiceRequired"`
	Status        string            `json:"status"`
	ClosedAt      *time.Time        `json:"closedAt"`
	CreatedAt     time.Time         `json:"createdAt"`
	UpdatedAt     time.Time         `json:"updatedAt"`
	Author        publicProfileJSON `json:"author"`
}

func toListingJSON(l *domain.Listing) listingJSON {
	return listingJSON{
		ID:            l.ID,
		Type:          l.Type,
		Title:         l.Title,
		Description:   l.Description,
		Roles:         nonNil(l.Roles),
		Slots:         l.Slots,
		GameModes:     nonNil(l.GameModes),
		MinRank:       l.MinRank,
		MaxRank:       l.MaxRank,
		Languages:     nonNil(l.Languages),
		Commitment:    l.Commitment,
		VoiceRequired: l.VoiceRequired,
		Status:        l.Status,
		ClosedAt:      l.ClosedAt,
		CreatedAt:     l.CreatedAt,
		UpdatedAt:     l.UpdatedAt,
		Author:        toPublicProfileJSON(&l.Author),
	}
}

// Fields of a listing that PATCH must not change: who owns it, its status
// (POST /listings/{id}/close) and what the server sets.
var readOnlyListingFields = []string{
	"id", "author", "authorId", "captainId", "captain_id", "ownerId", "owner", "teamId",
	"status", "closedAt", "createdAt", "updatedAt",
}

// parseListingPatch reads a PATCH body field by field, so a field that is
// left out stays unchanged (Set false) and null can be told apart from it.
// Only minRank and maxRank may be null (no limit). Read-only and unknown
// fields are rejected, so a typo doesn't silently change nothing. The error
// is a *domain.FieldError.
func parseListingPatch(body map[string]json.RawMessage) (domain.ListingPatch, error) {
	var p domain.ListingPatch
	keys := make([]string, 0, len(body))
	for k := range body {
		keys = append(keys, k)
	}
	slices.Sort(keys) // the same error for the same body

	for _, field := range keys {
		raw := body[field]
		var err error
		switch field {
		case "type":
			err = patchField(field, raw, &p.Type, "a string")
		case "title":
			err = patchField(field, raw, &p.Title, "a string")
		case "description":
			err = patchField(field, raw, &p.Description, "a string")
		case "roles":
			err = patchField(field, raw, &p.Roles, "a list of strings")
		case "slots":
			err = patchField(field, raw, &p.Slots, "a whole number")
		case "gameModes":
			err = patchField(field, raw, &p.GameModes, "a list of strings")
		case "minRank":
			err = patchNullable(field, raw, &p.MinRank)
		case "maxRank":
			err = patchNullable(field, raw, &p.MaxRank)
		case "languages":
			err = patchField(field, raw, &p.Languages, "a list of strings")
		case "commitment":
			err = patchField(field, raw, &p.Commitment, "a string")
		case "voiceRequired":
			err = patchField(field, raw, &p.VoiceRequired, "true or false")
		default:
			if slices.Contains(readOnlyListingFields, field) {
				err = &domain.FieldError{Field: field, Message: "cannot be changed"}
			} else {
				err = &domain.FieldError{Field: field, Message: "unknown field"}
			}
		}
		if err != nil {
			return domain.ListingPatch{}, err
		}
	}
	return p, nil
}

// patchField reads a field that can't be null.
func patchField[T any](field string, raw json.RawMessage, dst *domain.Optional[T], kind string) error {
	if string(raw) == "null" {
		return &domain.FieldError{Field: field, Message: "cannot be null"}
	}
	if err := json.Unmarshal(raw, &dst.Value); err != nil {
		return &domain.FieldError{Field: field, Message: fmt.Sprintf("must be %s", kind)}
	}
	dst.Set = true
	return nil
}

// patchNullable reads a string field where null means "remove it".
func patchNullable(field string, raw json.RawMessage, dst *domain.Optional[*string]) error {
	if err := json.Unmarshal(raw, &dst.Value); err != nil {
		return &domain.FieldError{Field: field, Message: "must be a string or null"}
	}
	dst.Set = true
	return nil
}
