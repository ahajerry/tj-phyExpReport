package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9DiodeBoundaries(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"fractional fit row", func(p *domain.Payload) { p.Parameters["iv_fit_start"] = "1.5" }},
		{"short fit", func(p *domain.Payload) { p.Parameters["iv_fit_end"] = "2" }},
		{"out of range fit", func(p *domain.Payload) { p.Parameters["iv_fit_end"] = "1000" }},
		{"negative work slope", func(p *domain.Payload) {
			for _, key := range []string{"heat_current_550_ua", "heat_current_600_ua", "heat_current_650_ua", "heat_current_700_ua", "heat_current_750_ua"} {
				for i := range p.Data[key] {
					p.Data[key][i] = "0"
				}
			}
		}},
		{"log zero", func(p *domain.Payload) { p.Data["heat_current_550_ua"][0] = "0" }},
		{"instrument limit", func(p *domain.Payload) { p.Data["iv_current_ua"][0] = "20001" }},
		{"duplicate voltage", func(p *domain.Payload) { p.Data["heat_voltage_v"][1] = p.Data["heat_voltage_v"][0] }},
		{"coil radii", func(p *domain.Payload) { p.Parameters["coil_inner_mm"] = "29" }},
		{"fractional turns", func(p *domain.Payload) { p.Parameters["coil_turns"] = "580.5" }},
		{"filament range", func(p *domain.Payload) { p.Parameters["iv_filament_ma"] = "801" }},
		{"overlapping fits", func(p *domain.Payload) { p.Parameters["magnetic_2_drop_start"] = "3" }},
		{"flat drop", func(p *domain.Payload) {
			for i := range p.Data["magnetic_current_2_ua"] {
				p.Data["magnetic_current_2_ua"][i] = "100"
			}
		}},
		{"energy baseline", func(p *domain.Payload) { p.Data["energy_current_ua"][0] = "0" }},
		{"nonzero first field", func(p *domain.Payload) { p.Data["energy_coil_ma"][0] = "1" }},
		{"equal current instead of square", func(p *domain.Payload) {
			for i := range p.Data["energy_coil_ma"] {
				p.Data["energy_coil_ma"][i] = scalar(n(i * 30))
			}
		}},
		{"energy point count", func(p *domain.Payload) {
			p.Data["energy_coil_ma"] = p.Data["energy_coil_ma"][:20]
			p.Data["energy_current_ua"] = p.Data["energy_current_ua"][:20]
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := chapterPayload(t, "vacuum-diode")
			test.mutate(&p)
			if _, _, err := Calculate(p); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
}
func TestChapter9DiodeInvariants(t *testing.T) {
	p := chapterPayload(t, "vacuum-diode")
	baseline, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range p.Data["iv_current_ua"] {
		p.Data["iv_current_ua"][i] = scalar(number(v).Add(n(10)))
	}
	for _, key := range []string{"heat_current_550_ua", "heat_current_600_ua", "heat_current_650_ua", "heat_current_700_ua", "heat_current_750_ua", "magnetic_current_2_ua", "magnetic_current_3_ua", "magnetic_current_4_ua", "magnetic_current_5_ua", "energy_current_ua"} {
		for i, v := range p.Data[key] {
			p.Data[key][i] = scalar(number(v).Mul(n(2)))
		}
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"iv_em", "work_ev", "magnetic_em", "energy_ratio_02", "energy_difference_ratio_01"} {
		if dec(f[key]).Sub(dec(baseline[key])).Abs().GreaterThan(dec("0.000001")) {
			t.Fatal("offset/normalization affected", key, f[key], baseline[key])
		}
	}
	// Geometry scaling: the space-charge formula depends on a/l; the finite
	// coil coefficient halves when all coil dimensions double.
	p = chapterPayload(t, "vacuum-diode")
	p.Parameters["anode_length_mm"] = "30"
	p.Parameters["anode_radius_mm"] = "9"
	p.Parameters["coil_half_length_mm"] = "40"
	p.Parameters["coil_inner_mm"] = "44"
	p.Parameters["coil_outer_mm"] = "56"
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["iv_em"] != baseline["iv_em"] || f["magnetic_em"] != baseline["magnetic_em"] {
		t.Fatal("similarity scaling changed result")
	}
}
