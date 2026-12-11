package handler

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
)

type fakePresenceService struct {
	presence domain.Presence
	err      error

	calls  int
	userID string
	idle   bool
	status string
}

func (f *fakePresenceService) Heartbeat(_ context.Context, userID string, idle bool) (domain.Presence, error) {
	f.calls++
	f.userID, f.idle = userID, idle
	return f.presence, f.err
}

func (f *fakePresenceService) SetStatus(_ context.Context, userID, status string) (domain.Presence, error) {
	f.calls++
	f.userID, f.status = userID, status
	return f.presence, f.err
}

func newPresenceHandler(svc PresenceService) (*Presence, *bytes.Buffer) {
	var logs bytes.Buffer
	return NewPresence(svc, slog.New(slog.NewTextHandler(&logs, nil))), &logs
}

var asMe = signedIn(httpx.Auth{UserID: "me", RegistrationComplete: true})

func TestHeartbeat(t *testing.T) {
	for body, idle := range map[string]bool{`{"idle": true}`: true, `{"idle": false}`: false} {
		svc := &fakePresenceService{presence: domain.Presence{Chosen: domain.StatusOnline, Idle: idle, Connected: true}}
		h, _ := newPresenceHandler(svc)

		w := do(h.Heartbeat, http.MethodPost, body, asMe)

		want := map[string]string{"status": "ONLINE", "presenceStatus": "ONLINE"}
		if idle {
			want["status"] = "AWAY"
		}
		if got := decode[map[string]string](t, w); w.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: status %d, body %v; want %v", body, w.Code, got, want)
		}
		if svc.calls != 1 || svc.userID != "me" || svc.idle != idle {
			t.Errorf("%s: service got %+v", body, svc)
		}
	}
}

func TestSetStatus(t *testing.T) {
	svc := &fakePresenceService{presence: domain.Presence{Chosen: domain.StatusInvisible, Connected: true}}
	h, _ := newPresenceHandler(svc)

	w := do(h.SetStatus, http.MethodPut, `{"status": "INVISIBLE"}`, asMe)

	want := map[string]string{"status": "OFFLINE", "presenceStatus": "INVISIBLE"}
	if got := decode[map[string]string](t, w); w.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
		t.Errorf("status %d, body %v; want %v", w.Code, got, want)
	}
	if svc.userID != "me" || svc.status != "INVISIBLE" {
		t.Errorf("service got %+v", svc)
	}
}

func TestPresenceErrors(t *testing.T) {
	heartbeat := func(h *Presence) http.HandlerFunc { return h.Heartbeat }
	setStatus := func(h *Presence) http.HandlerFunc { return h.SetStatus }
	badStatus := &domain.FieldError{Field: "status", Message: "must be one of ONLINE, AWAY, DND, INVISIBLE"}
	tests := []struct {
		name       string
		handle     func(*Presence) http.HandlerFunc
		body       string
		signedIn   bool
		err        error
		wantStatus int
		wantCode   string
		wantField  string
		wantCalls  int
	}{
		{"heartbeat, not signed in", heartbeat, `{"idle": true}`, false, nil, 401, "unauthorized", "", 0},
		{"heartbeat, not JSON", heartbeat, `{`, true, nil, 400, "invalid_json", "", 0},
		{"heartbeat, empty body", heartbeat, ``, true, nil, 400, "invalid_json", "", 0},
		{"heartbeat, wrong type", heartbeat, `{"idle": "yes"}`, true, nil, 400, "invalid_json", "", 0},
		{"heartbeat, no idle", heartbeat, `{}`, true, nil, 400, "invalid_field", "idle", 0},
		{"heartbeat, null idle", heartbeat, `{"idle": null}`, true, nil, 400, "invalid_field", "idle", 0},
		{"heartbeat, user gone", heartbeat, `{"idle": true}`, true, domain.ErrNotFound, 404, "not_found", "", 1},
		{"heartbeat, database error", heartbeat, `{"idle": true}`, true, errors.New("secret"), 500, "internal_error", "", 1},
		{"status, not signed in", setStatus, `{"status": "DND"}`, false, nil, 401, "unauthorized", "", 0},
		{"status, not JSON", setStatus, `{`, true, nil, 400, "invalid_json", "", 0},
		{"status, wrong type", setStatus, `{"status": 1}`, true, nil, 400, "invalid_json", "", 0},
		{"status, unknown", setStatus, `{"status": "BUSY"}`, true, badStatus, 400, "invalid_field", "status", 1},
		{"status, database error", setStatus, `{"status": "DND"}`, true, errors.New("secret"), 500, "internal_error", "", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakePresenceService{err: tt.err}
			h, logs := newPresenceHandler(svc)
			var mutate []func(*http.Request)
			if tt.signedIn {
				mutate = append(mutate, asMe)
			}

			w := do(tt.handle(h), http.MethodPost, tt.body, mutate...)

			body := decode[httpx.ErrorBody](t, w)
			if w.Code != tt.wantStatus || body.Code != tt.wantCode || body.Field != tt.wantField || body.Error == "" {
				t.Errorf("status %d, body %+v", w.Code, body)
			}
			if svc.calls != tt.wantCalls {
				t.Errorf("%d service calls, want %d", svc.calls, tt.wantCalls)
			}
			if strings.Contains(w.Body.String(), "secret") || (tt.wantStatus == 500 && !strings.Contains(logs.String(), "secret")) {
				t.Errorf("internal errors must be logged, not returned: body %s, logs %s", w.Body, logs)
			}
		})
	}
}
