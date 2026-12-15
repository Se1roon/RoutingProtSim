package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func postValidate(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/topology/validate", strings.NewReader(body))
	newTestHandler().ServeHTTP(rec, req)
	return rec
}

func TestValidate(t *testing.T) {
	const connected = `{
		"version": 1,
		"referenceBandwidthKbps": 100000,
		"routers": [{"id": 1, "name": "R1", "x": 0, "y": 0}, {"id": 2, "name": "R2", "x": 0, "y": 0}],
		"links": [{"id": 1, "a": 1, "b": 2, "bandwidthKbps": 1000, "delayUs": 0, "cost": 0}]
	}`

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"connected", connected, http.StatusOK, `{"valid": true, "connected": true}`},
		{"isolated router", testTopology, http.StatusOK, `{"valid": true, "connected": false}`},
		{"invalid topology", strings.Replace(testTopology, `"b": 20`, `"b": 99`, 1), http.StatusUnprocessableEntity,
			`{"error": "invalid topology", "issues": [{"linkId": 100, "message": "endpoint router 99 does not exist"}]}`},
		{"unknown field", `{"version": 1, "referenceBandwidthKbps": 1, "nodes": []}`, http.StatusBadRequest,
			`{"error": "decode topology: json: unknown field \"nodes\""}`},
		{"empty body", ``, http.StatusBadRequest, `{"error": "decode request: EOF"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postValidate(t, tt.body)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body)
			}
			assertJSONEqual(t, rec.Body.String(), tt.wantBody)
		})
	}
}
