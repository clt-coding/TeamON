package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// seenAgo moves the user's last heartbeat into the past.
func seenAgo(t *testing.T, db *pgxpool.Pool, userID string, ago time.Duration) {
	t.Helper()
	_, err := db.Exec(context.Background(),
		`update users set last_seen_at = now() - $2 * interval '1 second' where id = $1`, userID, int(ago.Seconds()))
	if err != nil {
		t.Fatal(err)
	}
}

func TestPresenceHeartbeatAndStatus(t *testing.T) {
	db := testDB(t)
	presence := NewPresenceRepository(db)
	ctx := context.Background()
	id := newRegisteredUser(t, db)
	other := newRegisteredUser(t, db)

	// Before the first heartbeat: the default status, not connected.
	p, err := presence.SetStatus(ctx, id, domain.StatusOnline)
	if want := (domain.Presence{Chosen: domain.StatusOnline}); err != nil || p != want {
		t.Fatalf("before a heartbeat = %+v, %v; want %+v", p, err, want)
	}

	p, err = presence.Heartbeat(ctx, id, false)
	if want := (domain.Presence{Chosen: domain.StatusOnline, Connected: true}); err != nil || p != want {
		t.Fatalf("Heartbeat() = %+v, %v; want %+v", p, err, want)
	}
	p, err = presence.Heartbeat(ctx, id, true)
	if want := (domain.Presence{Chosen: domain.StatusOnline, Idle: true, Connected: true}); err != nil || p != want {
		t.Fatalf("Heartbeat(idle) = %+v, %v; want %+v", p, err, want)
	}

	// Every status can be saved, and stays after the next heartbeat.
	for _, status := range []string{domain.StatusAway, domain.StatusDND, domain.StatusInvisible, domain.StatusOnline} {
		p, err := presence.SetStatus(ctx, id, status)
		if want := (domain.Presence{Chosen: status, Idle: true, Connected: true}); err != nil || p != want {
			t.Errorf("SetStatus(%s) = %+v, %v; want %+v", status, p, err, want)
		}
		if p, err := presence.Heartbeat(ctx, id, true); err != nil || p.Chosen != status {
			t.Errorf("heartbeat after SetStatus(%s) = %+v, %v", status, p, err)
		}
	}

	// Other users are not touched.
	if p, err := presence.SetStatus(ctx, other, domain.StatusOnline); err != nil || p.Connected || p.Idle {
		t.Errorf("other user = %+v, %v; want not connected", p, err)
	}
}

func TestPresenceTimesOut(t *testing.T) {
	db := testDB(t)
	presence := NewPresenceRepository(db)
	ctx := context.Background()
	id := newRegisteredUser(t, db)

	for ago, want := range map[time.Duration]bool{
		0:                 true,
		2 * time.Minute:   true, // one missed heartbeat is fine
		140 * time.Second: true,
		160 * time.Second: false,
		24 * time.Hour:    false,
	} {
		seenAgo(t, db, id, ago)
		p, err := presence.SetStatus(ctx, id, domain.StatusOnline)
		if err != nil || p.Connected != want {
			t.Errorf("last heartbeat %v ago: %+v, %v; want connected = %v", ago, p, err, want)
		}
	}
}

func TestPresenceErrors(t *testing.T) {
	presence := NewPresenceRepository(testDB(t))
	ctx := context.Background()

	if _, err := presence.Heartbeat(ctx, unknownID, false); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Heartbeat() of an unknown user: error = %v, want ErrNotFound", err)
	}
	if _, err := presence.SetStatus(ctx, unknownID, domain.StatusDND); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("SetStatus() of an unknown user: error = %v, want ErrNotFound", err)
	}
	if _, err := presence.SetStatus(ctx, unknownID, "BUSY"); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("SetStatus() with an unknown status: error = %v, want the database to reject it", err)
	}
	if _, err := presence.Heartbeat(cancelled(), unknownID, false); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Heartbeat() with a cancelled context: error = %v, want a database error", err)
	}
}

