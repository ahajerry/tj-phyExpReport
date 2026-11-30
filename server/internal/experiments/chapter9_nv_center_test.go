package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9NVBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"unsafe microwave", func(p *domain.Payload) { p.Parameters["mw1_rabi_power_dbm"] = "-9" }},
		{"frequency ordering", func(p *domain.Payload) { p.Parameters["cw_minus_mhz"] = "2950" }},
		{"fractional cycle", func(p *domain.Payload) { p.Data["mw1_peak_order"][0] = "0.5" }},
		{"outside peak", func(p *domain.Payload) { p.Data["mw1_peak_time_ns"][3] = "900" }},
		{"empty echo window", func(p *domain.Payload) {
			p.Parameters["dj_window_start_ns"] = "410"
			p.Parameters["dj_window_end_ns"] = "420"
		}},
		{"noninteger repeats", func(p *domain.Payload) { p.Parameters["cw_cycles"] = "2.5" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "nv-center")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid NV data")
			}
		})
	}
}
func TestChapter9NVDirectionAndPeriods(t *testing.T) {
	p := chapterPayload(t, "nv-center")
	base, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if base["nv_dj1_classification"] != "正向回波：常函数" || base["nv_dj2_classification"] != "反向回波：平衡函数" {
		t.Fatal("measured direction classification")
	}
	// A common voltage offset and reference shift cannot change direction.
	for _, key := range []string{"dj1", "dj2", "dj3", "dj4"} {
		p.Parameters[key+"_baseline_mv"] = "13"
		for i, v := range p.Data[key+"_signal_mv"] {
			p.Data[key+"_signal_mv"][i] = scalar(number(v).Add(n(10)))
		}
	}
	for i := range p.Data["dj3_signal_mv"] {
		p.Data["dj3_signal_mv"][i] = "13.01"
	}
	f, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if f["nv_dj1_classification"] != base["nv_dj1_classification"] || f["nv_dj3_classification"] != "未分辨" {
		t.Fatal("offset or unresolved branch")
	}
	// With unchanged times, doubling the actual cycle numbers halves T.
	for i, v := range p.Data["mw1_peak_order"] {
		p.Data["mw1_peak_order"][i] = scalar(number(v).Mul(n(2)))
	}
	f, _, e = Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if f["nv_mw1_period_slope"] != "100" {
		t.Fatal("cycle number ignored")
	}
}
func TestChapter9NVGaussianScaling(t *testing.T) {
	p := chapterPayload(t, "nv-center")
	for _, c := range chapterReferences(t) {
		if c.Name == "nv-center-optional" {
			p = clone(c.Payload)
		}
	}
	if len(p.Data["t2_signal_mv"]) == 0 {
		t.Fatal("missing optional T2 reference")
	}
	base, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	for i, v := range p.Data["t2_total_time_ns"] {
		p.Data["t2_total_time_ns"][i] = scalar(number(v).Mul(n(2)))
		p.Data["t2_signal_mv"][i] = scalar(number(p.Data["t2_signal_mv"][i]).Mul(n(-3)).Add(n(7)))
	}
	f, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if dec(f["nv_t2_ns"]).Sub(dec(base["nv_t2_ns"]).Mul(n(2))).Abs().GreaterThan(dec(".02")) {
		t.Fatal("T2 time scale")
	}
	if dec(f["nv_t2_background_mv"]).Sub(one).Abs().GreaterThan(dec(".00001")) {
		t.Fatal("offset and signed amplitude not fitted")
	}
	for i := range p.Data["t2_signal_mv"] {
		p.Data["t2_signal_mv"][i] = "3"
	}
	if _, _, e = Calculate(p); e == nil {
		t.Fatal("flat T2 curve accepted")
	}
}
