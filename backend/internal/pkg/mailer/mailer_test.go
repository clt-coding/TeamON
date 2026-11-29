package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var msg = Message{To: "nyxie@example.com", Subject: "Code", Text: "123456", HTML: "<p>123456</p>"}

func TestResendSend(t *testing.T) {
	var got resendRequest
	var auth, contentType, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, contentType, path = r.Header.Get("Authorization"), r.Header.Get("Content-Type"), r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"email-1"}`))
	}))
	defer srv.Close()

	r := NewResend("re_key", "TeamON <noreply@example.com>")
	r.baseURL = srv.URL

	if err := r.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if auth != "Bearer re_key" || contentType != "application/json" || path != "/emails" {
		t.Errorf("request: auth=%q type=%q path=%q", auth, contentType, path)
	}
	want := resendRequest{From: "TeamON <noreply@example.com>", To: []string{msg.To}, Subject: msg.Subject, Text: msg.Text, HTML: msg.HTML}
	if got.From != want.From || len(got.To) != 1 || got.To[0] != want.To[0] || got.Subject != want.Subject || got.Text != want.Text || got.HTML != want.HTML {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestResendErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"message":"domain not verified"}`))
	}))
	defer srv.Close()

	r := NewResend("re_key", "a@b.c")
	r.baseURL = srv.URL

	err := r.Send(context.Background(), msg)
	if err == nil || !strings.Contains(err.Error(), "422") || !strings.Contains(err.Error(), "domain not verified") {
		t.Errorf("Send() error = %v, want status and message", err)
	}
}

func TestResendRequestErrors(t *testing.T) {
	r := NewResend("re_key", "a@b.c")

	r.baseURL = "://bad-url"
	if err := r.Send(context.Background(), msg); err == nil || !strings.Contains(err.Error(), "build request") {
		t.Errorf("Send() with a bad URL: error = %v", err)
	}

	r.baseURL = "http://127.0.0.1:1" // nothing listens there
	if err := r.Send(context.Background(), msg); err == nil {
		t.Error("Send() to an unreachable server: want error")
	}
}

func TestLogSender(t *testing.T) {
	var buf bytes.Buffer
	l := NewLog(slog.New(slog.NewTextHandler(&buf, nil)))

	if err := l.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{"nyxie@example.com", "123456", "NOT sent"} {
		if !strings.Contains(out, want) {
			t.Errorf("log %q should contain %q", out, want)
		}
	}
}
