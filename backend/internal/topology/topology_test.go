package topology

import "testing"

func TestCostFromBandwidth(t *testing.T) {
	const (
		kbps = int64(1)
		mbps = 1000 * kbps
		gbps = 1000 * mbps
	)
	tests := []struct {
		name      string
		bandwidth int64
		reference int64
		want      int
	}{
		{"10 Mbps, ref 100 Mbps", 10 * mbps, 100 * mbps, 10},
		{"equal to reference", 100 * mbps, 100 * mbps, 1},
		{"faster than reference is clamped to 1", 10 * gbps, 100 * mbps, MinCost},
		{"T1 1544 kbps truncates", 1544 * kbps, 100 * mbps, 64},
		{"64 kbps", 64 * kbps, 100 * mbps, 1562},
		{"10 Gbps, ref 100 Gbps", 10 * gbps, 100 * gbps, 10},
		{"very slow link is clamped to max", 1 * kbps, 100 * gbps, MaxCost},
		{"zero bandwidth", 0, 100 * mbps, MaxCost},
		{"negative bandwidth", -5, 100 * mbps, MaxCost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CostFromBandwidth(tt.bandwidth, tt.reference); got != tt.want {
				t.Errorf("CostFromBandwidth(%d, %d) = %d, want %d", tt.bandwidth, tt.reference, got, tt.want)
			}
		})
	}
}

func TestEffectiveCost(t *testing.T) {
	auto := Link{BandwidthKbps: 10_000, Cost: AutoCost}
	if got := auto.EffectiveCost(DefaultReferenceBandwidthKbps); got != 10 {
		t.Errorf("auto cost = %d, want 10", got)
	}

	manual := Link{BandwidthKbps: 10_000, Cost: 7}
	if got := manual.EffectiveCost(DefaultReferenceBandwidthKbps); got != 7 {
		t.Errorf("manual cost = %d, want 7 (manual cost must override bandwidth)", got)
	}
}

func TestTopologyLinkCostUsesReferenceBandwidth(t *testing.T) {
	topo := New("test")
	link := Link{BandwidthKbps: 1_000_000} // 1 Gbps, auto cost

	if got := topo.LinkCost(link); got != 1 {
		t.Errorf("with default reference: cost = %d, want 1", got)
	}
	topo.ReferenceBandwidthKbps = 100_000_000 // 100 Gbps
	if got := topo.LinkCost(link); got != 100 {
		t.Errorf("with 100 Gbps reference: cost = %d, want 100", got)
	}
}

func TestNewHasDefaults(t *testing.T) {
	topo := New("lab")
	if topo.Version != FormatVersion {
		t.Errorf("Version = %d, want %d", topo.Version, FormatVersion)
	}
	if topo.ReferenceBandwidthKbps != DefaultReferenceBandwidthKbps {
		t.Errorf("ReferenceBandwidthKbps = %d, want %d", topo.ReferenceBandwidthKbps, DefaultReferenceBandwidthKbps)
	}
	// Empty slices (not nil) so the topology encodes as [] instead of null in JSON.
	if topo.Routers == nil || topo.Links == nil {
		t.Error("Routers and Links must be non-nil empty slices")
	}
}
