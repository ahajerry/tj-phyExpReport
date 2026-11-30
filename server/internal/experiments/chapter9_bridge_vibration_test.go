package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9BridgeBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"static overload", func(p *domain.Payload) { p.Data["static_force_1_n"][0] = "6" }},
		{"bad polarity", func(p *domain.Payload) { p.Parameters["tension_sign"] = "0" }},
		{"alias", func(p *domain.Payload) { p.Data["free_frequency_1_hz"][0] = "35" }},
		{"duplicate sensor", func(p *domain.Payload) { p.Data["free_sensor"][0] = "2" }},
		{"inconsistent mass", func(p *domain.Payload) { p.Data["free_mass_kg"][0] = "1" }},
		{"unknown forced mode", func(p *domain.Payload) { p.Data["forced_mode"][0] = "7" }},
		{"small sensor overload", func(p *domain.Payload) { p.Data["forced_response_n"][0] = "6" }},
		{"unknown reference", func(p *domain.Payload) { p.Parameters["reference_condition"] = "4" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "bridge-vibration")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid bridge input")
			}
		})
	}
}
func TestChapter9BridgePolarityAndModeMatching(t *testing.T) {
	p := chapterPayload(t, "bridge-vibration")
	base, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if base["bridge_static_state_01"] != "受拉" || base["bridge_static_state_02"] != "受压" {
		t.Fatal("actual sign ignored")
	}
	if _, ok := base["bridge_mode_change_pct_03"]; ok {
		t.Fatal("different excitation falsely matched")
	}
	p.Parameters["tension_sign"] = "-1"
	for _, k := range []string{"static_force_1_n", "static_force_2_n", "static_force_3_n"} {
		for i, v := range p.Data[k] {
			p.Data[k][i] = scalar(number(v).Neg())
		}
	}
	f, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if f["bridge_static_state_01"] != base["bridge_static_state_01"] {
		t.Fatal("calibrated polarity reversal changed tension diagnosis")
	}
	// Changing sample rate changes only the admissible frequency range, not the
	// measured peak frequencies or a claimed FFT resolution.
	p.Parameters["sample_rate_hz"] = "140"
	f, _, e = Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if f["bridge_mode_change_pct_02"] != base["bridge_mode_change_pct_02"] {
		t.Fatal("sample rate rescaled measured frequency")
	}
}
