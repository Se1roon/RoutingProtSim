package topology

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

const goldenFile = "testdata/triangle.json"

func TestDecodeFile(t *testing.T) {
	f, err := os.Open(goldenFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	got, err := Decode(f)
	if err != nil {
		t.Fatalf("Decode() error: %v", err)
	}
	if want := triangle(); !reflect.DeepEqual(got, want) {
		t.Errorf("Decode() =\n%+v\nwant\n%+v", got, want)
	}
}

// TestEncodeMatchesGoldenFile guards the file format: a change in field names or layout
// breaks this test and has to be made deliberately (together with a FormatVersion bump if
// old files can no longer be read).
func TestEncodeMatchesGoldenFile(t *testing.T) {
	want, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Encode(&buf, triangle()); err != nil {
		t.Fatalf("Encode() error: %v", err)
	}
	if got := buf.String(); got != string(want) {
		t.Errorf("Encode() output differs from %s:\n%s", goldenFile, got)
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	topo := triangle()
	topo.Routers[1].X = 12.75 // fractional positions must survive
	topo.Name = "zażółć – unicode name"

	var buf bytes.Buffer
	if err := Encode(&buf, topo); err != nil {
		t.Fatalf("Encode() error: %v", err)
	}
	got, err := Decode(&buf)
	if err != nil {
		t.Fatalf("Decode() error: %v", err)
	}
	if !reflect.DeepEqual(got, topo) {
		t.Errorf("round trip changed the topology:\ngot  %+v\nwant %+v", got, topo)
	}
}

func TestEncodeEmptyTopologyUsesEmptyArrays(t *testing.T) {
	var buf bytes.Buffer
	if err := Encode(&buf, New("empty")); err != nil {
		t.Fatalf("Encode() error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, `"routers": []`) || !strings.Contains(out, `"links": []`) {
		t.Errorf("empty lists must encode as [], got:\n%s", out)
	}
}

func TestDecodeNormalizesMissingArrays(t *testing.T) {
	got, err := Decode(strings.NewReader(`{"version": 1, "referenceBandwidthKbps": 100000, "links": null}`))
	if err != nil {
		t.Fatalf("Decode() error: %v", err)
	}
	if got.Routers == nil || got.Links == nil {
		t.Errorf("missing/null arrays must decode as empty slices, got %+v", got)
	}
}

func TestDecodeRejectsMalformedInput(t *testing.T) {
	tests := map[string]string{
		"empty input":       ``,
		"syntax error":      `{"version": 1,`,
		"unknown field":     `{"version": 1, "referenceBandwidthKbps": 100000, "routerz": []}`,
		"wrong type":        `{"version": "1", "referenceBandwidthKbps": 100000}`,
		"fractional ID":     `{"version": 1, "referenceBandwidthKbps": 100000, "routers": [{"id": 1.5}]}`,
		"trailing data":     `{"version": 1, "referenceBandwidthKbps": 100000} {}`,
		"top-level array":   `[]`,
		"unknown link prop": `{"version": 1, "referenceBandwidthKbps": 100000, "links": [{"id": 1, "speed": 10}]}`,
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			topo, err := Decode(strings.NewReader(input))
			if err == nil {
				t.Fatalf("Decode() = %+v, want error", topo)
			}
			var verr *ValidationError
			if errors.As(err, &verr) {
				t.Errorf("malformed JSON must not be reported as a validation error: %v", err)
			}
		})
	}
}

func TestDecodeReturnsValidationError(t *testing.T) {
	input := `{
		"version": 1,
		"referenceBandwidthKbps": 100000,
		"routers": [{"id": 1, "name": "R1", "x": 0, "y": 0}],
		"links": [{"id": 1, "a": 1, "b": 2, "bandwidthKbps": 1000, "delayUs": 0, "cost": 0}]
	}`
	_, err := Decode(strings.NewReader(input))

	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("Decode() error = %v, want *ValidationError", err)
	}
	if len(verr.Issues) != 1 || verr.Issues[0].LinkID != 1 {
		t.Errorf("issues = %+v, want one issue for link 1 (missing router 2)", verr.Issues)
	}
}
