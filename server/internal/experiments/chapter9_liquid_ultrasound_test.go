package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9LiquidUltrasoundBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["water_amplitude_mv"][0] = "0" },
		func(p *domain.Payload) { p.Data["water_arrival_us"][3] = "1" },
		func(p *domain.Payload) { p.Parameters["fit_enabled"] = "2" },
		func(p *domain.Payload) {
			for _, key := range []string{"water_position_mm", "water_arrival_us", "water_amplitude_mv"} {
				p.Data[key] = p.Data[key][:19]
			}
		},
	} {
		p := chapterPayload(t, "liquid-ultrasound")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid liquid ultrasound input")
		}
	}
}
func TestChapter9LiquidUltrasoundOffsets(t *testing.T) {
	p := chapterPayload(t, "liquid-ultrasound")
	base, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for i := range p.Data["water_position_mm"] {
		p.Data["water_position_mm"][i] = domain.Scalar(dec(string(p.Data["water_position_mm"][i])).Add(n(100)).String())
		p.Data["water_arrival_us"][i] = domain.Scalar(dec(string(p.Data["water_arrival_us"][i])).Add(n(10)).String())
		p.Data["water_amplitude_mv"][i] = domain.Scalar(dec(string(p.Data["water_amplitude_mv"][i])).Mul(n(2)).String())
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"lus_water_speed_m_s", "lus_water_alpha_np_cm", "lus_water_speed_u_m_s"} {
		if f[key] != base[key] {
			t.Fatal("zero/delay/gain changed differential result", key)
		}
	}
	for i := range p.Data["water_amplitude_mv"] {
		p.Data["water_amplitude_mv"][i] = "1"
	}
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["lus_water_alpha_np_cm"] != "0" || f["lus_water_alpha_u_np_cm"] != "0" {
		t.Fatal("zero attenuation not finite")
	}
}
