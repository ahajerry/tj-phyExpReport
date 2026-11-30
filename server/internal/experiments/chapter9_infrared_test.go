package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9InfraredBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["fringe_order_intervals"][0] = "0.5" },
		func(p *domain.Payload) { p.Data["fringe_high_cm"][0] = "400" },
		func(p *domain.Payload) { p.Data["peak_wavenumber_cm"][0] = "4500" },
		func(p *domain.Payload) { p.Data["spectrum_mode"][0] = "2" },
		func(p *domain.Payload) { p.Data["spectrum_wavenumber_cm"][1] = "4000" },
	} {
		p := chapterPayload(t, "infrared-spectrum")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid infrared data")
		}
	}
}
func TestChapter9InfraredThickness(t *testing.T) {
	p := chapterPayload(t, "infrared-spectrum")
	p.Parameters["pp_thin_um"] = "15.6"
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["ftir_effective_index_01"] != "0.75" || f["ftir_effective_index_04"] != "1.5" {
		t.Fatal("wrong thickness units or sample assignment")
	}
	p.Data["spectrum_value"][0] = "0"
	p.Data["spectrum_value"][1] = "-1"
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["ftir_sample_01_unresolved"] != "2" {
		t.Fatal("invalid logarithm fabricated")
	}
}
