package service

import (
	"context"
	"errors"
	"testing"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

type fakePresence struct {
	err    error
	userID string
	idle   bool
	status string
	calls  int
}

func (f *fakePresence) Heartbeat(_ context.Context, userID string, idle bool) (domain.Presence, error) {
	f.calls++
	f.userID, f.idle = userID, idle
	return domain.Presence{Chosen: domain.StatusOnline, Idle: idle, Connected: true}, f.err
}

func (f *fakePresence) SetStatus(_ context.Context, userID, status string) (domain.Presence, error) {
	f.calls++
	f.userID, f.status = userID, status
	return domain.Presence{Chosen: status, Connected: true}, f.err
}

func TestHeartbeat(t *testing.T) {
	store := &fakePresence{}
	p, err := NewPresenceService(store).Heartbeat(context.Background(), "user-1", true)

	if err != nil || store.userID != "user-1" || !store.idle || p.Status() != domain.StatusAway {
		t.Errorf("Heartbeat() = %+v, %v; store got %+v", p, err, store)
	}
}

func TestSetStatus(t *testing.T) {
	store := &fakePresence{}
	p, err := NewPresenceService(store).SetStatus(context.Background(), "user-1", "invisible")

	if err != nil || store.userID != "user-1" || store.status != domain.StatusInvisible || p.Chosen != domain.StatusInvisible {
		t.Errorf("SetStatus() = %+v, %v; store got %+v", p, err, store)
	}
}

func TestSetStatusErrors(t *testing.T) {
	store := &fakePresence{err: errBoom}
	svc := NewPresenceService(store)

	var fe *domain.FieldError
	if _, err := svc.SetStatus(context.Background(), "user-1", "OFFLINE"); !errors.As(err, &fe) || fe.Field != "status" || store.calls != 0 {
		t.Errorf("SetStatus(OFFLINE) error = %v, %d database calls; want a field error and none", err, store.calls)
	}
	if _, err := svc.SetStatus(context.Background(), "user-1", "DND"); !errors.Is(err, errBoom) {
		t.Errorf("SetStatus() error = %v, want errBoom", err)
	}
	if _, err := svc.Heartbeat(context.Background(), "user-1", false); !errors.Is(err, errBoom) {
		t.Errorf("Heartbeat() error = %v, want errBoom", err)
	}
}
