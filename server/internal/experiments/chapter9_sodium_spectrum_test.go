package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9SodiumBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"pmt", func(p *domain.Payload) { p.Parameters["pmt_voltage_v"] = "801" }},
		{"calibration order", func(p *domain.Payload) { p.Data["calibration_raw_nm"][0] = "600" }},
		{"negative net intensity", func(p *domain.Payload) { p.Data["short_background"][0] = "100" }},
		{"different family", func(p *domain.Payload) { p.Data["defect_upper_id"][0] = "3" }},
		{"unknown doublet", func(p *domain.Payload) { p.Data["defect_lower_id"][0] = "100" }},
		{"unbracketed table", func(p *domain.Payload) { p.Data["defect_m"][0] = "9" }},
		{"missing series", func(p *domain.Payload) { p.Data["series_code"][4] = "2"; p.Data["series_code"][5] = "2" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "sodium-spectrum")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid sodium input")
			}
		})
	}
}
func TestChapter9SodiumCalibrationInvariants(t *testing.T) {
	p := chapterPayload(t, "sodium-spectrum")
	base, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"calibration_raw_nm", "short_raw_nm", "long_raw_nm"} {
		for i, v := range p.Data[k] {
			p.Data[k][i] = scalar(number(v).Add(n(10)))
		}
	}
	for _, k := range []string{"short_signal", "long_signal", "short_background", "long_background"} {
		for i, v := range p.Data[k] {
			p.Data[k][i] = scalar(number(v).Mul(n(3)).Add(n(8)))
		}
	}
	changed, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"na_mean_nm_01", "na_ratio_01", "na_quantum_defect_01", "na_quantum_defect_02"} {
		if base[k] != changed[k] {
			t.Fatal("raw zero or common detector gain changed physical result", k)
		}
	}
}
