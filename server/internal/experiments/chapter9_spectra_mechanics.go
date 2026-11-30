package experiments

import (
	"math"
	"strings"
)

func opticalSpectrum(f map[string]string, d map[string][]D, p map[string]D) {
	for _, key := range []string{"mercury", "led"} {
		wavelength, intensity := d[key+"_wavelength_nm"], d[key+"_intensity"]
		peak := 0
		pts := []string{}
		for i, v := range wavelength {
			pos(v, "谱线波长")
			nonneg(intensity[i], "谱线强度")
			if i > 0 && !v.GreaterThan(wavelength[i-1]) {
				fail("扫描波长须严格递增")
			}
			if intensity[i].GreaterThan(intensity[peak]) {
				peak = i
			}
			pts = append(pts, point(v, intensity[i]))
		}
		pos(intensity[peak], "谱线峰值强度")
		if peak == 0 || peak == len(wavelength)-1 {
			fail("扫描区间必须覆盖谱线峰值两侧")
		}
		half := div(intensity[peak], n(2))
		left, right := zero, zero
		hasLeft, hasRight := false, false
		cross := func(i int) D {
			return wavelength[i].Add(div(half.Sub(intensity[i]).Mul(wavelength[i+1].Sub(wavelength[i])), intensity[i+1].Sub(intensity[i])))
		}
		for i := peak - 1; i >= 0; i-- {
			if intensity[i].LessThanOrEqual(half) && intensity[i+1].GreaterThan(half) {
				left = cross(i)
				hasLeft = true
				break
			}
		}
		for i := peak; i < len(wavelength)-1; i++ {
			if intensity[i].GreaterThan(half) && intensity[i+1].LessThanOrEqual(half) {
				right = cross(i)
				hasRight = true
				break
			}
		}
		if !hasLeft || !hasRight {
			fail("扫描数据未覆盖完整半高宽，不能外推")
		}
		width := pos(right.Sub(left), "半高宽")
		for suffix, v := range map[string]D{"peak_nm": wavelength[peak], "peak_intensity": intensity[peak], "left_nm": left, "right_nm": right, "fwhm_nm": width, "coherence_um": div(sq(wavelength[peak]), width).Shift(-3)} {
			put(f, key+"_"+suffix, v)
		}
		f[key+"_points"] = strings.Join(pts, " ")
		f[key+"_half_line"] = point(left, half) + " " + point(right, half)
	}
	x, y, lines := []D{}, []D{}, []string{}
	for i, upper := range d["balmer_n"] {
		if !upper.Equal(upper.Truncate(0)) || upper.LessThan(n(3)) || upper.GreaterThan(n(100)) {
			fail("巴尔末上能级须为 3–100 整数")
		}
		for j := 0; j < i; j++ {
			if upper.Equal(d["balmer_n"][j]) {
				fail("巴尔末上能级不能重复")
			}
		}
		wavelength := pos(d["balmer_wavelength_nm"][i], "巴尔末波长")
		intensity := nonneg(d["balmer_intensity"][i], "谱线强度")
		xx := div(one, n(4)).Sub(div(one, sq(upper)))
		yy := div(dec("1e9"), wavelength)
		x = append(x, xx)
		y = append(y, yy)
		chapterRow(f, "balmer_x", i, xx)
		chapterRow(f, "balmer_wavenumber", i, yy)
		chapterRow(f, "balmer_rydberg", i, div(yy, xx))
		lines = append(lines, point(wavelength, zero), point(wavelength, intensity), point(wavelength, zero))
	}
	fit := chapterLinear(f, "rydberg", x, y)
	pos(fit.slope, "里德伯拟合斜率")
	pair(f, "rydberg_result", "rydberg_u", fit.slope, fit.slopeU)
	chapterError(f, "rydberg_error_percent", fit.slope, p["reference_rydberg_m_inv"])
	f["balmer_lines"] = strings.Join(lines, " ")
	for i, h := range d["isotope_h_nm"] {
		deuterium := pos(d["isotope_d_nm"][i], "氘谱线波长")
		q := div(pos(h, "氢谱线波长"), deuterium)
		massRatio := d["nuclear_mass_ratio"][i]
		if !q.GreaterThan(one) || !massRatio.GreaterThan(q) {
			fail("同位素波长应满足 λH>λD，且核质量比大于波长比")
		}
		ratio := div(one.Sub(div(q, massRatio)), q.Sub(one))
		chapterRow(f, "isotope_shift_nm", i, h.Sub(deuterium))
		chapterRow(f, "proton_electron_ratio", i, ratio)
	}
}

