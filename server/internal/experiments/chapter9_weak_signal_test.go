package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9WeakSignalBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"even harmonic", func(p *domain.Payload) { p.Data["harmonic_order"][0] = "2" }},
		{"undefined current", func(p *domain.Payload) {
			p.Data["manual_r_standard_x_mv"][0] = "0"
			p.Data["manual_r_standard_y_mv"][0] = "0"
		}},
		{"phase convention", func(p *domain.Payload) { p.Data["auto_c_imag_ohm"][0] = "1" }},
		{"divider singularity", func(p *domain.Payload) { p.Data["varactor_r_mv"][0] = "10" }},
		{"unknown ENBW", func(p *domain.Payload) { p.Parameters["noise_slope_db"] = "20" }},
		{"too few samples", func(p *domain.Payload) { p.Data["noise_50_x_nv"] = p.Data["noise_50_x_nv"][:1000] }},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "weak-signal")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid weak signal input")
			}
		})
	}
}
func TestChapter9WeakSignalInvariants(t *testing.T) {
	p := chapterPayload(t, "weak-signal")
	base, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	// A common rotation of both complex voltages must cancel in their ratio.
	for _, prefix := range []string{"manual_r", "manual_c"} {
		for i := range p.Data[prefix+"_frequency_hz"] {
			for _, kind := range []string{"dut", "standard"} {
				x, y := p.Data[prefix+"_"+kind+"_x_mv"][i], p.Data[prefix+"_"+kind+"_y_mv"][i]
				p.Data[prefix+"_"+kind+"_x_mv"][i] = scalar(number(y).Neg())
				p.Data[prefix+"_"+kind+"_y_mv"][i] = x
			}
		}
	}
	for _, key := range []string{"50", "1k", "10k", "100k"} {
		for i, v := range p.Data["noise_"+key+"_x_nv"] {
			p.Data["noise_"+key+"_x_nv"][i] = scalar(number(v).Add(n(100)))
		}
	}
	changed, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, key := range []string{"weak_manual_r_real_01", "weak_manual_c_c_nf_01", "weak_noise_1k_corrected_density"} {
		if changed[key] != base[key] {
			t.Fatal("reference rotation or DC shift changed result", key)
		}
	}
	for i := range p.Data["noise_50_x_nv"] {
		if i%2 == 0 {
			p.Data["noise_50_x_nv"][i] = "-100"
		} else {
			p.Data["noise_50_x_nv"][i] = "100"
		}
	}
	f, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if f["weak_noise_1k_resolved"] != "0" || !dec(f["weak_noise_1k_subtracted_nv2"]).IsNegative() {
		t.Fatal("negative background subtraction was clamped")
	}
}
