package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthz(t *testing.T) {
	w := httptest.NewRecorder()
	healthzHandler(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if got, want := w.Body.String(), "Webhook Test Server is healthy\nVersion: "+version; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestWebhookBodyLimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{"at the limit", strings.Repeat("a", 1<<20), http.StatusOK},
		{"over the limit", strings.Repeat("a", (1<<20)+1), http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			req.ContentLength = -1
			w := httptest.NewRecorder()
			webhookHandler(w, req)
			if w.Code != tc.want {
				t.Errorf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestWebhookLogsOnlyMetadata(t *testing.T) {
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("synthetic body marker"))
	headers := []string{"Authorization", "Cookie", "Set-Cookie", "X-Api-Key", "X-Webhook-Secret", "Proxy-Authorization", "X-Custom-Token"}
	for _, key := range headers {
		req.Header.Add(key, "synthetic header marker")
		req.Header.Add(key, "second synthetic marker")
	}
	w := httptest.NewRecorder()
	webhookHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	got := logs.String()
	for _, key := range headers {
		if !strings.Contains(got, `"`+key+`":"[REDACTED]"`) {
			t.Errorf("missing redacted header %q", key)
		}
	}
	if !strings.Contains(got, "body_bytes=21") {
		t.Error("missing body length")
	}
	if strings.Contains(got, "synthetic") {
		t.Error("log includes header or body content")
	}
}

func TestWebhook(t *testing.T) {
	t.Run("accepts POST", func(t *testing.T) {
		w := httptest.NewRecorder()
		webhookHandler(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"event":"test"}`)))

		if w.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
		}
	})

	t.Run("rejects GET", func(t *testing.T) {
		w := httptest.NewRecorder()
		webhookHandler(w, httptest.NewRequest(http.MethodGet, "/", nil))

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("status = %d, want %d", w.Code, http.StatusMethodNotAllowed)
		}
	})
}
