package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9WirelessBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["scan_phase_rad"][0] = "90" },
		func(p *domain.Payload) { p.Data["scan_monitor_v"][0] = "0" },
		func(p *domain.Payload) { p.Data["marker_frequency_mhz"][0] = "4" },
		func(p *domain.Payload) { p.Data["scan_frequency_mhz"][2] = "2.5" },
	} {
		p := chapterPayload(t, "wireless-power")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid WPT data")
		}
	}
}
func TestChapter9WirelessNormalizationAndPhase(t *testing.T) {
	p := chapterPayload(t, "wireless-power")
	base, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"scan_input_v", "scan_sense_mv", "scan_load_v", "scan_monitor_v"} {
		for i, v := range p.Data[key] {
			p.Data[key][i] = domain.Scalar(dec(string(v)).Mul(n(2)).String())
		}
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"wpt_scan_normalized_mw_01", "wpt_scan_efficiency_pct_01"} {
		if f[key] != base[key] {
			t.Fatal("source amplitude scaling changed normalized output/efficiency")
		}
	}
	p.Data["scan_phase_rad"][0] = "3"
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f["wpt_scan_efficiency_pct_01"]; ok {
		t.Fatal("nonpositive input got valid efficiency")
	}
}
