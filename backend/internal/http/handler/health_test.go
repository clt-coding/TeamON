package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakePinger struct {
	err    error
	called bool
	hasDL  bool
}

func (f *fakePinger) Ping(ctx context.Context) error {
	f.called = true
	_, f.hasDL = ctx.Deadline()
	return f.err
}

func TestHealth(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantStatus int
		wantBody   map[string]string
	}{
		{
			name:       "database up",
			wantStatus: http.StatusOK,
			wantBody:   map[string]string{"status": "ok", "database": "ok"},
		},
		{
			name:       "database down",
			pingErr:    errors.New("connection refused"),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   map[string]string{"status": "error", "database": "unreachable"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePinger{err: tt.pingErr}
			rec := httptest.NewRecorder()

			Health(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))

			if !db.called {
				t.Error("Ping was not called")
			}
			if !db.hasDL {
				t.Error("Ping context has no deadline")
			}
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			var body map[string]string
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if len(body) != len(tt.wantBody) {
				t.Errorf("body = %v, want %v", body, tt.wantBody)
			}
			for k, v := range tt.wantBody {
				if body[k] != v {
					t.Errorf("body[%q] = %q, want %q", k, body[k], v)
				}
			}
		})
	}
}

func TestHealthDoesNotLeakError(t *testing.T) {
	db := &fakePinger{err: errors.New("password authentication failed for user secret_user")}
	rec := httptest.NewRecorder()

	Health(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))

	if got := rec.Body.String(); strings.Contains(got, "secret_user") {
		t.Errorf("response leaks the database error: %s", got)
	}
}
