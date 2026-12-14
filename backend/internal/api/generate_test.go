package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"routingprotsim/internal/topogen"
	"routingprotsim/internal/topology"
)

func postGenerate(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/topology/generate", strings.NewReader(body))
	newTestHandler().ServeHTTP(rec, req)
	return rec
}

// generate posts the request, expects 200 and decodes the topology strictly.
func generate(t *testing.T, body string) *topology.Topology {
	t.Helper()
	rec := postGenerate(t, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	topo, err := topology.Decode(rec.Body)
	if err != nil {
		t.Fatalf("response is not a valid topology: %v", err)
	}
	return topo
}

func TestGenerateRing(t *testing.T) {
	topo := generate(t, `{"kind": "ring", "routers": 5, "seed": 1}`)

	if len(topo.Routers) != 5 || len(topo.Links) != 5 {
		t.Errorf("got %d routers and %d links, want 5 and 5", len(topo.Routers), len(topo.Links))
	}
	defaults := topogen.DefaultOptions()
	if topo.ReferenceBandwidthKbps != defaults.ReferenceBandwidthKbps {
		t.Errorf("reference bandwidth = %d, want default %d", topo.ReferenceBandwidthKbps, defaults.ReferenceBandwidthKbps)
	}
	for _, l := range topo.Links {
		if !slices.Contains(defaults.Links.BandwidthsKbps, l.BandwidthKbps) {
			t.Errorf("link %d: bandwidth %d is not one of the defaults", l.ID, l.BandwidthKbps)
		}
	}
}

func TestGenerateUsesDefaultKindParameters(t *testing.T) {
	random := generate(t, `{"kind": "random", "routers": 20}`)
	if want := 30; len(random.Links) != want { // default average degree 3: 3*20/2
		t.Errorf("random: %d links, want %d", len(random.Links), want)
	}
	ba := generate(t, `{"kind": "barabasi-albert", "routers": 20}`)
	if want := 3 + 17*2; len(ba.Links) != want { // default m = 2
		t.Errorf("barabasi-albert: %d links, want %d", len(ba.Links), want)
	}
}

func TestGenerateOverridesOptions(t *testing.T) {
	topo := generate(t, `{
		"kind": "grid", "routers": 9,
		"referenceBandwidthKbps": 1000000,
		"links": {"minDelayUs": 7, "maxDelayUs": 7}
	}`)

	if topo.ReferenceBandwidthKbps != 1_000_000 {
		t.Errorf("reference bandwidth = %d, want 1000000", topo.ReferenceBandwidthKbps)
	}
	defaults := topogen.DefaultOptions().Links.BandwidthsKbps
	for _, l := range topo.Links {
		if l.DelayUs != 7 {
			t.Errorf("link %d: delay %d, want 7", l.ID, l.DelayUs)
		}
		// Bandwidths were not given, so the defaults must be kept.
		if !slices.Contains(defaults, l.BandwidthKbps) {
			t.Errorf("link %d: bandwidth %d is not one of the defaults", l.ID, l.BandwidthKbps)
		}
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	const req = `{"kind": "barabasi-albert", "routers": 50, "m": 2, "seed": 123}`
	a, b := postGenerate(t, req), postGenerate(t, req)
	if !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
		t.Error("the same request produced different topologies")
	}
	c := postGenerate(t, strings.Replace(req, "123", "124", 1))
	if bytes.Equal(a.Body.Bytes(), c.Body.Bytes()) {
		t.Error("different seeds produced the same topology")
	}
}

func TestGenerateErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantError  string
	}{
		{"malformed JSON", `{"kind": `, http.StatusBadRequest, "decode request"},
		{"unknown field", `{"kind": "ring", "routers": 5, "nodes": 5}`, http.StatusBadRequest, "unknown field"},
		{"unknown kind", `{"kind": "star", "routers": 5}`, http.StatusUnprocessableEntity, "unknown topology kind"},
		{"too many routers", `{"kind": "ring", "routers": 10001}`, http.StatusUnprocessableEntity, "at most"},
		{"too few routers", `{"kind": "ring", "routers": 2}`, http.StatusUnprocessableEntity, "at least 3"},
		{"invalid options", `{"kind": "ring", "routers": 5, "links": {"bandwidthsKbps": []}}`,
			http.StatusUnprocessableEntity, "invalid options"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postGenerate(t, tt.body)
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

func TestGenerateThenSPF(t *testing.T) {
	// A generated topology can be sent straight to /api/spf.
	rec := postGenerate(t, `{"kind": "hierarchical", "routers": 30}`)
	spfRec := postSPF(t, `{"topology": `+rec.Body.String()+`, "source": 1}`)
	if spfRec.Code != http.StatusOK {
		t.Fatalf("spf status = %d: %s", spfRec.Code, spfRec.Body)
	}
	var resp spfResponse
	if err := json.Unmarshal(spfRec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Routes) != 29 {
		t.Errorf("%d routes, want 29 (the network is connected)", len(resp.Routes))
	}
}
