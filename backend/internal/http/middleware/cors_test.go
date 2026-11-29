package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const frontend = "http://localhost:5173"

func corsRequest(method, origin string, preflight bool) *httptest.ResponseRecorder {
	reached := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		w.WriteHeader(http.StatusTeapot)
	})
	r := httptest.NewRequest(method, "/api/v1/auth/email/start", nil)
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	if preflight {
		r.Header.Set("Access-Control-Request-Method", http.MethodPost)
		r.Header.Set("Access-Control-Request-Headers", "content-type,authorization")
	}
	w := httptest.NewRecorder()
	CORS([]string{frontend, "https://teamon.example"})(next).ServeHTTP(w, r)
	if reached {
		w.Header().Set("X-Reached-Handler", "yes")
	}
	return w
}

func TestCORSPreflightAllowedOrigin(t *testing.T) {
	w := corsRequest(http.MethodOptions, frontend, true)

	if w.Code != http.StatusNoContent || w.Header().Get("X-Reached-Handler") != "" {
		t.Fatalf("status = %d, reached handler = %q; want 204 answered by the middleware", w.Code, w.Header().Get("X-Reached-Handler"))
	}
	want := map[string]string{
		"Access-Control-Allow-Origin":      frontend,
		"Access-Control-Allow-Credentials": "true",
		"Access-Control-Allow-Headers":     "Authorization, Content-Type",
		"Access-Control-Max-Age":           "600",
	}
	for k, v := range want {
		if got := w.Header().Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
	if methods := w.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(methods, "POST") || !strings.Contains(methods, "DELETE") {
		t.Errorf("Allow-Methods = %q", methods)
	}
	vary := strings.Join(w.Header().Values("Vary"), ",")
	for _, v := range []string{"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"} {
		if !strings.Contains(vary, v) {
			t.Errorf("Vary = %q, missing %s", vary, v)
		}
	}
}

func TestCORSPreflightDisallowedOrigin(t *testing.T) {
	w := corsRequest(http.MethodOptions, "https://evil.example", true)

	if w.Code != http.StatusNoContent || w.Header().Get("X-Reached-Handler") != "" {
		t.Fatalf("status = %d; want 204 without reaching the handler", w.Code)
	}
	for _, k := range []string{"Access-Control-Allow-Origin", "Access-Control-Allow-Credentials", "Access-Control-Allow-Methods"} {
		if got := w.Header().Get(k); got != "" {
			t.Errorf("%s = %q for a disallowed origin, want none (the browser must block it)", k, got)
		}
	}
}

func TestCORSActualRequest(t *testing.T) {
	tests := []struct {
		name, origin, wantAllow string
	}{
		{"allowed origin", "https://teamon.example", "https://teamon.example"},
		{"disallowed origin", "https://evil.example", ""},
		{"no Origin (curl, same-origin)", "", ""},
		{"origin match is exact", "https://teamon.example:8443", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := corsRequest(http.MethodPost, tt.origin, false)

			if w.Code != http.StatusTeapot {
				t.Fatalf("status = %d; the request must always reach the handler", w.Code)
			}
			if got := w.Header().Get("Access-Control-Allow-Origin"); got != tt.wantAllow {
				t.Errorf("Allow-Origin = %q, want %q", got, tt.wantAllow)
			}
			if w.Header().Get("Access-Control-Allow-Methods") != "" {
				t.Error("Allow-Methods belongs only in preflight responses")
			}
			hasVary := strings.Contains(strings.Join(w.Header().Values("Vary"), ","), "Origin")
			if hasVary != (tt.origin != "") {
				t.Errorf("Vary: Origin present = %v, want %v", hasVary, tt.origin != "")
			}
		})
	}
}

func TestCORSPlainOptionsIsNotPreflight(t *testing.T) {
	// OPTIONS without Access-Control-Request-Method is a normal request.
	w := corsRequest(http.MethodOptions, frontend, false)
	if w.Header().Get("X-Reached-Handler") != "yes" {
		t.Error("a plain OPTIONS request should reach the router")
	}
}

func TestCORSNoOrigins(t *testing.T) {
	r := httptest.NewRequest(http.MethodOptions, "/", nil)
	r.Header.Set("Origin", frontend)
	r.Header.Set("Access-Control-Request-Method", http.MethodGet)
	w := httptest.NewRecorder()
	CORS(nil)(http.NotFoundHandler()).ServeHTTP(w, r)

	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("with no allowed origins nothing should be allowed")
	}
}
