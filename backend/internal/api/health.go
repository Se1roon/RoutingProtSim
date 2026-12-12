package api

import "net/http"

// healthResponse is returned by GET /api/health.
type healthResponse struct {
	Status string `json:"status"`
}

// handleHealth reports that the server is up. The frontend uses it to check the backend connection.
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}
