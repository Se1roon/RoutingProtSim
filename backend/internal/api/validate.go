package api

import (
	"encoding/json"
	"net/http"

	"routingprotsim/internal/topology"
)

// validateResponse is returned by POST /api/topology/validate for a valid topology.
type validateResponse struct {
	Valid     bool `json:"valid"`
	Connected bool `json:"connected"`
}

// handleValidate checks a topology sent as the request body. A valid topology gives 200 with
// connectivity information, an invalid one 422 with the list of issues.
func handleValidate(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if err := decodeBody(w, r, &raw); err != nil {
		writeRequestError(w, err)
		return
	}
	topo, err := decodeTopology(raw)
	if err != nil {
		writeRequestError(w, err)
		return
	}
	g, err := topology.NewGraph(topo)
	if err != nil {
		writeRequestError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, validateResponse{Valid: true, Connected: g.IsConnected()})
}
