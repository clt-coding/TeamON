package handler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
	"github.com/clt-coding/TeamON/backend/internal/service"
)

// AvatarService is what the avatar handlers need (implemented by
// *service.AvatarService).
type AvatarService interface {
	Upload(ctx context.Context, userID string, image []byte, crop *domain.Crop) (string, error)
	Get(ctx context.Context, id string) (*domain.Avatar, error)
	Delete(ctx context.Context, userID string) error
}

const (
	// A 10 MB photo over a slow mobile connection needs more than the
	// server's usual 15 seconds.
	uploadTimeout = 2 * time.Minute
	// Room for the form fields around the image.
	maxFormOverhead = 64 << 10
)

type Avatar struct {
	svc AvatarService
	log *slog.Logger
}

func NewAvatar(svc AvatarService, log *slog.Logger) *Avatar {
	return &Avatar{svc: svc, log: log}
}

// Upload handles PUT /api/v1/me/avatar: multipart/form-data with the image
// in "image" and, optionally, the square to keep in "x", "y", "width" and
// "height" (pixels of the image as shown). Returns the new avatarUrl.
func (h *Avatar) Upload(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(uploadTimeout))
	_ = rc.SetWriteDeadline(time.Now().Add(uploadTimeout))
	r.Body = http.MaxBytesReader(w, r.Body, service.MaxAvatarUpload+maxFormOverhead)

	image, crop, err := readAvatarForm(r)
	if err != nil {
		writeServiceError(w, r, h.log, err, "")
		return
	}
	id, err := h.svc.Upload(r.Context(), userID, image, crop)
	if err != nil {
		writeServiceError(w, r, h.log, err, "player not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"avatarUrl": domain.AvatarURL(id)})
}

// Delete handles DELETE /api/v1/me/avatar.
func (h *Avatar) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), userID); err != nil {
		writeServiceError(w, r, h.log, err, "player not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Get handles GET /api/v1/avatars/{id}. It needs no token, so it works in
// <img src>. An avatar never changes (a new upload gets a new id), so it
// may be cached for good.
func (h *Avatar) Get(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, h.log, err, "avatar not found")
		return
	}
	header := w.Header()
	header.Set("Content-Type", a.ContentType)
	header.Set("Cache-Control", "public, max-age=31536000, immutable")
	header.Set("ETag", `"`+a.ID+`"`)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cross-Origin-Resource-Policy", "cross-origin")
	header.Set("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(w, r, "", a.CreatedAt, bytes.NewReader(a.Image))
}

var cropFields = []string{"x", "y", "width", "height"}

// readAvatarForm reads the upload form part by part, so the image is never
// written to disk.
func readAvatarForm(r *http.Request) ([]byte, *domain.Crop, error) {
	invalid := &domain.FieldError{Field: "image", Message: `send the image as multipart/form-data in the field "image"`}
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, nil, invalid
	}

	var image []byte
	values := map[string]string{}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err == nil {
			switch name := part.FormName(); name {
			case "image":
				image, err = io.ReadAll(io.LimitReader(part, service.MaxAvatarUpload+1))
			case "x", "y", "width", "height":
				var b []byte
				b, err = io.ReadAll(io.LimitReader(part, 32))
				values[name] = string(b)
			}
		}
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig):
			return nil, nil, domain.ErrImageTooLarge
		case err != nil:
			return nil, nil, invalid
		}
	}
	if len(image) == 0 {
		return nil, nil, &domain.FieldError{Field: "image", Message: "choose an image to upload"}
	}

	crop, err := parseCrop(values)
	return image, crop, err
}

// parseCrop reads x, y, width and height: all of them or none. Crop tools
// may give fractions, so the numbers are rounded.
func parseCrop(values map[string]string) (*domain.Crop, error) {
	if len(values) == 0 {
		return nil, nil
	}
	var n [4]int
	for i, field := range cropFields {
		s, ok := values[field]
		if !ok {
			return nil, &domain.FieldError{Field: "crop", Message: "send x, y, width and height together"}
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil || !(math.Abs(f) <= 1e6) { // also NaN
			return nil, &domain.FieldError{Field: field, Message: "must be a number of pixels"}
		}
		n[i] = int(math.Round(f))
	}
	return &domain.Crop{X: n[0], Y: n[1], Width: n[2], Height: n[3]}, nil
}