func trifilarPendulum(f map[string]string, d map[string][]D, p map[string]D) {
	means := map[string]D{}
	for _, key := range []string{"suspension_diameter_cm", "vertical_height_cm", "lower_side_cm", "upper_side_cm", "ring_inner_cm", "ring_outer_cm", "disk_diameter_cm", "cylinder_diameter_cm", "groove_diameter_cm"} {
		for _, v := range d[key] {
			pos(v, key)
		}
		means[key] = mean(d[key]).Shift(-2)
		put(f, key+"_mean", means[key].Shift(2))
	}
	if !means["ring_outer_cm"].GreaterThan(means["ring_inner_cm"]) {
		fail("圆环外径须大于内径")
	}
	shift := div(pos(means["groove_diameter_cm"].Sub(means["cylinder_diameter_cm"]), "槽直径减圆柱直径"), n(2))
	lower, upper := div(means["lower_side_cm"], sqrt(n(3))), div(means["upper_side_cm"], sqrt(n(3)))
	factor := div(p["gravity_ms2"].Mul(lower).Mul(upper), n(4).Mul(sq(pi)).Mul(means["vertical_height_cm"]))
	put(f, "lower_radius_cm", lower.Shift(2))
	put(f, "upper_radius_cm", upper.Shift(2))
	put(f, "cylinder_offset_cm", shift.Shift(2))
	mass0 := p["mass_empty_g"].Shift(-3)
	periods, periodU, totals := map[string]D{}, map[string]D{}, map[string]D{}
	for _, key := range []string{"empty", "ring", "pair", "disk"} {
		cycles := p["cycles_"+key]
		if !cycles.Equal(cycles.Truncate(0)) || cycles.GreaterThan(n(10000)) {
			fail("累计周期数须为 1–10000 整数")
		}
		raw := d["time_"+key]
		for i, v := range raw {
			pos(v, "累计计时")
			chapterRow(f, "period_"+key, i, div(v, cycles))
		}
		periods[key] = div(mean(raw), cycles)
		periodU[key] = div(sem(raw), cycles)
		put(f, "period_"+key+"_mean", periods[key])
		put(f, "period_"+key+"_u", periodU[key])
		mass := mass0
		if key != "empty" {
			mass = mass.Add(p["mass_"+key+"_g"].Shift(-3))
		}
		totals[key] = factor.Mul(mass).Mul(sq(periods[key]))
		put(f, "total_inertia_"+key, totals[key])
	}
	theories := map[string]D{
		"empty": div(mass0.Mul(sq(means["suspension_diameter_cm"])), n(8)),
		"ring":  div(p["mass_ring_g"].Shift(-3).Mul(sq(means["ring_inner_cm"]).Add(sq(means["ring_outer_cm"]))), n(8)),
		"disk":  div(p["mass_disk_g"].Shift(-3).Mul(sq(means["disk_diameter_cm"])), n(8)),
		"pair":  p["mass_pair_g"].Shift(-3).Mul(div(sq(means["cylinder_diameter_cm"]), n(8)).Add(sq(shift))),
	}
	u0 := n(2).Mul(factor).Mul(mass0).Mul(periods["empty"]).Mul(periodU["empty"])
	for _, key := range []string{"empty", "ring", "pair", "disk"} {
		measured, u := totals[key], u0
		if key != "empty" {
			measured = pos(measured.Sub(totals["empty"]), "扣除悬盘后的转动惯量")
			u = hypot(u0, n(2).Mul(factor).Mul(mass0.Add(p["mass_"+key+"_g"].Shift(-3))).Mul(periods[key]).Mul(periodU[key]))
		}
		pair(f, "inertia_"+key, "inertia_"+key+"_u", measured, u)
		put(f, "theory_"+key, theories[key])
		chapterError(f, "inertia_"+key+"_error_percent", measured, theories[key])
	}
}

