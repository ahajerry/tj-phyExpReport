package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9SensorsBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"overload", func(p *domain.Payload) { p.Data["bridge_mass_g"][0] = "1001" }},
		{"zero resistance", func(p *domain.Payload) { p.Data["ntc_output"][0] = "0" }},
		{"LM35 invalid zero", func(p *domain.Payload) { p.Data["lm35_temperature_c"][0] = "0" }},
		{"invalid selector", func(p *domain.Payload) { p.Data["ptc_fit"][0] = "2" }},
		{"insufficient selected", func(p *domain.Payload) {
			for i := range p.Data["ntc_fit"] {
				p.Data["ntc_fit"][i] = "0"
			}
		}},
		{"zero gain", func(p *domain.Payload) { p.Parameters["pile_gain"] = "0" }},
		{"duplicate temperature", func(p *domain.Payload) { p.Data["rtd_temperature_c"][0] = p.Data["rtd_temperature_c"][1] }},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "sensor-characteristics")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid sensor input")
			}
		})
	}
}
func TestChapter9SensorsConversions(t *testing.T) {
	p := chapterPayload(t, "sensor-characteristics")
	base, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	p.Parameters["couple_gain"] = "200"
	p.Parameters["single_fullscale_v"] = "2"
	for i, v := range p.Data["couple_output"] {
		p.Data["couple_output"][i] = scalar(number(v).Mul(n(2)))
	}
	f, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if f["sensor_couple_slope"] != base["sensor_couple_slope"] {
		t.Fatal("gain was not undone")
	}
	if dec(f["sensor_single_hysteresis_pct"]).Sub(dec(base["sensor_single_hysteresis_pct"]).Div(n(2))).Abs().GreaterThan(dec("1e-9")) {
		t.Fatal("full scale normalization")
	}
	// Corrupt an explicitly unselected PTC point. The full raw curve changes,
	// but the chosen material-constant fit must not silently include it.
	p.Data["ptc_output"][0] = "100000"
	changed, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if changed["sensor_ptc_slope"] != base["sensor_ptc_slope"] {
		t.Fatal("unselected point entered fit")
	}
}
