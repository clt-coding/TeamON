package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/clt-coding/TeamON/backend/internal/config"
	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/handler"
	"github.com/clt-coding/TeamON/backend/internal/pkg/hasher"
	"github.com/clt-coding/TeamON/backend/internal/pkg/jwt"
	"github.com/clt-coding/TeamON/backend/internal/repository"
)

// testAPI is the whole API on a real database (TEST_DATABASE_URL, like the
// repository tests).
type testAPI struct {
	t      *testing.T
	pool   *pgxpool.Pool
	tokens *jwt.Manager
	router http.Handler
}

func newTestAPI(t *testing.T) *testAPI {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	cfg := &config.Config{AppEnv: "development", JWTSecret: "jwt-secret-jwt-secret-jwt-secret-1234",
		OTPSecret: "otp-secret-otp-secret-otp-secret-1234", JWTAccessTTL: time.Minute, JWTRefreshExpirationDays: 1}
	return &testAPI{t: t, pool: pool, tokens: jwt.NewManager(cfg.JWTSecret, cfg.JWTAccessTTL),
		router: newRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool)}
}

// device is a signed-in browser.
type device struct{ userID, access, refresh string }

func (a *testAPI) signIn(userID string) device {
	a.t.Helper()
	d := device{userID: userID, refresh: fmt.Sprintf("refresh-%d", time.Now().UnixNano())}
	sessionID, err := repository.NewSessionRepository(a.pool).Create(context.Background(), domain.NewSession{
		UserID: userID, TokenHash: hasher.HashToken(d.refresh), AuthMethod: domain.AuthMethodEmailOTP, ExpiresAt: time.Now().Add(time.Hour)})
	if err != nil {
		a.t.Fatal(err)
	}
	if d.access, _, err = a.tokens.Issue(userID, sessionID, true); err != nil {
		a.t.Fatal(err)
	}
	return d
}

func (a *testAPI) newPlayer(name string) (device, string) {
	a.t.Helper()
	username := fmt.Sprintf("%s%d", name, time.Now().UnixNano()%1e12)
	users := repository.NewUserRepository(a.pool)
	u, err := users.UpsertVerified(context.Background(), username+"@example.com")
	if err != nil {
		a.t.Fatal(err)
	}
	hash := "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaGhhc2g"
	if _, err := users.CompleteRegistration(context.Background(), u.ID, username, hash, nil); err != nil {
		a.t.Fatal(err)
	}
	return a.signIn(u.ID), username
}

// call sends a request from the device and checks the status.
func (a *testAPI) call(d device, method, path, body string, wantStatus int) string {
	a.t.Helper()
	r := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	if d.access != "" {
		r.Header.Set("Authorization", "Bearer "+d.access)
	}
	if d.refresh != "" {
		r.AddCookie(&http.Cookie{Name: handler.RefreshCookieName, Value: d.refresh})
	}
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, r)
	if w.Code != wantStatus {
		a.t.Errorf("%s %s = %d %s, want %d", method, path, w.Code, w.Body, wantStatus)
	}
	return w.Body.String()
}

const (
	testProfile = `{"discord": "secret_tag", "positions": ["MID"], "languages": ["PL"]}`
	testListing = `{"title": "Szukam duo", "roles": ["SUPPORT"], "commitment": "ONE_DAY"}`
)

func TestDeletedAccountLosesAccess(t *testing.T) {
	a := newTestAPI(t)
	me, username := a.newPlayer("gone")
	phone := a.signIn(me.userID)
	friend, _ := a.newPlayer("friend")
	a.call(me, "PUT", "/me/profile", testProfile, 200)
	a.call(me, "POST", "/listings", testListing, 201)
	a.call(phone, "GET", "/me", "", 200)
	a.call(friend, "GET", "/players/"+username, "", 200)

	a.call(device{}, "DELETE", "/me", "", 401)
	a.call(me, "DELETE", "/me", "", 204)

	// The access tokens haven't expired, but they open nothing any more.
	for _, d := range []device{me, phone} {
		for _, path := range []string{"/me", "/me/profile", "/me/listings", "/listings", "/players/" + username} {
			if body := a.call(d, "GET", path, "", 401); !strings.Contains(body, "invalid_token") {
				t.Errorf("GET %s = %s, want invalid_token", path, body)
			}
		}
		a.call(d, "PUT", "/me/profile", testProfile, 401)
		a.call(d, "POST", "/listings", testListing, 401)
		a.call(d, "POST", "/me/heartbeat", `{"idle": false}`, 401)
		a.call(d, "DELETE", "/me", "", 401)
		a.call(d, "POST", "/auth/refresh", "", 401)
	}

	// Others can't find the player either.
	a.call(friend, "GET", "/players/"+username, "", 404)
	if body := a.call(friend, "GET", "/listings?author="+username, "", 200); !strings.Contains(body, `"listings":[]`) {
		t.Errorf("listings of the deleted player = %s", body)
	}
}

func TestPresenceSeenByOthers(t *testing.T) {
	a := newTestAPI(t)
	me, username := a.newPlayer("me")
	friend, _ := a.newPlayer("friend")
	a.call(me, "PUT", "/me/profile", testProfile, 200)
	a.call(me, "POST", "/listings", testListing, 201)

	seenAs := func(want string) {
		t.Helper()
		for _, path := range []string{"/players/" + username, "/listings?author=" + username} {
			body := a.call(friend, "GET", path, "", 200)
			if !strings.Contains(body, `"status":"`+want+`"`) {
				t.Errorf("GET %s = %s, want status %s", path, body, want)
			}
			if strings.Contains(body, "presenceStatus") || strings.Contains(body, "INVISIBLE") {
				t.Errorf("GET %s = %s: shows others what the player picked", path, body)
			}
		}
	}

	seenAs("OFFLINE")
	a.call(me, "POST", "/me/heartbeat", `{"idle": false}`, 200)
	seenAs("ONLINE")
	a.call(me, "POST", "/me/heartbeat", `{"idle": true}`, 200)
	seenAs("AWAY")
	a.call(me, "PUT", "/me/status", `{"status": "DND"}`, 200)
	seenAs("DND")
	a.call(me, "PUT", "/me/status", `{"status": "INVISIBLE"}`, 200)
	seenAs("OFFLINE")
	if body := a.call(me, "GET", "/me/profile", "", 200); !strings.Contains(body, `"presenceStatus":"INVISIBLE"`) || !strings.Contains(body, `"status":"OFFLINE"`) {
		t.Errorf("own profile = %s, want presenceStatus INVISIBLE and status OFFLINE", body)
	}

	// Signing out: offline at once, and a late heartbeat changes nothing.
	a.call(me, "PUT", "/me/status", `{"status": "ONLINE"}`, 200)
	seenAs("AWAY")
	a.call(me, "POST", "/auth/logout", "", 204)
	seenAs("OFFLINE")
	a.call(me, "POST", "/me/heartbeat", `{"idle": false}`, 401)
	seenAs("OFFLINE")

	// The picked status is still there after signing in again.
	again := a.signIn(me.userID)
	a.call(again, "POST", "/me/heartbeat", `{"idle": false}`, 200)
	seenAs("ONLINE")
}
