package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9ThermoelectricBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"zero delta", func(p *domain.Payload) { p.Data["base_n_hot_c"][0] = p.Data["base_n_cold_c"][0] }},
		{"zero reference", func(p *domain.Payload) { p.Data["vary_p_reference"][0] = "0" }},
		{"reversed intermediate temperature", func(p *domain.Payload) { p.Data["law_temperature_t1_c"][0] = "65" }},
		{"heater voltage", func(p *domain.Payload) { p.Data["open_heater_v"][0] = "31" }},
		{"zero load current", func(p *domain.Payload) { p.Data["load_current_a"][0] = "0" }},
		{"negative input", func(p *domain.Payload) { p.Data["load_input_w"][0] = "-1" }},
		{"output above input", func(p *domain.Payload) { p.Data["load_input_w"][0] = "0.001" }},
		{"no negative slope", func(p *domain.Payload) {
			for i := range p.Data["load_voltage_v"] {
				p.Data["load_voltage_v"][i] = "3"
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "thermoelectric-effect")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
}
func TestChapter9ThermoelectricInvariants(t *testing.T) {
	p := chapterPayload(t, "thermoelectric-effect")
	base, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	// Reversing the electrode polarity changes the signed coefficient and the
	// reference together; it must not invent a different relative discrepancy.
	for _, key := range []string{"base_constantan_voltage_uv", "base_constantan_reference"} {
		for i, v := range p.Data[key] {
			p.Data[key][i] = scalar(number(v).Neg())
		}
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["base_constantan_coefficient_01"] != "34.9" || f["te_base_constantan_slope"] != "35" {
		t.Fatal("polarity sign lost")
	}
	// Changing the heater input changes the system electric-input ratio, not
	// the intrinsic U-I slope. This is why the former is not called PL/QH.
	for i := range p.Data["load_input_w"] {
		p.Data["load_input_w"][i] = "120"
	}
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["te_internal_r_ohm"] != base["te_internal_r_ohm"] || dec(f["load_electrical_ratio_percent_01"]).Mul(n(2)).Sub(dec(base["load_electrical_ratio_percent_01"])).Abs().GreaterThan(dec("0.00001")) {
		t.Fatal("input power / internal resistance conflated")
	}
}
