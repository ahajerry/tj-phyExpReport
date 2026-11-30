package experiments

import (
	"phyexp/server/internal/domain"
	"strings"
	"testing"
)

func TestChapter9ResonanceNoIntermediateAreaRounding(t *testing.T) {
	p := chapterPayload(t, "ac-resonance")
	// A synthetic similarity transform isolates premature decimal division;
	// these dimensions are not an instruction to build a microscopic apparatus.
	for key, values := range p.Data {
		if strings.HasSuffix(key, "_mm") {
			for i, value := range values {
				p.Data[key][i] = scalar(number(value).Shift(-9))
			}
		}
	}
	for key, value := range p.Parameters {
		if strings.HasSuffix(key, "_mm") {
			p.Parameters[key] = scalar(number(value).Shift(-9))
		}
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	want := div(floatD(3.141592653589793).Mul(sq(number(p.Parameters["plate_diameter_mm"]).Shift(-3))), n(4))
	if div(dec(f["ac_plate_area_m2"]).Sub(want).Abs(), want).GreaterThan(dec(".00001")) {
		t.Fatal("plate area was rounded before display")
	}
}

func TestChapter9ResonanceBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"halfpower order", func(p *domain.Payload) { p.Parameters["series_f1_hz"] = "1050" }},
		{"halfpower range", func(p *domain.Payload) { p.Parameters["parallel_f2_hz"] = "2000" }},
		{"no parallel resonance", func(p *domain.Payload) { p.Parameters["parallel_loss_ohm"] = "10000" }},
		{"negative loss", func(p *domain.Payload) { p.Parameters["series_total_v"] = "0.1" }},
		{"negative gap", func(p *domain.Payload) { p.Data["air_position_mm"][0] = "0" }},
		{"sample too large", func(p *domain.Payload) {
			for i := range p.Data["pmma_diameter_mm"] {
				p.Data["pmma_diameter_mm"][i] = "51"
			}
		}},
		{"overlap sample", func(p *domain.Payload) { p.Parameters["pmma_y1_mm"] = "1" }},
		{"wrong movement", func(p *domain.Payload) { p.Parameters["ptfe_y2_mm"] = "2" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "ac-resonance")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid resonance input")
			}
		})
	}
}
func TestChapter9ResonanceZeroTranslation(t *testing.T) {
	p := chapterPayload(t, "ac-resonance")
	base, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"contact_mm", "air_position_mm", "parallel_air_position_mm"} {
		for i, v := range p.Data[k] {
			p.Data[k][i] = scalar(number(v).Add(n(10)))
		}
	}
	for _, k := range []string{"pmma_y1_mm", "pmma_y2_mm", "ptfe_y1_mm", "ptfe_y2_mm"} {
		p.Parameters[k] = scalar(number(p.Parameters[k]).Add(n(10)))
	}
	changed, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"ac_air_epsilon", "ac_parallel_air_epsilon", "ac_pmma_relative", "ac_ptfe_relative"} {
		if changed[k] != base[k] {
			t.Fatal("micrometer origin changed result", k)
		}
	}
	p.Data["parallel_air_position_mm"] = nil
	p.Data["parallel_air_frequency_hz"] = nil
	if _, _, e = Calculate(p); e != nil {
		t.Fatal("optional parallel path", e)
	}
}
