package experiments

import (
	"fmt"
	"math"
	"strings"
)

func chapterStats(f map[string]string, key string, a []D, ub D) D {
	m := mean(a)
	ua := sem(a)
	put(f, key+"_ua", ua)
	put(f, key+"_ub", ub)
	pair(f, key+"_mean", key+"_u", m, hypot(ua, ub))
	return m
}
func chapterRPM(v D) D {
	pos(v, "转速")
	if v.GreaterThan(n(150)) {
		fail("旋转液体实验转速不能超过仪器 150 r/min 上限")
	}
	return div(n(2).Mul(pi).Mul(v), n(60))
}
func rotatingLiquid(f map[string]string, d map[string][]D, p map[string]D) {
	diameter := p["bucket_diameter_cm"].Shift(-2)
	heightG := []D{}
	for i, rpm := range d["height_rpm"] {
		omega := chapterRPM(rpm)
		delta := pos(d["height_difference_cm"][i], "液面高度差").Shift(-2)
		g := div(sq(omega).Mul(sq(diameter)), n(8).Mul(delta))
		heightG = append(heightG, g)
		chapterRow(f, "height_g", i, g)
	}
	gm := chapterStats(f, "height_g", heightG, zero)
	chapterError(f, "height_error_percent", gm, p["reference_g"])
	distance := pos(p["screen_height_mm"].Sub(p["liquid_height_mm"]), "屏幕与静止液面的高度差")
	x, y := []D{}, []D{}
	for i, rpm := range d["slope_rpm"] {
		chapterRPM(rpm)
		q := div(pos(d["spot_distance_mm"][i], "光点间距"), distance)
		tangent := div(q, one.Add(sqrt(one.Add(sq(q)))))
		x = append(x, sq(rpm))
		y = append(y, tangent)
		chapterRow(f, "slope_n_squared", i, sq(rpm))
		chapterRow(f, "slope_tan2theta", i, q)
		chapterRow(f, "slope_theta_deg", i, floatD(math.Atan(fl(q))*90/math.Pi))
		chapterRow(f, "slope_tan_theta", i, tangent)
	}
	fit := chapterLinear(f, "rotation", x, y)
	g := div(n(2).Mul(sq(pi)).Mul(diameter), n(3600).Mul(sqrt(n(2))).Mul(pos(fit.slope, "tanθ-n² 斜率")))
	pair(f, "slope_g", "slope_g_u", g, g.Mul(div(fit.slopeU, fit.slope)))
	chapterError(f, "slope_error_percent", g, p["reference_g"])
	actual, theory := []string{}, []string{}
	for i, rpm := range d["focus_rpm"] {
		omega := chapterRPM(rpm)
		measured := nonneg(d["focus_position_mm"][i], "焦点位置").Add(nonneg(d["focus_offset_mm"][i], "屏幕底端高度差"))
		pos(measured, "实测焦距")
		expected := div(p["reference_g"], n(2).Mul(sq(omega))).Shift(3)
		chapterRow(f, "focus_measured_mm", i, measured)
		chapterRow(f, "focus_theory_mm", i, expected)
		chapterError(f, fmt.Sprintf("focus_error_percent_%02d", i+1), measured, expected)
		actual = append(actual, point(rpm, measured))
		theory = append(theory, point(rpm, expected))
	}
	f["focus_points"] = strings.Join(actual, " ")
	f["focus_theory_points"] = strings.Join(theory, " ")
	viscosities := []D{}
	wireRadius := p["wire_radius_mm"].Shift(-3)
	wireLength := p["wire_length_cm"].Shift(-2)
	modulus := p["wire_modulus_gpa"].Shift(9)
	for i, theta := range d["twist_deg"] {
		theta = div(pos(theta, "张丝扭转角").Mul(pi), n(180))
		speeds := []D{d["viscosity_rpm_1"][i], d["viscosity_rpm_2"][i], d["viscosity_rpm_3"][i]}
		for _, v := range speeds {
			chapterRPM(v)
		}
		rpm := mean(speeds)
		omega := chapterRPM(rpm)
		r1 := pos(d["bucket_radius_mm"][i], "圆桶半径").Shift(-3)
		r2 := pos(d["cylinder_radius_mm"][i], "圆柱半径").Shift(-3)
		diff := pos(sq(r1).Sub(sq(r2)), "圆桶与圆柱半径平方差")
		length := pos(d["immersed_length_mm"][i], "浸入深度").Shift(-3)
		gap := pos(d["bottom_gap_mm"][i], "底面间距").Shift(-3)
		side := div(n(4).Mul(length).Mul(sq(r1)).Mul(sq(r2)), diff)
		bottom := div(sq(sq(r2)), n(2).Mul(gap))
		eta := div(modulus.Mul(sq(sq(wireRadius))).Mul(theta), n(2).Mul(wireLength).Mul(omega).Mul(side.Add(bottom)))
		viscosities = append(viscosities, eta)
		chapterRow(f, "viscosity_rpm_mean", i, rpm)
		chapterRow(f, "viscosity_pas", i, eta)
		chapterRow(f, "bottom_drag_fraction", i, div(bottom, side.Add(bottom)))
	}
	eta := chapterStats(f, "viscosity", viscosities, zero)
	chapterError(f, "viscosity_error_percent", eta, p["reference_viscosity_pas"])
}

