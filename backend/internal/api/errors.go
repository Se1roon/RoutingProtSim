package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"routingprotsim/internal/topology"
)

// maxBodyBytes limits the size of request bodies. A topology with 10 000 routers takes
// about 2 MB of JSON.
const maxBodyBytes = 16 << 20

// errorResponse is the body of every error response.
type errorResponse struct {
	Error string `json:"error"`
	// Issues lists the problems of an invalid topology.
	Issues []topology.Issue `json:"issues,omitempty"`
}

func writeError(w http.ResponseWriter, status int, format string, args ...any) {
	writeJSON(w, status, errorResponse{Error: fmt.Sprintf(format, args...)})
}

// writeRequestError maps an error from decoding a request to a response:
// 422 with the list of issues for an invalid topology, 413 for a too large body,
// 400 for any other malformed input.
func writeRequestError(w http.ResponseWriter, err error) {
	var verr *topology.ValidationError
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &verr):
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "invalid topology", Issues: verr.Issues})
	case errors.As(err, &tooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "request body larger than %d bytes", tooLarge.Limit)
	default:
		writeError(w, http.StatusBadRequest, "%v", err)
	}
}

// decodeBody decodes a JSON request body into dst, rejecting unknown fields and trailing data.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("decode request: unexpected data after the request object")
	}
	return nil
}

// decodeTopology decodes and validates a topology embedded in a request.
func decodeTopology(raw json.RawMessage) (*topology.Topology, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, errors.New("missing topology")
	}
	return topology.Decode(bytes.NewReader(raw))
}
