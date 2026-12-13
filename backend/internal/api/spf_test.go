package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// testTopology is a triangle of routers 10, 20, 30 plus an isolated router 40.
// IDs are deliberately not 1..n, so the tests check the index <-> ID translation.
const testTopology = `{
	"version": 1,
	"referenceBandwidthKbps": 100000,
	"routers": [
		{"id": 10, "name": "R10", "x": 0, "y": 0},
		{"id": 20, "name": "R20", "x": 0, "y": 0},
		{"id": 30, "name": "R30", "x": 0, "y": 0},
		{"id": 40, "name": "R40", "x": 0, "y": 0}
	],
	"links": [
		{"id": 100, "a": 10, "b": 20, "bandwidthKbps": 1000, "delayUs": 0, "cost": 1},
		{"id": 200, "a": 10, "b": 30, "bandwidthKbps": 1000, "delayUs": 0, "cost": 4},
		{"id": 300, "a": 20, "b": 30, "bandwidthKbps": 1000, "delayUs": 0, "cost": 2}
	]
}`

func postSPF(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/spf", strings.NewReader(body))
	newTestHandler().ServeHTTP(rec, req)
	return rec
}

// assertJSONEqual compares two JSON documents ignoring formatting and key order.
func assertJSONEqual(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("invalid JSON in response: %v\n%s", err, got)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("JSON differs:\n got  %s\n want %s", got, want)
	}
}

func TestSPF(t *testing.T) {
	rec := postSPF(t, fmt.Sprintf(`{"topology": %s, "source": 10}`, testTopology))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	assertJSONEqual(t, rec.Body.String(), `{
		"source": 10,
		"routers": [
			{"id": 10, "distance": 0,    "parent": null, "parentLink": null},
			{"id": 20, "distance": 1,    "parent": 10,   "parentLink": 100},
			{"id": 30, "distance": 3,    "parent": 20,   "parentLink": 300},
			{"id": 40, "distance": null, "parent": null, "parentLink": null}
		],
		"order": [10, 20, 30],
		"routes": [
			{"destination": 20, "nextHop": 20, "link": 100, "cost": 1},
			{"destination": 30, "nextHop": 20, "link": 100, "cost": 3}
		]
	}`)
}

func TestSPFWithTrace(t *testing.T) {
	rec := postSPF(t, fmt.Sprintf(`{"topology": %s, "source": 10, "trace": true}`, testTopology))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	var resp struct {
		Steps []json.RawMessage `json:"steps"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Steps) != 11 {
		t.Fatalf("got %d steps, want 11", len(resp.Steps))
	}

	// Same sequence as spf.TestTraceStepsTriangle, translated to IDs.
	want := map[int]string{
		0: `{"kind": "start", "router": 10, "neighbor": null, "link": null, "distance": 0,
			"previousDistance": null, "previousParent": null, "queue": [{"router": 10, "distance": 0}]}`,
		1: `{"kind": "select", "router": 10, "neighbor": null, "link": null, "distance": 0,
			"previousDistance": null, "previousParent": null, "queue": []}`,
		2: `{"kind": "discover", "router": 10, "neighbor": 20, "link": 100, "distance": 1,
			"previousDistance": null, "previousParent": null, "queue": [{"router": 20, "distance": 1}]}`,
		6: `{"kind": "decrease", "router": 20, "neighbor": 30, "link": 300, "distance": 3,
			"previousDistance": 4, "previousParent": 10, "queue": [{"router": 30, "distance": 3}]}`,
		10: `{"kind": "done", "router": null, "neighbor": null, "link": null, "distance": null,
			"previousDistance": null, "previousParent": null, "queue": []}`,
	}
	for i, w := range want {
		t.Run(fmt.Sprintf("step %d", i), func(t *testing.T) {
			assertJSONEqual(t, string(resp.Steps[i]), w)
		})
	}
}

func TestSPFWithoutTraceOmitsSteps(t *testing.T) {
	rec := postSPF(t, fmt.Sprintf(`{"topology": %s, "source": 10}`, testTopology))
	if strings.Contains(rec.Body.String(), `"steps"`) {
		t.Errorf("response without trace must not contain steps: %s", rec.Body)
	}
}

func TestSPFErrors(t *testing.T) {
	invalidTopology := strings.Replace(testTopology, `"b": 20`, `"b": 99`, 1)
	bigTopology := func(n int) string {
		var routers []string
		for id := 1; id <= n; id++ {
			routers = append(routers, fmt.Sprintf(`{"id": %d, "name": "", "x": 0, "y": 0}`, id))
		}
		return fmt.Sprintf(`{"version": 1, "referenceBandwidthKbps": 100000, "routers": [%s], "links": []}`,
			strings.Join(routers, ","))
	}

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantError  string
	}{
		{"malformed JSON", `{"topology": `, http.StatusBadRequest, "decode request"},
		{"unknown request field", `{"topology": {}, "sauce": 1}`, http.StatusBadRequest, "unknown field"},
		{"missing topology", `{"source": 1}`, http.StatusBadRequest, "missing topology"},
		{"malformed topology", `{"topology": {"routerz": []}, "source": 1}`, http.StatusBadRequest, "unknown field"},
		{"invalid topology", fmt.Sprintf(`{"topology": %s, "source": 10}`, invalidTopology),
			http.StatusUnprocessableEntity, "invalid topology"},
		{"unknown source", fmt.Sprintf(`{"topology": %s, "source": 77}`, testTopology),
			http.StatusUnprocessableEntity, "source router 77 does not exist"},
		{"trace too large", fmt.Sprintf(`{"topology": %s, "source": 1, "trace": true}`, bigTopology(maxTraceRouters+1)),
			http.StatusUnprocessableEntity, "trace is limited"},
		{"body too large", `{"topology": "` + strings.Repeat("x", maxBodyBytes) + `"}`,
			http.StatusRequestEntityTooLarge, "larger than"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postSPF(t, tt.body)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var resp errorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("error response is not JSON: %v\n%s", err, rec.Body)
			}
			if !strings.Contains(resp.Error, tt.wantError) {
				t.Errorf("error = %q, want it to contain %q", resp.Error, tt.wantError)
			}
		})
	}
}

func TestSPFInvalidTopologyReturnsIssues(t *testing.T) {
	invalid := strings.Replace(testTopology, `"b": 20`, `"b": 99`, 1)
	rec := postSPF(t, fmt.Sprintf(`{"topology": %s, "source": 10}`, invalid))

	assertJSONEqual(t, rec.Body.String(), `{
		"error": "invalid topology",
		"issues": [{"linkId": 100, "message": "endpoint router 99 does not exist"}]
	}`)
}

func TestSPFTraceAllowedAtLimit(t *testing.T) {
	var routers []string
	for id := 1; id <= maxTraceRouters; id++ {
		routers = append(routers, fmt.Sprintf(`{"id": %d, "name": "", "x": 0, "y": 0}`, id))
	}
	topo := fmt.Sprintf(`{"version": 1, "referenceBandwidthKbps": 100000, "routers": [%s], "links": []}`,
		strings.Join(routers, ","))
	if rec := postSPF(t, fmt.Sprintf(`{"topology": %s, "source": 1, "trace": true}`, topo)); rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 for exactly %d routers: %s", rec.Code, maxTraceRouters, rec.Body)
	}
}
