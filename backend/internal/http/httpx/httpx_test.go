package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	WriteJSON(w, http.StatusCreated, map[string]int{"n": 1})

	if w.Code != http.StatusCreated || w.Header().Get("Content-Type") != "application/json" || w.Body.String() != "{\"n\":1}\n" {
		t.Errorf("got %d %q %q", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
}

func TestWriteError(t *testing.T) {
	w := httptest.NewRecorder()
	WriteError(w, http.StatusBadRequest, "invalid_code", "invalid or expired code")

	want := "{\"error\":\"invalid or expired code\",\"code\":\"invalid_code\"}\n"
	if w.Code != http.StatusBadRequest || w.Body.String() != want {
		t.Errorf("got %d %q, want 400 %q", w.Code, w.Body.String(), want)
	}
}

func TestAuthContext(t *testing.T) {
	if _, ok := AuthFrom(context.Background()); ok {
		t.Error("AuthFrom(empty context) ok = true")
	}
	a := Auth{UserID: "u", SessionID: "s", RegistrationComplete: true}
	got, ok := AuthFrom(WithAuth(context.Background(), a))
	if !ok || got != a {
		t.Errorf("AuthFrom() = %+v, %v; want %+v", got, ok, a)
	}
}
