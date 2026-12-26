package main

import (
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