// Profiles and listings carry the presence of their player.
func TestPresenceInProfilesAndListings(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	profiles, listings, presence := NewProfileRepository(db), NewListingRepository(db), NewPresenceRepository(db)
	id, username := newCaptain(t, db, ptr("GOLD"), []string{"PL"}, []string{})
	listing := mustCreate(t, listings, id, listingInput("Duo"))

	if want := (domain.Presence{Chosen: domain.StatusOnline}); listing.Author.Presence != want {
		t.Errorf("new listing's author = %+v, want %+v", listing.Author.Presence, want)
	}

	if _, err := presence.Heartbeat(ctx, id, true); err != nil {
		t.Fatal(err)
	}
	want, err := presence.SetStatus(ctx, id, domain.StatusDND)
	if err != nil || !want.Connected {
		t.Fatalf("SetStatus() = %+v, %v", want, err)
	}

	check := func(name string, got domain.Presence, err error) {
		t.Helper()
		if err != nil || got != want {
			t.Errorf("%s = %+v, %v; want %+v", name, got, err, want)
		}
	}

	before, err := profiles.GetByUserID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	check("own profile", before.Presence, nil)
	public, err := profiles.GetPublicByUsername(ctx, username)
	if err != nil {
		t.Fatal(err)
	}
	check("public profile", public.Presence, nil)
	one, err := listings.GetByID(ctx, listing.ID)
	if err != nil {
		t.Fatal(err)
	}
	check("listing", one.Author.Presence, nil)
	list, err := listings.List(ctx, domain.ListingFilter{AuthorID: id, Statuses: []string{domain.ListingActive}, Limit: 5})
	if err != nil || len(list) != 1 {
		t.Fatalf("List() = %d listings, %v", len(list), err)
	}
	check("listing search", list[0].Author.Presence, nil)
	saved, err := profiles.Upsert(ctx, id, domain.ProfileInput{Gender: "UNSPECIFIED", VoiceChatPref: "ANY", PlayStyle: "CASUAL"})
	if err != nil {
		t.Fatal(err)
	}
	check("saved profile", saved.Presence, nil)

	// A heartbeat doesn't count as a change of the profile.
	if _, err := presence.Heartbeat(ctx, id, false); err != nil {
		t.Fatal(err)
	}
	after, err := profiles.GetByUserID(ctx, id)
	if err != nil || !after.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Errorf("updatedAt after a heartbeat = %v, %v; want %v", after.UpdatedAt, err, saved.UpdatedAt)
	}
}

func TestLogoutShowsOffline(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	presence, sessions := NewPresenceRepository(db), NewSessionRepository(db)
	id, other := newRegisteredUser(t, db), newRegisteredUser(t, db)
	for _, user := range []string{id, other} {
		if _, err := presence.Heartbeat(ctx, user, true); err != nil {
			t.Fatal(err)
		}
		if _, err := presence.SetStatus(ctx, user, domain.StatusDND); err != nil {
			t.Fatal(err)
		}
	}
	token := uniqueEmail()
	if _, err := sessions.Create(ctx, domain.NewSession{UserID: id, TokenHash: token, AuthMethod: domain.AuthMethodPassword,
		ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	if err := sessions.RevokeByTokenHash(ctx, token); err != nil {
		t.Fatal(err)
	}

	// Offline right away; the picked status is kept for the next sign-in.
	p, err := presence.SetStatus(ctx, id, domain.StatusDND)
	if want := (domain.Presence{Chosen: domain.StatusDND}); err != nil || p != want {
		t.Errorf("after logout = %+v, %v; want %+v", p, err, want)
	}
	if p, _ := presence.SetStatus(ctx, other, domain.StatusDND); !p.Connected {
		t.Error("someone else's logout must not show this player offline")
	}

	// Signing out again with the same, already revoked token changes nothing.
	if _, err := presence.Heartbeat(ctx, id, false); err != nil {
		t.Fatal(err)
	}
	if err := sessions.RevokeByTokenHash(ctx, token); err != nil {
		t.Fatal(err)
	}
	if p, _ := presence.SetStatus(ctx, id, domain.StatusDND); !p.Connected {
		t.Error("a revoked token must not show the player offline (they may be signed in elsewhere)")
	}
}