func chapterAngleDifference(a, b D) D {
	if a.IsNegative() || a.GreaterThan(n(360)) || b.IsNegative() || b.GreaterThan(n(360)) {
		fail("游标读数须在 0–360°")
	}
	v := a.Sub(b).Abs()
	if v.GreaterThan(n(180)) {
		v = n(360).Sub(v)
	}
	return v
}

func cauchyDispersion(f map[string]string, d map[string][]D, p map[string]D) {
	apex := []D{}
	for i, v := range d["apex_1_deg"] {
		alpha := div(chapterAngleDifference(v, d["apex_2_deg"][i]).Add(chapterAngleDifference(d["apex_1p_deg"][i], d["apex_2p_deg"][i])), n(2))
		a := pos(n(180).Sub(alpha), "棱镜顶角")
		if !a.LessThan(n(180)) {
			fail("棱镜顶角须小于 180°")
		}
		apex = append(apex, a)
		chapterRow(f, "apex_alpha", i, alpha)
		chapterRow(f, "apex_value", i, a)
	}
	a := mean(apex)
	uReading := div(p["vernier_error_arcmin"], n(60).Mul(sqrt(n(3))))
	uA := hypot(sem(apex), uReading)
	pair(f, "apex_mean", "apex_u", a, uA)
	ar := fl(a) * math.Pi / 180
	sinHalf, cosHalf := floatD(math.Sin(ar/2)), floatD(math.Cos(ar/2))
	x, y := []D{}, []D{}
	minimum, maximum := d["wavelength_nm"][0], d["wavelength_nm"][0]
	for i, wavelength := range d["wavelength_nm"] {
		pos(wavelength, "谱线波长")
		for j := 0; j < i; j++ {
			if wavelength.Equal(d["wavelength_nm"][j]) {
				fail("科希拟合波长不能重复")
			}
		}
		delta := div(chapterAngleDifference(d["line_1_deg"][i], d["initial_1_deg"][i]).Add(chapterAngleDifference(d["line_2_deg"][i], d["initial_2_deg"][i])), n(2))
		if !delta.IsPositive() || !a.Add(delta).LessThan(n(180)) {
			fail("最小偏向角须正，且与顶角之和小于 180°")
		}
		total := fl(a.Add(delta)) * math.Pi / 360
		nIndex := div(floatD(math.Sin(total)), sinHalf)
		if !nIndex.GreaterThan(one) {
			fail("本实验棱镜折射率须大于 1")
		}
		sensitivityDelta := div(floatD(math.Cos(total)), n(2).Mul(sinHalf))
		sensitivityA := sensitivityDelta.Sub(div(nIndex.Mul(cosHalf), n(2).Mul(sinHalf)))
		uncertainty := hypot(sensitivityA.Mul(uA), sensitivityDelta.Mul(uReading)).Mul(div(pi, n(180)))
		xx := div(one, sq(wavelength.Shift(-3)))
		x = append(x, xx)
		y = append(y, nIndex)
		chapterRow(f, "minimum_deviation_deg", i, delta)
		chapterRow(f, "refractive_index", i, nIndex)
		chapterRow(f, "refractive_index_u", i, uncertainty)
		chapterRow(f, "inverse_lambda_um2", i, xx)
		if wavelength.LessThan(minimum) {
			minimum = wavelength
		}
		if wavelength.GreaterThan(maximum) {
			maximum = wavelength
		}
	}
	// Center x=1/lambda_um^2 before solving the three-parameter normal system.
	xm := mean(x)
	matrix := make([][]D, 3)
	for i := 0; i < 3; i++ {
		matrix[i] = make([]D, 7)
		matrix[i][3+i] = one
	}
	for i, v := range x {
		z := v.Sub(xm)
		basis := []D{one, z, sq(z)}
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				matrix[r][c] = matrix[r][c].Add(basis[r].Mul(basis[c]))
			}
			matrix[r][6] = matrix[r][6].Add(basis[r].Mul(y[i]))
		}
	}
	for col := 0; col < 3; col++ {
		pivot := col
		for row := col + 1; row < 3; row++ {
			if matrix[row][col].Abs().GreaterThan(matrix[pivot][col].Abs()) {
				pivot = row
			}
		}
		matrix[col], matrix[pivot] = matrix[pivot], matrix[col]
		pos(matrix[col][col].Abs(), "科希拟合独立自变量")
		scale := matrix[col][col]
		for j := 0; j < 7; j++ {
			matrix[col][j] = div(matrix[col][j], scale)
		}
		for row := 0; row < 3; row++ {
			if row == col {
				continue
			}
			factor := matrix[row][col]
			for j := 0; j < 7; j++ {
				matrix[row][j] = matrix[row][j].Sub(factor.Mul(matrix[col][j]))
			}
		}
	}
	q0, q1, q2 := matrix[0][6], matrix[1][6], matrix[2][6]
	aa := q0.Sub(q1.Mul(xm)).Add(q2.Mul(sq(xm)))
	bb := q1.Sub(n(2).Mul(q2).Mul(xm))
	cc := q2
	predict := func(lambda D) D { xx := div(one, sq(lambda.Shift(-3))); return aa.Add(bb.Mul(xx)).Add(cc.Mul(sq(xx))) }
	sse, syy, ym := zero, zero, mean(y)
	pts := []string{}
	for i, v := range y {
		predicted := predict(d["wavelength_nm"][i])
		sse = sse.Add(sq(v.Sub(predicted)))
		syy = syy.Add(sq(v.Sub(ym)))
		chapterRow(f, "fitted_index", i, predicted)
		chapterRow(f, "index_residual", i, v.Sub(predicted))
		pts = append(pts, point(d["wavelength_nm"][i], v))
		lambda := d["wavelength_nm"][i].Shift(-3)
		derivative := div(n(-2).Mul(bb), lambda.Mul(sq(lambda))).Add(div(n(-4).Mul(cc), lambda.Mul(sq(sq(lambda))))).Shift(-3)
		chapterRow(f, "dispersion_per_nm", i, derivative)
	}
	variance := div(sse, n(len(x)-3))
	for key, vector := range map[string][]D{"a": {one, xm.Neg(), sq(xm)}, "b": {zero, one, n(-2).Mul(xm)}, "c": {zero, zero, one}} {
		factor := zero
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				factor = factor.Add(vector[r].Mul(matrix[r][3+c]).Mul(vector[c]))
			}
		}
		put(f, "cauchy_"+key+"_u", sqrt(nonneg(variance.Mul(factor), "拟合系数方差")))
	}
	put(f, "cauchy_a", aa)
	put(f, "cauchy_b", bb)
	put(f, "cauchy_c", cc)
	if syy.IsZero() {
		f["cauchy_r2"] = "1"
	} else {
		put(f, "cauchy_r2", one.Sub(div(sse, syy)))
	}
	curve := []string{}
	for i := 0; i <= 100; i++ {
		lambda := minimum.Add(div(maximum.Sub(minimum).Mul(n(i)), n(100)))
		curve = append(curve, point(lambda, predict(lambda)))
	}
	f["dispersion_points"] = strings.Join(pts, " ")
	f["dispersion_curve"] = strings.Join(curve, " ")
}
