// Package api exposes the simulator over HTTP as a JSON API consumed by the frontend.
package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// NewHandler builds the HTTP handler with all API routes registered.
func NewHandler(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("POST /api/spf", handleSPF)
	mux.HandleFunc("POST /api/topology/generate", handleGenerate)
	mux.HandleFunc("POST /api/topology/validate", handleValidate)
	return logRequests(logger, mux)
}

// writeJSON serializes v as the JSON response body with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status line is already sent, so an encoding error can only be ignored here.
	_ = json.NewEncoder(w).Encode(v)
}

// logRequests is a middleware that logs the method, path and status of every request.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status)
	})
}

// statusRecorder wraps http.ResponseWriter to remember the status code written by a handler.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
