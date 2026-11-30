package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9MRIBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["fid_state"][3] = "3" },
		func(p *domain.Payload) { p.Parameters["fid_points"] = "1024.5" },
		func(p *domain.Payload) { p.Parameters["relax_max_ms"] = "1" },
		func(p *domain.Payload) { p.Parameters["image_te_ms"] = "2000" },
		func(p *domain.Payload) {
			for i := range p.Data["t2_amplitude"] {
				p.Data["t2_amplitude"][i] = "1"
			}
		},
		func(p *domain.Payload) { p.Parameters["relax_min_ms"] = "500" },
	} {
		p := chapterPayload(t, "mri")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid MRI data")
		}
	}
}
func TestChapter9MRIAmplitudeOffset(t *testing.T) {
	p := chapterPayload(t, "mri")
	for _, key := range []string{"t2_amplitude", "t1_signal"} {
		for i, v := range p.Data[key] {
			p.Data[key][i] = domain.Scalar(dec(string(v)).Mul(n(3)).Add(n(10)).String())
		}
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if dec(f["nmr_t2_ms"]).Sub(n(80)).Abs().GreaterThan(dec(".01")) || dec(f["nmr_t1_ms"]).Sub(n(400)).Abs().GreaterThan(dec(".01")) {
		t.Fatal("gain/baseline changed relaxation time")
	}
}
