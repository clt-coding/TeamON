package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// exec runs a statement that must work.
func exec(t *testing.T, db *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := db.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func count(t *testing.T, db *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// userColumn is a column with a user's id, e.g. sessions.user_id.
type userColumn struct{ table, column string }

// columnsReferencingUsers finds every foreign key to users, so that a table
// added later is checked too.
func columnsReferencingUsers(t *testing.T, db *pgxpool.Pool) []userColumn {
	t.Helper()
	rows, _ := db.Query(context.Background(), `
		select c.conrelid::regclass::text, a.attname::text
		from pg_constraint c
		join pg_attribute a on a.attrelid = c.conrelid and a.attnum = c.conkey[1]
		where c.contype = 'f' and c.confrelid = 'public.users'::regclass
		order by 1, 2`)
	columns, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (c userColumn, err error) {
		err = row.Scan(&c.table, &c.column)
		return c, err
	})
	if err != nil || len(columns) < 9 {
		t.Fatalf("foreign keys to users = %v, %v; want at least the 9 known ones", columns, err)
	}
	return columns
}

// account is a player with a row in every table that has users' data.
type account struct {
	id, username, email, listing string
}

func newFullAccount(t *testing.T, db *pgxpool.Pool) account {
	t.Helper()
	ctx := context.Background()
	id, username := newCaptain(t, db, ptr("GOLD"), []string{"PL"}, []string{}) // profile with a Discord tag
	a := account{id: id, username: username}
	u, err := NewUserRepository(db).GetByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	a.email = u.Email
	a.listing = mustCreate(t, NewListingRepository(db), id, listingInput("Duo")).ID

	if _, err := NewAvatarRepository(db).Replace(ctx, id, domain.NewAvatar{Image: []byte("jpeg"), ContentType: "image/jpeg", Width: 1, Height: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewSessionRepository(db).Create(ctx, domain.NewSession{UserID: id, TokenHash: uniqueEmail(), AuthMethod: domain.AuthMethodPassword, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	// A sign-in code (linked only by email) and one linked to the user, sent
	// to another address.
	if _, err := NewOTPRepository(db).Create(ctx, domain.NewOTP{Email: a.email, Purpose: domain.OTPPurposeAuth, CodeHash: "h", IPAddress: "203.0.113.5", ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	exec(t, db, `insert into otp_codes (email, user_id, code_hash, purpose, expires_at)
		values ($1, $2, 'h', 'CHANGE_EMAIL', now() + interval '1 minute')`, uniqueEmail(), id)
	exec(t, db, `insert into passkey_credentials (id, user_id, public_key) values (decode(md5($2), 'hex'), $1::uuid, 'key')`, id, id)
	exec(t, db, `insert into webauthn_ceremonies (user_id, challenge, ceremony_type, session_data, expires_at)
		values ($1, $2, 'REGISTRATION', '{}', now() + interval '1 minute')`, id, uniqueEmail())
	return a
}

// apply makes the player apply to a listing and both sides write a message.
func apply(t *testing.T, db *pgxpool.Pool, applicant, captain account) (application string) {
	t.Helper()
	err := db.QueryRow(context.Background(), `
		insert into applications (listing_id, applicant_id, initial_note) values ($1, $2, 'hej') returning id::text`,
		captain.listing, applicant.id).Scan(&application)
	if err != nil {
		t.Fatal(err)
	}
	for _, sender := range []string{applicant.id, captain.id} {
		exec(t, db, `insert into chat_messages (application_id, sender_id, content) values ($1, $2, 'hej')`, application, sender)
	}
	return application
}

func TestUserDeleteRemovesEverything(t *testing.T) {
	db := testDB(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	gone, stays, third := newFullAccount(t, db), newFullAccount(t, db), newFullAccount(t, db)
	apply(t, db, gone, stays)          // the deleted player's application…
	apply(t, db, stays, gone)          // …one to their listing…
	kept := apply(t, db, stays, third) // …and one between two other players.
	columns := columnsReferencingUsers(t, db)

	rowsOf := func(a account) map[string]int {
		m := map[string]int{
			"users":           count(t, db, `select count(*) from users where id = $1`, a.id),
			"otp_codes.email": count(t, db, `select count(*) from otp_codes where email = $1`, a.email),
		}
		for _, c := range columns {
			m[c.table+"."+c.column] = count(t, db, fmt.Sprintf(`select count(*) from %s where %s = $1`, c.table, c.column), a.id)
		}
		return m
	}
	// The test is worth something only if there is a row everywhere first.
	for where, n := range rowsOf(gone) {
		if n == 0 {
			t.Errorf("before deleting: no rows in %s; add one to newFullAccount", where)
		}
	}

	if err := users.Delete(ctx, gone.id); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	for where, n := range rowsOf(gone) {
		if n != 0 {
			t.Errorf("after deleting: %d rows left in %s", n, where)
		}
	}
	if _, err := users.GetByID(ctx, gone.id); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetByID() error = %v, want ErrNotFound", err)
	}
	if _, err := users.GetLoginByEmail(ctx, gone.email); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetLoginByEmail() error = %v, want ErrNotFound (no signing in)", err)
	}
	if _, err := NewProfileRepository(db).GetPublicByUsername(ctx, gone.username); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetPublicByUsername() error = %v, want ErrNotFound", err)
	}

	// Other players keep everything of theirs.
	for where, n := range rowsOf(stays) {
		if n == 0 {
			t.Errorf("another player lost their rows in %s", where)
		}
	}
	if n := count(t, db, `select count(*) from chat_messages where application_id = $1`, kept); n != 2 {
		t.Errorf("a chat of other players has %d messages, want 2", n)
	}

	// Deleting again is fine.
	if err := users.Delete(ctx, gone.id); err != nil {
		t.Errorf("second Delete() error = %v, want nil", err)
	}
}

// Deleting a listing removes its applications and their chats (on delete
// cascade in the schema), and nothing else: both players and the
// applicant's other applications stay.
func TestListingDeleteRemovesApplications(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	captain, applicant, other := newFullAccount(t, db), newFullAccount(t, db), newFullAccount(t, db)
	gone := apply(t, db, applicant, captain)
	kept := apply(t, db, applicant, other)

	if err := NewListingRepository(db).Delete(ctx, captain.listing); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if n := count(t, db, `select count(*) from applications where listing_id = $1`, captain.listing); n != 0 {
		t.Errorf("applications of the deleted listing = %d, want 0", n)
	}
	if n := count(t, db, `select count(*) from chat_messages where application_id = $1`, gone); n != 0 {
		t.Errorf("chat messages of its application = %d, want 0", n)
	}
	if n := count(t, db, `select count(*) from applications where id = $1`, kept); n != 1 {
		t.Errorf("application to another listing: %d rows, want 1", n)
	}
	if n := count(t, db, `select count(*) from chat_messages where application_id = $1`, kept); n != 2 {
		t.Errorf("chat messages of another application = %d, want 2", n)
	}
	if n := count(t, db, `select count(*) from users where id = any($1::uuid[])`, []string{captain.id, applicant.id}); n != 2 {
		t.Errorf("players after deleting the listing = %d, want 2", n)
	}
}

func TestUserDeleteFreesEmailAndUsername(t *testing.T) {
	db := testDB(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	a := newFullAccount(t, db)
	if err := users.Delete(ctx, a.id); err != nil {
		t.Fatal(err)
	}

	again, err := users.UpsertVerified(ctx, a.email)
	if err != nil || again.ID == a.id || again.RegistrationComplete() {
		t.Fatalf("signing up again = %+v, %v; want a new, empty account", again, err)
	}
	if _, err := users.CompleteRegistration(ctx, again.ID, a.username, testHash, nil); err != nil {
		t.Errorf("taking the username again: error = %v", err)
	}
	if _, err := NewProfileRepository(db).GetByUserID(ctx, again.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("profile of the new account: error = %v, want ErrNotFound", err)
	}
}

func TestUserDeleteError(t *testing.T) {
	if err := NewUserRepository(testDB(t)).Delete(cancelled(), unknownID); err == nil {
		t.Error("Delete() with a cancelled context: want error")
	}
}

func TestSessionIsActive(t *testing.T) {
	db := testDB(t)
	sessions := NewSessionRepository(db)
	ctx := context.Background()
	start := func(userID string, ttl time.Duration) (id, token string) {
		t.Helper()
		token = uniqueEmail()
		id, err := sessions.Create(ctx, domain.NewSession{UserID: userID, TokenHash: token, AuthMethod: domain.AuthMethodEmailOTP, ExpiresAt: time.Now().Add(ttl)})
		if err != nil {
			t.Fatal(err)
		}
		return id, token
	}
	check := func(name, sessionID, userID string, want bool) {
		t.Helper()
		if got, err := sessions.IsActive(ctx, sessionID, userID); err != nil || got != want {
			t.Errorf("%s: IsActive() = %v, %v; want %v", name, got, err, want)
		}
	}
	userID, otherID := newSessionUser(t, db), newSessionUser(t, db)

	id, token := start(userID, time.Hour)
	second, _ := start(userID, time.Hour)
	check("signed in", id, userID, true)
	check("someone else's session", id, otherID, false)
	check("unknown session", unknownID, userID, false)

	rotated := uniqueEmail()
	if _, err := sessions.Rotate(ctx, token, rotated); err != nil {
		t.Fatal(err)
	}
	check("after a refresh", id, userID, true)

	if err := sessions.RevokeByTokenHash(ctx, rotated); err != nil {
		t.Fatal(err)
	}
	check("signed out", id, userID, false)
	check("signed in on another device", second, userID, true)

	if err := NewUserRepository(db).Delete(ctx, userID); err != nil {
		t.Fatal(err)
	}
	check("deleted account", second, userID, false)

	short, _ := start(otherID, 50*time.Millisecond)
	time.Sleep(100 * time.Millisecond)
	check("expired", short, otherID, false)

	if _, err := sessions.IsActive(cancelled(), id, userID); err == nil {
		t.Error("IsActive() with a cancelled context: want error")
	}
}
