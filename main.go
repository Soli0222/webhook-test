// Webhook Test logs incoming webhook requests.
package main

import (
	"errors"
	"io"
	"log"
	"net/http"
	"time"
)

const maxBodyBytes = 1 << 20

var version = "1.1.2"

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	defer func() { _ = body.Close() }()
	n, err := io.Copy(io.Discard, body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Failed to read request body", http.StatusInternalServerError)
		}
		return
	}

	// Webhook senders can put secrets in custom headers and arbitrary body formats.
	headers := make(map[string]string, len(r.Header))
	for key := range r.Header {
		headers[key] = "[REDACTED]"
	}
	log.Printf("Received webhook: headers=%q body_bytes=%d", headers, n)
	w.WriteHeader(http.StatusOK)
}

func healthzHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Webhook Test Server is healthy\nVersion: " + version))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", webhookHandler)
	mux.HandleFunc("/healthz", healthzHandler)
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}

	log.Printf("Starting server version %s...", version)
	log.Println("Server is listening on port 8080...")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("ListenAndServe:", err)
	}
}
