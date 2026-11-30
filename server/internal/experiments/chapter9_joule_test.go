package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9JouleBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["time_s"][2] = "121" },
		func(p *domain.Payload) { p.Data["pt_voltage_v"][0] = ".9" },
		func(p *domain.Payload) { p.Data["pt_voltage_v"][0] = "2" },
		func(p *domain.Payload) { p.Parameters["heater_end_a"] = ".6" },
	} {
		p := chapterPayload(t, "joule-equivalent")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid electrical calorimetry input")
		}
	}
}
func TestChapter9JouleTimeOrigin(t *testing.T) {
	p := chapterPayload(t, "joule-equivalent")
	for i, v := range p.Data["time_s"] {
		p.Data["time_s"][i] = domain.Scalar(dec(string(v)).Add(n(120)).String())
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if dec(f["joule_corrected_si"]).Sub(one).Abs().GreaterThan(dec(".0001")) {
		t.Fatal("record preheat/time origin changed corrected energy balance")
	}
}
