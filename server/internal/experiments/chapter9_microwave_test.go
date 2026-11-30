package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9MicrowaveBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["michelson_min_mm"] = p.Data["michelson_min_mm"][:5] },
		func(p *domain.Payload) { p.Data["michelson_max_mm"][2] = "1" },
		func(p *domain.Payload) { p.Parameters["slit_left_min_deg"] = "60" },
		func(p *domain.Payload) { p.Data["polar_angle_deg"][2] = "0" },
		func(p *domain.Payload) { p.Data["bragg_peak_order"][0] = "1.5" },
		func(p *domain.Payload) { p.Data["bragg_peak_normal_deg"][0] = "80" },
		func(p *domain.Payload) { p.Data["bragg_peak_plane"][0] = "2" },
	} {
		p := chapterPayload(t, "microwave-spectrometer")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid microwave input")
		}
	}
}
func TestChapter9MicrowaveMetrology(t *testing.T) {
	p := chapterPayload(t, "microwave-spectrometer")
	base, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	// Position zero and traversal direction do not change same-kind wavelength.
	for i, v := range p.Data["michelson_min_mm"] {
		p.Data["michelson_min_mm"][i] = domain.Scalar(dec(string(v)).Neg().Add(n(1000)).String())
	}
	// Adding a measured background changes raw current, not the net Malus fit.
	p.Parameters["polar_dark_ua"] = "12"
	for i, v := range p.Data["polar_current_ua"] {
		p.Data["polar_current_ua"][i] = domain.Scalar(dec(string(v)).Add(n(10)).String())
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"mw_michelson_min_mean_mm", "mw_polar_slope", "mw_polar_intercept"} {
		if f[k] != base[k] {
			t.Fatal("reference/offset invariance", k)
		}
	}
	// For a fixed normal angle, the (110) plane spacing must be a/sqrt(2).
	for i := range p.Data["bragg_plane"] {
		p.Data["bragg_plane"][i] = "2"
	}
	p.Data["bragg_peak_plane"][0] = "2"
	if _, _, err = Calculate(p); err == nil {
		t.Fatal("missing required (100) scan accepted")
	}
}
