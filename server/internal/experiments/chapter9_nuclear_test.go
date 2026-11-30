package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9AlphaBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Parameters["selected_bias_v"] = "85" },
		func(p *domain.Payload) { p.Data["bias_voltage_v"][0] = "5" },
		func(p *domain.Payload) { p.Data["cal_energy_kev"][2] = "5485.6" },
		func(p *domain.Payload) { p.Data["unknown_reference_kev"][0] = "5485.6" },
		func(p *domain.Payload) { p.Data["al_layers"][0] = "1" },
		func(p *domain.Payload) { p.Data["al_peak_channel"][2] = p.Data["al_peak_channel"][1] },
		func(p *domain.Payload) {
			p.Data["al_peak_channel"][7] = ".1"
			p.Data["cal_peak_channel"] = []domain.Scalar{"5156.59", "5485.6", "5805"}
		},
	} {
		p := chapterPayload(t, "alpha-energy-loss")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid nuclear data")
		}
	}
}
func TestChapter9AlphaDensityAndGain(t *testing.T) {
	p := chapterPayload(t, "alpha-energy-loss")
	base, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	// A channel gain changes both centroid and FWHM, preserving physical energy.
	for _, key := range []string{"cal_peak_channel", "cal_fwhm_channel", "bias_peak_channel", "bias_fwhm_channel", "unknown_peak_channel", "unknown_fwhm_channel", "al_peak_channel", "al_fwhm_channel"} {
		for i, v := range p.Data[key] {
			p.Data[key][i] = domain.Scalar(dec(string(v)).Mul(n(2)).String())
		}
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"alpha_unknown_energy_kev_01", "alpha_unknown_width_kev_01", "alpha_al_integral_um_08"} {
		if f[key] != base[key] {
			t.Fatal("gain changed physical result", key)
		}
	}
	p.Parameters["al_density_g_cm3"] = "5.4"
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if dec(f["alpha_al_integral_um_08"]).Mul(n(2)).Sub(dec(base["alpha_al_integral_um_08"])).Abs().GreaterThan(dec(".0001")) {
		t.Fatal("thickness not inversely proportional to density")
	}
}
