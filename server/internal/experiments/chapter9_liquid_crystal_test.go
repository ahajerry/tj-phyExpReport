package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9LiquidBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["eo_voltage_v"][0] = ".1" },
		func(p *domain.Payload) { p.Data["rise_t90_ms"][0] = "-6" },
		func(p *domain.Payload) { p.Parameters["response_high_mv"] = "-10" },
		func(p *domain.Payload) { p.Data["horizontal_angle_deg"][0] = "-80" },
		func(p *domain.Payload) { p.Parameters["response_voltage_v"] = "8" },
	} {
		p := chapterPayload(t, "liquid-crystal")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid LCD input")
		}
	}
}
func TestChapter9LiquidUnresolvedMeasurements(t *testing.T) {
	p := chapterPayload(t, "liquid-crystal")
	for i := range p.Data["horizontal_closed_pct"] {
		p.Data["horizontal_closed_pct"][i] = "0"
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f["lc_horizontal_contrast_points"]; ok {
		t.Fatal("zero denominator plotted as finite contrast")
	}
	for j := 1; j <= 3; j++ {
		key := []string{"eo_transmission_1", "eo_transmission_2", "eo_transmission_3"}[j-1]
		p.Data[key] = []domain.Scalar{"100", "80", "95", "80", "3", "2"}
	}
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f["lc_threshold_v"]; ok {
		t.Fatal("multiple crossings silently selected")
	}
	for _, key := range []string{"eo_transmission_1", "eo_transmission_2", "eo_transmission_3"} {
		p.Data[key] = []domain.Scalar{"100", "99", "98", "97", "96", "95"}
	}
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f["lc_cutoff_v"]; ok {
		t.Fatal("unmeasured cutoff extrapolated")
	}
	// Directly test an upward crossing and an exact but tangential target point.
	for _, ys := range [][]D{{n(80), n(90), n(100)}, {n(100), n(90), n(100)}} {
		out := map[string]string{}
		liquidCrossing(out, "v", []D{zero, one, n(2)}, ys, n(90))
		if _, ok := out["v"]; ok {
			t.Fatal("non-descending crossing treated as threshold")
		}
	}
}
