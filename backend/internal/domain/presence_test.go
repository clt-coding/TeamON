package domain

import (
	"errors"
	"testing"
)

func TestPresenceStatus(t *testing.T) {
	tests := []struct {
		name string
		in   Presence
		want string
	}{
		{"online", Presence{Chosen: StatusOnline, Connected: true}, StatusOnline},
		{"online but idle shows away", Presence{Chosen: StatusOnline, Idle: true, Connected: true}, StatusAway},
		{"away", Presence{Chosen: StatusAway, Connected: true}, StatusAway},
		{"away and idle", Presence{Chosen: StatusAway, Idle: true, Connected: true}, StatusAway},
		{"do not disturb", Presence{Chosen: StatusDND, Connected: true}, StatusDND},
		{"idle doesn't change do not disturb", Presence{Chosen: StatusDND, Idle: true, Connected: true}, StatusDND},
		{"invisible shows offline", Presence{Chosen: StatusInvisible, Connected: true}, StatusOffline},
		{"invisible and idle", Presence{Chosen: StatusInvisible, Idle: true, Connected: true}, StatusOffline},
		{"no heartbeat", Presence{Chosen: StatusOnline}, StatusOffline},
		{"no heartbeat, idle", Presence{Chosen: StatusOnline, Idle: true}, StatusOffline},
		{"no heartbeat, do not disturb", Presence{Chosen: StatusDND}, StatusOffline},
		{"no heartbeat, away", Presence{Chosen: StatusAway}, StatusOffline},
		{"no heartbeat, invisible", Presence{Chosen: StatusInvisible}, StatusOffline},
		{"unknown", Presence{}, StatusOffline},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.Status(); got != tt.want {
				t.Errorf("Status() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestParsePresenceStatus(t *testing.T) {
	for in, want := range map[string]string{
		"ONLINE": StatusOnline, "AWAY": StatusAway, "DND": StatusDND, "INVISIBLE": StatusInvisible, " dnd ": StatusDND,
	} {
		if got, err := ParsePresenceStatus(in); err != nil || got != want {
			t.Errorf("ParsePresenceStatus(%q) = %q, %v; want %q", in, got, err, want)
		}
	}

	// OFFLINE can't be picked: that's what INVISIBLE is for.
	for _, in := range []string{"", "  ", "OFFLINE", "BUSY"} {
		got, err := ParsePresenceStatus(in)
		var fe *FieldError
		if got != "" || !errors.As(err, &fe) || fe.Field != "status" {
			t.Errorf("ParsePresenceStatus(%q) = %q, %v; want a status field error", in, got, err)
		}
	}
}