func surfaceTension(f map[string]string, d map[string][]D, p map[string]D) {
	t := p["water_temperature_c"]
	if t.GreaterThan(n(60)) {
		fail("水表面张力经验式只适用于 10–60°C")
	}
	reference := dec("75.796").Sub(dec("0.145").Mul(t)).Sub(dec("0.00024").Mul(sq(t)))
	put(f, "water_reference_sigma", reference)
	outer, inner := mean(d["ring_outer_mm"]), mean(d["ring_inner_mm"])
	for i, v := range d["ring_outer_mm"] {
		pos(d["ring_inner_mm"][i], "吊环内径")
		if !v.GreaterThan(d["ring_inner_mm"][i]) {
			fail("吊环外径须大于内径")
		}
	}
	radius := div(outer.Add(inner), n(4)).Shift(-3)
	wall := div(outer.Sub(inner), n(4)).Shift(-3)
	sensitivity := div(p["calibration_mass_g"].Mul(p["gravity_ms2"]), p["calibration_reading"])
	pull := mean(d["ring_pull_reading"])
	for _, v := range d["ring_pull_reading"] {
		if !v.GreaterThan(p["ring_weight_reading"]) {
			fail("拉脱示数须大于吊环在空气中的示数")
		}
	}
	net := sensitivity.Mul(pull.Sub(p["ring_weight_reading"])).Shift(-3)
	correctionC := dec("0.04534").Sub(dec("1.679").Mul(div(wall, radius)))
	radicand := div(dec("0.09075").Mul(net), pi.Mul(sq(pi)).Mul(radius.Mul(sq(radius))).Mul(p["liquid_density_kg_m3"])).Add(correctionC)
	factor := dec("0.7250").Add(sqrt(nonneg(radicand, "吊环修正因子根号项")))
	sigma := div(net.Mul(factor), n(4).Mul(pi).Mul(radius)).Shift(3)
	diameterB := div(dec("0.02"), sqrt(n(3)))
	outerU := hypot(sem(d["ring_outer_mm"]), diameterB)
	innerU := hypot(sem(d["ring_inner_mm"]), diameterB)
	radiusU := div(hypot(outerU, innerU), n(4)).Shift(-3)
	pullU := hypot(sem(d["ring_pull_reading"]), div(dec("0.5"), sqrt(n(3))))
	// Calibration and ring-weight readings are single observations: u=0.5,
	// without dividing by sqrt(3), as prescribed on course page 11.
	netU := hypot(sensitivity.Mul(pullU), sensitivity.Mul(dec("0.5")), div(net.Shift(3), p["calibration_reading"]).Mul(dec("0.5"))).Shift(-3)
	sigmaU := sigma.Mul(hypot(div(netU, net), div(radiusU, radius)))
	pair(f, "ring_sigma", "ring_sigma_u", sigma, sigmaU)
	for key, v := range map[string]D{"ring_outer_mean": outer, "ring_inner_mean": inner, "ring_radius_mm": radius.Shift(3), "ring_wall_mm": wall.Shift(3), "ring_sensitivity": sensitivity, "ring_net_mn": net.Shift(3), "ring_net_u_mn": netU.Shift(3), "ring_radius_u_mm": radiusU.Shift(3), "ring_pull_mean": pull, "ring_pull_u": pullU, "ring_outer_u": outerU, "ring_inner_u": innerU, "ring_correction": factor} {
		put(f, key, v)
	}
	chapterError(f, "ring_error_percent", sigma, reference)
	ub := div(dec("0.5"), sqrt(n(3)))
	for _, method := range []string{"bubble", "pendant", "sessile"} {
		a := d[method+"_sigma_mn_m"]
		if len(a) == 0 {
			continue
		}
		for _, v := range a {
			pos(v, "表面张力仪器读数")
		}
		m := chapterStats(f, method, a, ub)
		chapterError(f, method+"_error_percent", m, reference)
	}
	for _, v := range d["sessile_angle_deg"] {
		if v.IsNegative() || v.GreaterThan(n(180)) {
			fail("接触角须在 0–180°")
		}
	}
	if len(d["sessile_angle_deg"]) > 0 {
		chapterStats(f, "sessile_angle", d["sessile_angle_deg"], zero)
	}
	rotor := []D{}
	if p["density_difference_kg_m3"].GreaterThan(p["liquid_density_kg_m3"]) {
		fail("旋转滴密度差不能大于液体密度")
	}
	for i, rpx := range d["rotor_radius_px"] {
		pos(rpx, "圆柱半径像素")
		lengthPx := pos(d["rotor_length_px"][i], "气泡总长像素")
		aspect := div(lengthPx, n(2).Mul(rpx))
		if !aspect.GreaterThan(n(4)) {
			fail("Vonnegut 近似要求气泡长径比大于 4，请使用完整轮廓分析")
		}
		scale := div(pos(d["scale_length_mm"][i], "标尺长度"), pos(d["scale_pixels"][i], "标尺像素数"))
		radius := rpx.Mul(scale).Shift(-3)
		omega := div(n(2).Mul(pi).Mul(pos(d["rotor_rpm"][i], "旋转滴转速")), n(60))
		sigma := div(p["density_difference_kg_m3"].Mul(sq(omega)).Mul(radius.Mul(sq(radius))), n(4)).Shift(3)
		rotor = append(rotor, sigma)
		chapterRow(f, "rotor_radius_mm", i, radius.Shift(3))
		chapterRow(f, "rotor_aspect", i, aspect)
		chapterRow(f, "rotor_sigma", i, sigma)
	}
	m := chapterStats(f, "rotor", rotor, zero)
	chapterError(f, "rotor_error_percent", m, reference)
	for i, force := range d["plate_force_mn"] {
		sigma := div(pos(force, "净表面拉力"), pos(d["plate_perimeter_mm"][i], "润湿周长")).Mul(n(1000))
		chapterRow(f, "plate_sigma", i, sigma)
	}
	for i, pressure := range d["drop_pressure_pa"] {
		sigma := div(pos(pressure, "液滴最大压差").Mul(pos(d["drop_radius_mm"][i], "毛细管半径")), n(2))
		chapterRow(f, "drop_sigma", i, sigma)
	}
}

