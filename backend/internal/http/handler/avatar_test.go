package handler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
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

type fakeAvatarService struct {
	id     string
	avatar *domain.Avatar
	err    error

	gotUserID string
	gotID     string
	gotImage  []byte
	gotCrop   *domain.Crop
}

func (f *fakeAvatarService) Upload(_ context.Context, userID string, image []byte, crop *domain.Crop) (string, error) {
	f.gotUserID, f.gotImage, f.gotCrop = userID, image, crop
	return f.id, f.err
}

func (f *fakeAvatarService) Get(_ context.Context, id string) (*domain.Avatar, error) {
	f.gotID = id
	return f.avatar, f.err
}

func (f *fakeAvatarService) Delete(_ context.Context, userID string) error {
	f.gotUserID = userID
	return f.err
}

type formPart struct {
	name, filename, value string
}

// multipartBody builds an upload form.
func multipartBody(t *testing.T, parts ...formPart) (string, string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for _, p := range parts {
		var dst io.Writer
		var err error
		if p.filename != "" {
			dst, err = w.CreateFormFile(p.name, p.filename)
		} else {
			dst, err = w.CreateFormField(p.name)
		}
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(dst, p.value)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String(), w.FormDataContentType()
}

func upload(t *testing.T, svc *fakeAvatarService, body, contentType string, signedIn bool) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var logs bytes.Buffer
	h := NewAvatar(svc, slog.New(slog.NewTextHandler(&logs, nil)))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/me/avatar", strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	if signedIn {
		req = req.WithContext(httpx.WithAuth(req.Context(), httpx.Auth{UserID: "me", RegistrationComplete: true}))
	}
	rec := httptest.NewRecorder()
	h.Upload(rec, req)
	return rec, logs.String()
}

func TestAvatarUpload(t *testing.T) {
	svc := &fakeAvatarService{id: "new-id"}
	body, ct := multipartBody(t,
		formPart{name: "x", value: "10.4"}, formPart{name: "y", value: " 20 "},
		formPart{name: "note", value: "ignored"},
		formPart{name: "image", filename: "me.jpg", value: "JPEGDATA"},
		formPart{name: "width", value: "300.5"}, formPart{name: "height", value: "300"},
	)
	rec, _ := upload(t, svc, body, ct, true)

	if rec.Code != http.StatusOK || jsonBody(t, rec)["avatarUrl"] != "/api/v1/avatars/new-id" {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	want := &domain.Crop{X: 10, Y: 20, Width: 301, Height: 300}
	if svc.gotUserID != "me" || string(svc.gotImage) != "JPEGDATA" || !reflect.DeepEqual(svc.gotCrop, want) {
		t.Errorf("uploaded %q for %q with crop %+v", svc.gotImage, svc.gotUserID, svc.gotCrop)
	}

	// Without a crop.
	svc = &fakeAvatarService{id: "new-id"}
	body, ct = multipartBody(t, formPart{name: "image", filename: "me.png", value: "PNG"})
	if rec, _ := upload(t, svc, body, ct, true); rec.Code != http.StatusOK || svc.gotCrop != nil {
		t.Errorf("without a crop: status %d, crop %+v", rec.Code, svc.gotCrop)
	}
}

func TestAvatarUploadErrors(t *testing.T) {
	image := formPart{name: "image", filename: "me.jpg", value: "JPEG"}
	form := func(parts ...formPart) (string, string) { return multipartBody(t, parts...) }
	huge := strings.Repeat("a", service.MaxAvatarUpload+maxFormOverhead)

	tests := []struct {
		name       string
		body, ct   string
		signedIn   bool
		err        error
		wantStatus int
		wantCode   string
		wantField  any
	}{
		{name: "not signed in", wantStatus: 401, wantCode: "unauthorized"},
		{name: "JSON instead of a form", body: `{}`, ct: "application/json", signedIn: true, wantStatus: 400, wantCode: "invalid_field", wantField: "image"},
		{name: "broken form", body: "--x\r\nnonsense", ct: "multipart/form-data; boundary=x", signedIn: true, wantStatus: 400, wantCode: "invalid_field", wantField: "image"},
		{name: "too big", body: "--x\r\nContent-Disposition: form-data; name=\"image\"; filename=\"a\"\r\n\r\n" + huge, ct: "multipart/form-data; boundary=x", signedIn: true, wantStatus: 413, wantCode: "image_too_large"},
		{name: "unsupported image", signedIn: true, err: domain.ErrUnsupportedImage, wantStatus: 415, wantCode: "unsupported_image"},
		{name: "bad crop", signedIn: true, err: &domain.FieldError{Field: "crop", Message: "the crop must be square"}, wantStatus: 400, wantCode: "invalid_field", wantField: "crop"},
		{name: "database error", signedIn: true, err: errors.New("boom"), wantStatus: 500, wantCode: "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, ct := tt.body, tt.ct
			if body == "" {
				body, ct = form(image)
			}
			rec, _ := upload(t, &fakeAvatarService{err: tt.err}, body, ct, tt.signedIn)
			got := jsonBody(t, rec)
			if rec.Code != tt.wantStatus || got["code"] != tt.wantCode || got["field"] != tt.wantField {
				t.Errorf("status %d, body %v; want %d %s field %v", rec.Code, got, tt.wantStatus, tt.wantCode, tt.wantField)
			}
		})
	}

	fields := []struct {
		name  string
		parts []formPart
		field string
	}{
		{"no image", []formPart{{name: "x", value: "1"}}, "image"},
		{"empty image", []formPart{{name: "image", filename: "a.jpg"}}, "image"},
		{"part of the crop", []formPart{image, {name: "x", value: "1"}, {name: "y", value: "1"}}, "crop"},
		{"crop not a number", []formPart{image, {name: "x", value: "1"}, {name: "y", value: "1"}, {name: "width", value: "big"}, {name: "height", value: "1"}}, "width"},
		{"crop NaN", []formPart{image, {name: "x", value: "NaN"}, {name: "y", value: "1"}, {name: "width", value: "1"}, {name: "height", value: "1"}}, "x"},
		{"crop too far", []formPart{image, {name: "x", value: "1"}, {name: "y", value: "1e9"}, {name: "width", value: "1"}, {name: "height", value: "1"}}, "y"},
	}
	for _, tt := range fields {
		svc := &fakeAvatarService{}
		body, ct := form(tt.parts...)
		rec, _ := upload(t, svc, body, ct, true)
		got := jsonBody(t, rec)
		if rec.Code != 400 || got["field"] != tt.field || svc.gotUserID != "" {
			t.Errorf("%s: status %d, body %v; want 400 for %q without uploading", tt.name, rec.Code, got, tt.field)
		}
	}
}

