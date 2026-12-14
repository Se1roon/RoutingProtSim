package api

import (
	"net/http"

	"routingprotsim/internal/topogen"
)

// handleGenerate generates a topology from a topogen.Spec. Fields omitted in the request keep
// their values from topogen.DefaultSpec. The response is the topology in the file format.
func handleGenerate(w http.ResponseWriter, r *http.Request) {
	spec := topogen.DefaultSpec()
	if err := decodeBody(w, r, &spec); err != nil {
		writeRequestError(w, err)
		return
	}
	topo, err := topogen.Generate(spec)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "%v", err)
		return
	}
	writeJSON(w, http.StatusOK, topo)
}