func chapterOrder(v D) D {
	if !v.IsPositive() || !v.Equal(v.Truncate(0)) || v.GreaterThan(n(10)) {
		fail("衍射级次须为 1–10 正整数")
	}
	return v
}
func chapterSinAngle(v D) D {
	if !v.IsPositive() || !v.LessThan(n(90)) {
		fail("衍射角 θ 须在 0–90° 开区间")
	}
	return floatD(math.Sin(fl(v) * math.Pi / 180))
}
func xrayDiffraction(f map[string]string, d map[string][]D, p map[string]D) {
	alpha, beta, lif := []D{}, []D{}, []D{}
	for i, order := range d["nacl_order"] {
		chapterOrder(order)
		for j := 0; j < i; j++ {
			if order.Equal(d["nacl_order"][j]) {
				fail("NaCl 衍射级次不能重复")
			}
		}
		a := div(p["nacl_lattice_pm"].Mul(chapterSinAngle(d["nacl_alpha_deg"][i])), order)
		b := div(p["nacl_lattice_pm"].Mul(chapterSinAngle(d["nacl_beta_deg"][i])), order)
		alpha = append(alpha, a)
		beta = append(beta, b)
		chapterRow(f, "nacl_alpha_pm", i, a)
		chapterRow(f, "nacl_beta_pm", i, b)
	}
	for key, a := range map[string][]D{"alpha": alpha, "beta": beta} {
		m := chapterStats(f, key, a, zero)
		chapterError(f, key+"_error_percent", m, p[key+"_reference_pm"])
	}
	for i, order := range d["lif_order"] {
		for j := 0; j < i; j++ {
			if order.Equal(d["lif_order"][j]) {
				fail("LiF 衍射级次不能重复")
			}
		}
		spacing := div(chapterOrder(order).Mul(p["alpha_reference_pm"]), n(2).Mul(chapterSinAngle(d["lif_alpha_deg"][i])))
		lif = append(lif, spacing)
		chapterRow(f, "lif_spacing_pm", i, spacing)
	}
	chapterStats(f, "lif_spacing", lif, zero)
	for _, method := range []string{"bare", "zr"} {
		x, rates := d[method+"_thickness_mm"], d[method+"_rate_s"]
		if !x[0].IsZero() {
			fail("每组吸收测量首行必须为零厚度基线")
		}
		baseline := pos(rates[0], "零厚度计数率")
		y := []D{}
		for i, thickness := range x {
			nonneg(thickness, "铝片厚度")
			if i > 0 && !thickness.GreaterThan(x[i-1]) {
				fail("吸收数据厚度须严格递增")
			}
			transmission := div(pos(rates[i], "计数率"), baseline)
			logT := floatD(math.Log(fl(transmission)))
			y = append(y, logT)
			chapterRow(f, method+"_transmission", i, transmission)
			chapterRow(f, method+"_log_t", i, logT)
			if i > 0 {
				chapterRow(f, method+"_mu_mm_inv", i, div(logT.Neg(), thickness))
			}
		}
		fit := chapterLinear(f, method, x, y)
		put(f, method+"_mu_fit_mm_inv", fit.slope.Neg())
		put(f, method+"_mu_fit_cm_inv", fit.slope.Neg().Mul(n(10)))
	}
}

