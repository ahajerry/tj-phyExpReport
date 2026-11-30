package experiments

import "math"

func acResonance(f map[string]string, d map[string][]D, p map[string]D) {
	pi := floatD(math.Pi)
	for _, key := range []string{"series", "parallel"} {
		xs, ys := d[key+"_frequency_hz"], d[key+"_voltage_v"]
		courseUnique(xs, "扫频频率")
		lo, hi := xs[0], xs[0]
		for i, x := range xs {
			pos(x, "扫频频率")
			if ys[i].IsNegative() {
				fail("扫频电压幅度不能为负")
			}
			if x.LessThan(lo) {
				lo = x
			}
			if x.GreaterThan(hi) {
				hi = x
			}
		}
		a, b, z := p[key+"_f1_hz"], p[key+"_f2_hz"], p[key+"_f0_hz"]
		if !a.LessThan(z) || !z.LessThan(b) || a.LessThan(lo) || b.GreaterThan(hi) {
			fail("半功率点须包围实测谐振频率，并在实际扫频范围内")
		}
		coursePlot(f, "ac_"+key+"_points", xs, ys)
		put(f, "ac_"+key+"_bandwidth", b.Sub(a))
		put(f, "ac_"+key+"_q_bandwidth", div(z, b.Sub(a)))
		l, c := p[key+"_l_mh"].Shift(-3), p[key+"_c_uf"].Shift(-6)
		rad := div(one, l.Mul(c))
		if key == "parallel" {
			rad = rad.Sub(sq(div(p["parallel_loss_ohm"], l)))
		}
		pos(rad, "并联谐振根号内量，损耗过大不能谐振")
		put(f, "ac_"+key+"_f_theory", div(sqrt(rad), n(2).Mul(pi)))
		if key == "parallel" {
			put(f, "ac_parallel_q_theory", div(n(2).Mul(pi).Mul(z).Mul(l), p["parallel_loss_ohm"]))
		}
	}
	ur, total := p["series_ur_v"], p["series_total_v"]
	if total.LessThan(ur) {
		fail("串联谐振总电压不能小于电阻电压，请核对幅值定义和接线")
	}
	loss := p["series_r_ohm"].Mul(div(total, ur).Sub(one))
	put(f, "ac_series_loss_ohm", loss)
	put(f, "ac_series_q_l", div(p["series_ul_v"], total))
	put(f, "ac_series_q_c", div(p["series_uc_v"], total))
	put(f, "ac_series_q_theory", div(n(2).Mul(pi).Mul(p["series_f0_hz"]).Mul(p["series_l_mh"].Shift(-3)), p["series_r_ohm"].Add(loss)))
	zeroPosition := mean(d["contact_mm"]).Add(p["zero_correction_mm"])
	put(f, "ac_contact_mean_mm", mean(d["contact_mm"]))
	put(f, "ac_zero_mm", zeroPosition)
	area := div(pi.Mul(sq(p["plate_diameter_mm"].Shift(-3))), n(4))
	put(f, "ac_plate_area_m2", area)
	for _, key := range []string{"air", "parallel_air"} {
		positions := d[key+"_position_mm"]
		if len(positions) == 0 {
			continue
		}
		if len(positions) < 3 {
			fail("选测介电常数至少三个实测点")
		}
		courseUnique(positions, "介电仪位置")
		x, y := []D{}, []D{}
		for i, v := range positions {
			gap := pos(v.Sub(zeroPosition).Shift(-3), "校准后极板间距")
			freq := pos(d[key+"_frequency_hz"][i], "谐振频率")
			capacitance := div(one, n(4).Mul(sq(pi)).Mul(sq(freq)).Mul(p["dielectric_l_mh"].Shift(-3)))
			inverse := div(one, gap)
			x = append(x, inverse)
			y = append(y, capacitance.Shift(12))
			chapterRow(f, "ac_"+key+"_gap_mm", i, gap.Shift(3))
			chapterRow(f, "ac_"+key+"_inverse_m", i, inverse)
			chapterRow(f, "ac_"+key+"_cap_pf", i, capacitance.Shift(12))
		}
		fit := chapterLinear(f, "ac_"+key, x, y)
		epsilon := div(pos(fit.slope, "C对1/D拟合斜率").Shift(-12), area)
		put(f, "ac_"+key+"_epsilon", epsilon)
		put(f, "ac_"+key+"_epsilon_u", div(fit.slopeU.Shift(-12), area))
		chapterError(f, "ac_"+key+"_epsilon_error_pct", epsilon, dec("8.854187817e-12"))
	}
	for _, key := range []string{"pmma", "ptfe"} {
		thickness, diameter := d[key+"_thickness_mm"], d[key+"_diameter_mm"]
		for _, v := range thickness {
			pos(v, "介质厚度")
		}
		for _, v := range diameter {
			pos(v, "介质直径")
		}
		t, diam := mean(thickness), mean(diameter)
		if !diam.LessThan(p["plate_diameter_mm"]) {
			fail("讲义面积修正要求样片直径小于极板直径")
		}
		s2 := div(pi.Mul(sq(diam.Shift(-3))), n(4))
		d1, d2 := p[key+"_y1_mm"].Sub(zeroPosition), p[key+"_y2_mm"].Sub(zeroPosition)
		if !d1.GreaterThan(t) || !d2.GreaterThan(d1) {
			fail("未放介质间距须大于片厚，恢复谐振后间距须增大")
		}
		delta := d2.Sub(d1)
		inverse := one.Sub(div(delta.Mul(d2).Mul(area), t.Mul(d1.Mul(s2).Add(delta.Mul(area)))))
		if !inverse.GreaterThan(zero) || !inverse.LessThan(one) {
			fail("几何读数不能得到有限且大于1的相对介电常数")
		}
		put(f, "ac_"+key+"_thickness_mean", t)
		put(f, "ac_"+key+"_diameter_mean", diam)
		put(f, "ac_"+key+"_area_m2", s2)
		put(f, "ac_"+key+"_d1_mm", d1)
		put(f, "ac_"+key+"_d2_mm", d2)
		put(f, "ac_"+key+"_relative", div(one, inverse))
	}
}
