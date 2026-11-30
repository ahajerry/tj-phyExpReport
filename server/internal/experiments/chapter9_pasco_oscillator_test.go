package experiments

import (
	"math"
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9PascoBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"zero static angle", func(p *domain.Payload) { p.Parameters["calibration_angle_rad"] = "0" }},
		{"repeated half time", func(p *domain.Payload) { p.Data["free_half_times_s"][1] = p.Data["free_half_times_s"][0] }},
		{"invalid search", func(p *domain.Payload) { p.Parameters["fit_frequency_min_hz"] = "2" }},
		{"flat damped waveform", func(p *domain.Payload) {
			for i := range p.Data["gap6_angle_rad"] {
				p.Data["gap6_angle_rad"][i] = "1"
			}
		}},
		{"missing samples", func(p *domain.Payload) { p.Data["gap6_time_s"][1] = "1" }},
		{"negative amplitude", func(p *domain.Payload) { p.Data["gap6_amplitude_rad"][0] = "-1" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "pasco-oscillator")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid PASCO data")
			}
		})
	}
}
func TestChapter9DampedWaveReferenceInvariants(t *testing.T) {
	p := chapterPayload(t, "pasco-oscillator")
	x, y := p.Data["gap6_time_s"], p.Data["gap6_angle_rad"]
	xx, yy := []D{}, []D{}
	for i, v := range x {
		xx = append(xx, number(v).Add(n(5)))
		yy = append(yy, number(y[i]).Mul(n(-2)).Add(n(3)))
	}
	fit := fitDampedWave(xx, yy, .5, 1.5, 1)
	if math.Abs(fit.beta-.05) > 1e-6 || math.Abs(fit.c-2.8) > 1e-6 || math.Abs(fit.a*fit.a+fit.b*fit.b-16) > 1e-5 {
		t.Fatal("signed amplitude/offset/time origin changed damping", fit)
	}
}
