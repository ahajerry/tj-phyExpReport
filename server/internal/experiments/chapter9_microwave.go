package experiments

import (
	"fmt"
	"math"
)

func microwaveIncreasing(a []D, label string) {
	for i := 1; i < len(a); i++ {
		if !a[i].GreaterThan(a[i-1]) {
			fail(label + "须严格递增")
		}
	}
}
func microwaveSin(a D) D        { return floatD(math.Sin(fl(a))) }
func microwaveCos(a D) D        { return floatD(math.Cos(fl(a))) }
func microwavePercent(a, b D) D { return div(a.Sub(b), b).Mul(n(100)) }
func microwaveInteger(v D, lo, hi int, label string) int {
	value := sodiumInteger(v, label)
	if value < lo || value > hi {
		fail(label + "超出允许范围")
	}
	return value
}

func microwaveAngle(x D, zeroAllowed bool) D {
	if x.IsNegative() || !x.LessThan(n(90)) || (!zeroAllowed && x.IsZero()) {
		fail("微波角度须在0至90度内，非零极小/峰角须严格为正")
	}
	return div(x.Mul(pi), n(180))
}
func microwaveSpectrometer(f map[string]string, d map[string][]D, p map[string]D) {
	ref := p["reference_wavelength_mm"]
	for i, x := range d["reflection_incidence_deg"] {
		microwaveAngle(x, false)
		microwaveAngle(d["reflection_left_deg"][i], false)
		microwaveAngle(d["reflection_right_deg"][i], false)
		if x.LessThan(n(30)) || x.GreaterThan(n(65)) {
			fail("反射入射角采用讲义30至65度范围")
		}
		avg := div(d["reflection_left_deg"][i].Add(d["reflection_right_deg"][i]), n(2))
		chapterRow(f, "mw_reflection_mean_deg", i, avg)
		chapterRow(f, "mw_reflection_difference_deg", i, avg.Sub(x))
	}
	microwaveIncreasing(d["slit_angle_deg"], "单缝角度幅值")
	for _, side := range []string{"left", "right"} {
		minimum := p["slit_"+side+"_min_deg"]
		r := microwaveAngle(minimum, false)
		if minimum.LessThan(d["slit_angle_deg"][0]) || minimum.GreaterThan(d["slit_angle_deg"][len(d["slit_angle_deg"])-1]) {
			fail("第一极小须在已测扫描角范围内")
		}
		wavelength := p["slit_width_mm"].Mul(microwaveSin(r))
		put(f, "mw_slit_"+side+"_wavelength_mm", wavelength)
		put(f, "mw_slit_"+side+"_error_pct", microwavePercent(wavelength, ref))
		for i, a := range d["slit_angle_deg"] {
			microwaveAngle(a, true)
			if d["slit_"+side+"_ua"][i].IsNegative() {
				fail("表头原始电流不能为负")
			}
		}
		coursePlot(f, "mw_slit_"+side+"_points", d["slit_angle_deg"], d["slit_"+side+"_ua"])
	}
	put(f, "mw_slit_mean_wavelength_mm", div(p["slit_width_mm"].Mul(microwaveSin(microwaveAngle(p["slit_left_min_deg"], false)).Add(microwaveSin(microwaveAngle(p["slit_right_min_deg"], false)))), n(2)))
	x, y := []D{}, []D{}
	microwaveIncreasing(d["polar_angle_deg"], "偏振角")
	for i, a := range d["polar_angle_deg"] {
		if a.IsNegative() || a.GreaterThan(n(90)) {
			fail("偏振角须0至90度")
		}
		c := sq(microwaveCos(div(a.Mul(pi), n(180))))
		x = append(x, c)
		if d["polar_current_ua"][i].IsNegative() {
			fail("偏振原始电流不能为负")
		}
		net := d["polar_current_ua"][i].Sub(p["polar_dark_ua"])
		y = append(y, net)
		chapterRow(f, "mw_polar_cos2", i, c)
		chapterRow(f, "mw_polar_net_ua", i, net)
	}
	fit := chapterLinear(f, "mw_polar", x, y)
	pos(fit.slope, "马吕斯拟合振幅")
	coursePlot(f, "mw_polar_angle_points", d["polar_angle_deg"], y)
	theory := []D{}
	for i := range d["polar_angle_deg"] {
		theory = append(theory, fit.slope.Mul(x[i]).Add(fit.intercept))
	}
	coursePlot(f, "mw_polar_angle_line", d["polar_angle_deg"], theory)
	for _, kind := range []string{"min", "max"} {
		values := d["michelson_"+kind+"_mm"]
		if len(values)%2 != 0 {
			fail("迈克尔逊逐差每类需偶数个连续同类极值")
		}
		direction := values[1].Sub(values[0])
		if direction.IsZero() {
			fail("极值位置不能重复")
		}
		for i := 1; i < len(values); i++ {
			if values[i].Sub(values[i-1]).Mul(direction).Sign() <= 0 {
				fail("极值位置须依采集顺序单调")
			}
		}
		m := len(values) / 2
		waves := []D{}
		for i := 0; i < m; i++ {
			delta := values[i+m].Sub(values[i]).Abs()
			w := div(delta.Mul(n(2)), n(m))
			waves = append(waves, w)
			chapterRow(f, "mw_michelson_"+kind+"_difference_mm", i, delta)
			chapterRow(f, "mw_michelson_"+kind+"_wavelength_mm", i, w)
		}
		avg := mean(waves)
		put(f, "mw_michelson_"+kind+"_mean_mm", avg)
		put(f, "mw_michelson_"+kind+"_u_mm", sem(waves))
		put(f, "mw_michelson_"+kind+"_error_pct", microwavePercent(avg, ref))
	}
	planes := map[int][]int{}
	for i, a := range d["bragg_normal_deg"] {
		microwaveAngle(a, false)
		code := microwaveInteger(d["bragg_plane"][i], 1, 3, "晶面代码")
		if d["bragg_current_ua"][i].IsNegative() {
			fail("晶体扫描原始电流不能为负")
		}
		planes[code] = append(planes[code], i)
	}
	if len(planes[1]) < 5 {
		fail("基础实验须包含至少5点(100)晶面扫描")
	}
	for code, indices := range planes {
		if len(indices) < 5 {
			fail("各晶面扫描至少5点")
		}
		angles, currents := []D{}, []D{}
		for _, i := range indices {
			angles = append(angles, d["bragg_normal_deg"][i])
			currents = append(currents, d["bragg_current_ua"][i])
		}
		microwaveIncreasing(angles, "各晶面法线入射角")
		coursePlot(f, fmt.Sprintf("mw_bragg_%02d_points", code), angles, currents)
	}
	for i, codeD := range d["bragg_peak_plane"] {
		code := microwaveInteger(codeD, 1, 3, "峰晶面代码")
		indices := planes[code]
		if len(indices) == 0 {
			fail("峰须有相同晶面实际扫描")
		}
		a := d["bragg_peak_normal_deg"][i]
		angle := microwaveAngle(a, false)
		if a.LessThan(d["bragg_normal_deg"][indices[0]]) || a.GreaterThan(d["bragg_normal_deg"][indices[len(indices)-1]]) {
			fail("识别峰角须位于对应扫描范围")
		}
		order := microwaveInteger(d["bragg_peak_order"][i], 1, 20, "衍射级数")
		spacing := div(p["lattice_constant_mm"], sqrt(n(code)))
		w := div(spacing.Mul(n(2)).Mul(microwaveCos(angle)), n(order))
		chapterRow(f, "mw_bragg_spacing_mm", i, spacing)
		chapterRow(f, "mw_bragg_wavelength_mm", i, w)
		chapterRow(f, "mw_bragg_error_pct", i, microwavePercent(w, ref))
	}
}