func TestAvatarDelete(t *testing.T) {
	for _, tt := range []struct {
		signedIn   bool
		err        error
		wantStatus int
	}{
		{true, nil, http.StatusNoContent},
		{false, nil, http.StatusUnauthorized},
		{true, errors.New("boom"), http.StatusInternalServerError},
	} {
		svc := &fakeAvatarService{err: tt.err}
		h := NewAvatar(svc, slog.New(slog.DiscardHandler))
		rec := serve(t, h.Delete, request{method: http.MethodDelete, signedIn: tt.signedIn})
		if rec.Code != tt.wantStatus || (tt.wantStatus == http.StatusNoContent && (rec.Body.Len() != 0 || svc.gotUserID != "me")) {
			t.Errorf("status %d (want %d), body %q, user %q", rec.Code, tt.wantStatus, rec.Body, svc.gotUserID)
		}
	}
}

func TestAvatarGet(t *testing.T) {
	avatar := &domain.Avatar{ID: testListingID, Image: []byte("JPEGDATA"), ContentType: "image/jpeg", CreatedAt: time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC)}
	svc := &fakeAvatarService{avatar: avatar}
	h := NewAvatar(svc, slog.New(slog.DiscardHandler))

	rec := serve(t, h.Get, request{method: http.MethodGet, id: testListingID})
	header := rec.Header()
	if rec.Code != http.StatusOK || rec.Body.String() != "JPEGDATA" || svc.gotID != testListingID {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body)
	}
	for key, want := range map[string]string{
		"Content-Type":                 "image/jpeg",
		"Content-Length":               "8",
		"Cache-Control":                "public, max-age=31536000, immutable",
		"ETag":                         `"` + testListingID + `"`,
		"X-Content-Type-Options":       "nosniff",
		"Cross-Origin-Resource-Policy": "cross-origin",
		"Content-Security-Policy":      "default-src 'none'",
	} {
		if got := header.Get(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}

	// The browser already has it.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.SetPathValue("id", testListingID)
	req.Header.Set("If-None-Match", `"`+testListingID+`"`)
	rec = httptest.NewRecorder()
	h.Get(rec, req)
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Errorf("If-None-Match: status %d, body %q", rec.Code, rec.Body)
	}

	h = NewAvatar(&fakeAvatarService{err: domain.ErrNotFound}, slog.New(slog.DiscardHandler))
	rec = serve(t, h.Get, request{method: http.MethodGet, id: "nope"})
	if body := jsonBody(t, rec); rec.Code != http.StatusNotFound || body["error"] != "avatar not found" {
		t.Errorf("unknown avatar: status %d, body %v", rec.Code, body)
	}
}
