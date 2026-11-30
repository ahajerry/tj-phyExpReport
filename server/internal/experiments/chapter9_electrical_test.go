package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9ElectricalBoundaries(t *testing.T) {
	tests := []struct {
		id     string
		mutate func(*domain.Payload)
	}{
		{"potentiometer", func(p *domain.Payload) { p.Data["cell_open_m"][2] = "15" }},
		{"potentiometer", func(p *domain.Payload) { p.Data["cell_standard_m"][0] = "1" }},
		{"potentiometer", func(p *domain.Payload) { p.Data["loaded_cell_id"][1] = "1" }},
		{"potentiometer", func(p *domain.Payload) { p.Data["loaded_length_m"][0] = "0" }},
		{"potentiometer", func(p *domain.Payload) { p.Parameters["room_c"] = "36" }},
		{"potentiometer", func(p *domain.Payload) { p.Data["voltage_indicated_v"][5] = "2.01" }},
		{"dc-bridges", func(p *domain.Payload) { p.Data["qj_ratio"][0] = "2" }},
		{"dc-bridges", func(p *domain.Payload) { p.Data["single_delta_n"][0] = "0" }},
		{"dc-bridges", func(p *domain.Payload) { p.Data["kelvin_r4_ohm"][0] = "200" }},
		{"dc-bridges", func(p *domain.Payload) { p.Data["kelvin_length_mm"][1] = "100" }},
		{"dc-bridges", func(p *domain.Payload) { p.Parameters["diameter_zero_mm"] = "1" }},
		{"nonlinear-elements", func(p *domain.Payload) { p.Data["led_fit"][1] = "0" }},
		{"nonlinear-elements", func(p *domain.Payload) { p.Parameters["led_current_limit_ma"] = "10" }},
		{"nonlinear-elements", func(p *domain.Payload) { p.Data["led_color"][0] = "4" }},
	}
	for _, c := range tests {
		p := chapterPayload(t, c.id)
		c.mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Errorf("accepted invalid %s", c.id)
		}
	}
}
func TestChapter9PotentiometerNegativeResistanceRetained(t *testing.T) {
	p := chapterPayload(t, "potentiometer")
	p.Data["loaded_length_m"][0] = "8"
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if !dec(f["pot_internal_ohm_01"]).IsNegative() || f["pot_internal_warning_01"] == "" {
		t.Fatal("negative estimate lost")
	}
}
func TestChapter9NonlinearNoExtrapolatedDynamicResistance(t *testing.T) {
	for _, c := range chapterReferences(t) {
		if c.Name != "nonlinear-elements-options" {
			continue
		}
		p := clone(c.Payload)
		p.Data["device_ma"][3] = "-75.5"
		f, _, err := Calculate(p)
		if err != nil {
			t.Fatal(err)
		}
		if f["nl_device_1_r_76ma"] != "实测反向点未包围该电流" {
			t.Fatal("extrapolated missing 76mA")
		}
		return
	}
	t.Fatal("missing option fixture")
}
