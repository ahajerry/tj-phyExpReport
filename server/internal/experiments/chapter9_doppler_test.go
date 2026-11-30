package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9DopplerBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["fall_use"][2] = "0" },
		func(p *domain.Payload) { p.Data["newton_mass_kg"][2] = ".19" },
		func(p *domain.Payload) { p.Data["spring_peak_time_s"][2] = "4" },
		func(p *domain.Payload) { p.Parameters["vertical_friction"] = "1" },
		func(p *domain.Payload) {
			for i := range p.Data["fall_frequency_hz"] {
				p.Data["fall_frequency_hz"][i] = "40000"
			}
		},
	} {
		p := chapterPayload(t, "doppler")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid Doppler input")
		}
	}
}
func TestChapter9DopplerClockOffset(t *testing.T) {
	p := chapterPayload(t, "doppler")
	for i, v := range p.Data["fall_time_s"] {
		p.Data["fall_time_s"][i] = domain.Scalar(dec(string(v)).Add(n(10)).String())
	}
	for i, v := range p.Data["newton_time_s"] {
		p.Data["newton_time_s"][i] = domain.Scalar(dec(string(v)).Add(n(20)).String())
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"doppler_fall_slope", "doppler_newton_layout_01_slope"} {
		if dec(f[key]).Sub(dec("9.8")).Abs().GreaterThan(dec(".001")) {
			t.Fatal("time origin changed acceleration", key)
		}
	}
}