func photoelectric(f map[string]string, d map[string][]D, p map[string]D) {
	for i, v := range d["iv_voltage_v"] {
		if v.LessThan(n(-1)) || v.GreaterThan(n(50)) {
			fail("伏安电压应在仪器 −1 至 50 V 范围")
		}
		if i > 0 && !v.GreaterThan(d["iv_voltage_v"][i-1]) {
			fail("伏安扫描电压须严格递增")
		}
	}
	for _, wave := range []string{"365", "404", "435", "546", "577"} {
		pts := []string{}
		for i, current := range d["iv_current_"+wave] {
			pts = append(pts, point(d["iv_voltage_v"][i], current))
		}
		f["iv_"+wave+"_points"] = strings.Join(pts, " ")
	}
	for _, method := range []string{"aperture", "distance"} {
		x, y := []D{}, d[method+"_current"]
		raw := []string{}
		for i, v := range d[method+"_mm"] {
			pos(v, method)
			for j := 0; j < i; j++ {
				if v.Equal(d[method+"_mm"][j]) {
					fail("光阑或距离不能重复")
				}
			}
			transformed := sq(v)
			if method == "distance" {
				transformed = div(one, transformed)
			}
			x = append(x, transformed)
			raw = append(raw, point(v, y[i]))
			chapterRow(f, method+"_x", i, transformed)
		}
		chapterLinear(f, method, x, y)
		f[method+"_raw_points"] = strings.Join(raw, " ")
	}
	frequency, voltage := []D{}, []D{}
	for i, wavelength := range d["cutoff_wavelength_nm"] {
		pos(wavelength, "滤片波长")
		for j := 0; j < i; j++ {
			if wavelength.Equal(d["cutoff_wavelength_nm"][j]) {
				fail("截止电压拟合波长不能重复")
			}
		}
		nu := div(dec("2997.92458"), wavelength)
		u := d["cutoff_voltage_v"][i].Abs()
		frequency = append(frequency, nu)
		voltage = append(voltage, u)
		chapterRow(f, "frequency_14hz", i, nu)
		chapterRow(f, "cutoff_magnitude_v", i, u)
	}
	fit := chapterLinear(f, "cutoff", frequency, voltage)
	pos(fit.slope, "截止电压—频率斜率")
	h := dec("1.602e-33").Mul(fit.slope)
	pair(f, "planck_h", "planck_h_u", h, dec("1.602e-33").Mul(fit.slopeU))
	put(f, "planck_relative_error_percent", div(h.Sub(dec("6.626e-34")), dec("6.626e-34")).Mul(n(100)))
	put(f, "apparent_work_ev", fit.intercept.Neg())
	put(f, "apparent_threshold_hz", div(fit.intercept.Neg(), fit.slope).Shift(14))
}
