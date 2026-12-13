package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
)

// serviceErrors are errors of the services with their status and code. Their
// messages are written for players, so they are sent as they are.
var serviceErrors = []struct {
	err    error
	status int
	code   string
}{
	{domain.ErrNotOwner, http.StatusForbidden, "not_owner"},
	{domain.ErrListingClosed, http.StatusConflict, "listing_closed"},
	{domain.ErrProfileRequired, http.StatusConflict, "profile_required"},
	{domain.ErrTooManyListings, http.StatusConflict, "too_many_listings"},
	{domain.ErrOwnListing, http.StatusForbidden, "own_listing"},
	{domain.ErrDiscordRequired, http.StatusConflict, "discord_required"},
	{domain.ErrAlreadyApplied, http.StatusConflict, "already_applied"},
	{domain.ErrNotApplicant, http.StatusForbidden, "not_applicant"},
	{domain.ErrAlreadyAnswered, http.StatusConflict, "already_answered"},
	{domain.ErrNotAuthor, http.StatusForbidden, "not_owner"},
	{domain.ErrWithdrawn, http.StatusConflict, "application_withdrawn"},
	{domain.ErrNotParticipant, http.StatusForbidden, "not_participant"},
	{domain.ErrNotAccepted, http.StatusForbidden, "not_accepted"},
	{domain.ErrImageTooLarge, http.StatusRequestEntityTooLarge, "image_too_large"},
	{domain.ErrUnsupportedImage, http.StatusUnsupportedMediaType, "unsupported_image"},
}

// writeServiceError writes the response for an error of a service.
// domain.ErrNotFound gets the notFound message. Unknown errors are logged
// and hidden from the client.
func writeServiceError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error, notFound string) {
	var fe *domain.FieldError
	if errors.As(err, &fe) {
		httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorBody{Error: fe.Message, Code: "invalid_field", Field: fe.Field})
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "not_found", notFound)
		return
	}
	for _, e := range serviceErrors {
		if errors.Is(err, e.err) {
			httpx.WriteError(w, e.status, e.code, e.err.Error())
			return
		}
	}
	log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "something went wrong, try again later")
}

// signedInUser returns the signed-in user's id, or writes 401.
func signedInUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	auth, ok := httpx.AuthFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
	}
	return auth.UserID, ok
}
