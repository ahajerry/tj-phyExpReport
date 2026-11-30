package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9RadiationBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"zero absolute temperature", func(p *domain.Payload) { p.Data["radiation_temperature_k"][0] = "0" }},
		{"over 100C", func(p *domain.Payload) { p.Data["radiation_temperature_k"][0] = "374" }},
		{"zero black denominator", func(p *domain.Payload) { p.Data["temperature_black_v"][0] = "0" }},
		{"zero distance", func(p *domain.Payload) { p.Data["rail_position_m"][0] = p.Parameters["rail_zero_m"] }},
		{"distance rail bound", func(p *domain.Payload) { p.Data["rail_position_m"][0] = "1.2" }},
		{"duplicate temperature", func(p *domain.Payload) { p.Data["radiation_temperature_k"][1] = p.Data["radiation_temperature_k"][0] }},
		{"duplicate scan pixel", func(p *domain.Payload) {
			p.Data["scan_x_mm"] = []domain.Scalar{"0", "0"}
			p.Data["scan_y_mm"] = []domain.Scalar{"1", "1"}
			p.Data["scan_voltage_v"] = []domain.Scalar{"1", "2"}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "thermal-radiation")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
	p := chapterPayload(t, "thermal-radiation")
	baseline, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	p.Parameters["rail_zero_m"] = "10.5"
	for i, v := range p.Data["rail_position_m"] {
		p.Data["rail_position_m"][i] = scalar(number(v).Add(n(10)))
	}
	f, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if f["radiation_distance_m_01"] != baseline["radiation_distance_m_01"] || f["ir_inverse_black_slope"] != baseline["ir_inverse_black_slope"] {
		t.Fatal("rail zero translation changed result")
	}
	// Relative emissive signals may exceed one; the report must retain the
	// actual ratio and discuss background, not silently clamp to [0,1].
	for i, v := range p.Data["temperature_black_v"] {
		p.Data["temperature_smooth_v"][i] = scalar(number(v).Mul(n(2)))
	}
	f, _, e = Calculate(p)
	if e != nil || f["radiation_smooth_ratio_60"] != "2" {
		t.Fatal("raw signal ratio altered", e)
	}
}
func TestChapter9FilmBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"duplicate sample", func(p *domain.Payload) { p.Data["sample_id"][1] = "1" }},
		{"unknown sample reference", func(p *domain.Payload) { p.Data["iv_sample_id"][0] = "99" }},
		{"no eight points", func(p *domain.Payload) { p.Data["iv_sample_id"][0] = "2" }},
		{"thin approximation bound", func(p *domain.Payload) { p.Data["thickness_um"][2] = "500" }},
		{"zero calibrated coefficient", func(p *domain.Payload) { p.Data["probe_c_cm"][0] = "0" }},
		{"duplicate uniform point", func(p *domain.Payload) { p.Data["uniform_x_mm"][1] = "0" }},
		{"wrong selected sample", func(p *domain.Payload) { p.Parameters["uniform_sample_id"] = "3" }},
		{"nonpositive insulation current", func(p *domain.Payload) { p.Data["insulator_current_pa"][0] = "0" }},
		{"wrong circuit kind", func(p *domain.Payload) { p.Data["insulator_kind"][0] = "3" }},
		{"max temperature", func(p *domain.Payload) { p.Data["insulator_temperature_c"][0] = "151" }},
		{"electrode B", func(p *domain.Payload) { p.Parameters["electrode_b"] = "1.1" }},
		{"unsupported meter switch", func(p *domain.Payload) {
			p.Data["meter_kind"] = []domain.Scalar{"1"}
			p.Data["meter_temperature_c"] = []domain.Scalar{"25"}
			p.Data["meter_voltage_v"] = []domain.Scalar{"50"}
			p.Data["meter_reading_mohm"] = []domain.Scalar{"1"}
			p.Data["meter_multiplier"] = []domain.Scalar{"1"}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "film-conductivity")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
	p := chapterPayload(t, "film-conductivity")
	for i := 0; i < 2; i++ {
		p.Data["probe_c_cm"][i] = scalar(number(p.Data["probe_c_cm"][i]).Mul(n(10)))
	}
	f, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if f["film_sample_rho_ohm_cm_01"] != "10" || f["film_uniform_e_percent"] != "20" {
		t.Fatal("calibrated C / relative uniformity scaling", f)
	}
}
