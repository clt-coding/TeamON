package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewJSONHandler(&buf, nil)), &buf
}

func TestLogger(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		wantStatus int
	}{
		{
			name:       "explicit status",
			handler:    func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) },
			wantStatus: http.StatusTeapot,
		},
		{
			name:       "implicit 200 on write",
			handler:    func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("hi")) },
			wantStatus: http.StatusOK,
		},
		{
			name:       "no write at all",
			handler:    func(http.ResponseWriter, *http.Request) {},
			wantStatus: http.StatusOK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, buf := newTestLogger()
			rec := httptest.NewRecorder()

			Logger(log)(tt.handler).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/some/path?q=1", nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("response status = %d, want %d", rec.Code, tt.wantStatus)
			}

			var entry map[string]any
			if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
				t.Fatalf("log output is not one JSON line: %q (%v)", buf.String(), err)
			}
			if entry["msg"] != "request" || entry["level"] != "INFO" {
				t.Errorf("msg/level = %v/%v, want request/INFO", entry["msg"], entry["level"])
			}
			if entry["method"] != http.MethodPost {
				t.Errorf("method = %v, want POST", entry["method"])
			}
			if entry["path"] != "/some/path" {
				t.Errorf("path = %v, want /some/path (without query)", entry["path"])
			}
			if got := int(entry["status"].(float64)); got != tt.wantStatus {
				t.Errorf("logged status = %d, want %d", got, tt.wantStatus)
			}
			if _, ok := entry["duration"]; !ok {
				t.Error("duration not logged")
			}
		})
	}
}

func TestLoggerPassesBodyThrough(t *testing.T) {
	log, _ := newTestLogger()
	rec := httptest.NewRecorder()
	h := Logger(log)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Test", "yes")
		_, _ = w.Write([]byte("body"))
	}))

	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Body.String() != "body" || rec.Header().Get("X-Test") != "yes" {
		t.Errorf("got body %q, header %q", rec.Body.String(), rec.Header().Get("X-Test"))
	}
}

func TestLoggerKeepsResponseController(t *testing.T) {
	log, _ := newTestLogger()
	var deadlineErr error
	srv := httptest.NewServer(Logger(log)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		deadlineErr = http.NewResponseController(w).SetReadDeadline(time.Now().Add(time.Minute))
	})))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if deadlineErr != nil {
		t.Errorf("SetReadDeadline() through the logger: %v", deadlineErr)
	}
}
