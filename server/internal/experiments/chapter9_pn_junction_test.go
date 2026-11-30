package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9PNBoundaries(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*domain.Payload)
	}{
		{"zero log current", func(p *domain.Payload) { p.Data["si_current_e7"][0] = "0" }},
		{"out of current range", func(p *domain.Payload) { p.Data["si_current_e7"][0] = "10001" }},
		{"duplicate current", func(p *domain.Payload) { p.Data["si_current_e7"][1] = p.Data["si_current_e7"][0] }},
		{"room temperature limit", func(p *domain.Payload) { p.Parameters["si_temperature_room_c"] = "101" }},
		{"thermal high voltage", func(p *domain.Payload) { p.Data["si_temperature_voltage_v"][0] = "2.1" }},
		{"repeat calibration", func(p *domain.Payload) { p.Data["led_temperature_c"][1] = p.Data["led_temperature_c"][0] }},
		{"high LED temperature", func(p *domain.Payload) { p.Data["led_temperature_c"][0] = "121" }},
		{"duty spacing", func(p *domain.Payload) { p.Data["duty_time_min"][1] = "0.7" }},
		{"unknown inverse model", func(p *domain.Payload) { p.Parameters["led_model"] = "3" }},
		{"out of range inverse", func(p *domain.Payload) { p.Data["light_voltage_v"][0] = "10" }},
		{"zero illuminance", func(p *domain.Payload) { p.Data["light_lux"][0] = "0" }},
		{"heat fraction", func(p *domain.Payload) { p.Parameters["heat_fraction"] = "1.1" }},
		{"negative thermal rise", func(p *domain.Payload) { p.Data["thermal_reference_c"][0] = "100" }},
		{"short optional calibration", func(p *domain.Payload) {
			p.Data["led15_temperature_c"] = []domain.Scalar{"20"}
			p.Data["led15_mv"] = []domain.Scalar{"3000"}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := chapterPayload(t, "pn-junction")
			test.change(&p)
			if _, _, err := Calculate(p); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
}
func TestChapter9PNInvariants(t *testing.T) {
	p := chapterPayload(t, "pn-junction")
	base, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	// A common Si voltage offset changes the inferred saturation intercept,
	// but not the U-lnI slope or the Boltzmann result.
	for _, key := range []string{"si_voltage_room_v", "si_voltage_30_v", "si_voltage_50_v", "si_voltage_80_v"} {
		for i, v := range p.Data[key] {
			p.Data[key][i] = scalar(number(v).Add(dec("0.1")))
		}
	}
	// Doubling lux changes the log intercept, not the relative temperature coefficient.
	for i, v := range p.Data["light_lux"] {
		p.Data["light_lux"][i] = scalar(number(v).Mul(n(2)))
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"pn_boltzmann", "pn_gap_ev", "pn_light_beta", "pn_thermal_r_k_w_01"} {
		if f[key] != base[key] {
			t.Fatal("invariance", key, f[key], base[key])
		}
	}
	// The same readout with a revised quality factor must scale kB, not silently
	// alter the recorded current or temperature.
	p.Parameters["si_ideality"] = "2"
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if dec(f["pn_boltzmann"]).Mul(n(2)).Sub(dec(base["pn_boltzmann"])).Abs().GreaterThan(dec("1e-28")) {
		t.Fatal("quality factor scaling")
	}
}
