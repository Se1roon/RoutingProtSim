package topology

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Decode reads a topology in JSON format from r and validates it.
//
// Decoding is strict: unknown fields and data after the topology object are rejected, so typos
// in hand-written files are reported instead of being silently ignored. If the JSON is well formed
// but the topology is invalid, the returned error is a *ValidationError.
func Decode(r io.Reader) (*Topology, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()

	var t Topology
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("decode topology: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("decode topology: unexpected data after the topology object")
	}

	// Missing or null arrays mean "no routers / no links".
	if t.Routers == nil {
		t.Routers = []Router{}
	}
	if t.Links == nil {
		t.Links = []Link{}
	}

	if err := t.Validate(); err != nil {
		return nil, err
	}
	return &t, nil
}

// Encode writes t to w as indented JSON followed by a newline.
// The topology is not validated, so a network under construction can be saved too.
func Encode(w io.Writer, t *Topology) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return fmt.Errorf("encode topology: %w", err)
	}
	data = append(data, '\n')
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("encode topology: %w", err)
	}
	return nil
}
