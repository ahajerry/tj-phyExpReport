package experiments

import "math"

func digitalHolography(f map[string]string, d map[string][]D, p map[string]D) {
	lengths, paths := map[string]D{}, map[string]D{}
	for _, key := range []string{"object", "reference"} {
		for i, l := range d[key+"_segment_cm"] {
			pos(l, "实际路径段长度")
			index := pos(d[key+"_refractive_index"][i], "路径段折射率")
			lengths[key] = lengths[key].Add(l)
			paths[key] = paths[key].Add(l.Mul(index))
			chapterRow(f, "holo_"+key+"_segment_optical_cm", i, l.Mul(index))
		}
		put(f, "holo_"+key+"_length_cm", lengths[key])
		put(f, "holo_"+key+"_optical_cm", paths[key])
	}
	put(f, "holo_geometric_difference_cm", lengths["object"].Sub(lengths["reference"]))
	put(f, "holo_optical_difference_cm", paths["object"].Sub(paths["reference"]))
	put(f, "holo_optical_abs_cm", paths["object"].Sub(paths["reference"]).Abs())
	ox, oz, rx, rz := p["object_last_x_cm"], p["object_last_z_cm"], p["reference_last_x_cm"], p["reference_last_z_cm"]
	if !oz.IsNegative() || !rz.IsNegative() {
		fail("两束最后基准点须在CCD前方，按本坐标约定z为负")
	}
	on, rn := sqrt(sq(ox).Add(sq(oz))), sqrt(sq(rx).Add(sq(rz)))
	dot := fl(div(ox.Mul(rx).Add(oz.Mul(rz)), on.Mul(rn)))
	if dot > 1 {
		dot = 1
	}
	if dot < -1 {
		dot = -1
	}
	angle := floatD(math.Acos(dot) * 180 / math.Pi)
	put(f, "holo_beam_angle_deg", angle)
	// Both beams lie in the horizontal x-z plane; the CCD is the x-y plane.
	// Carrier uses the transverse direction-cosine difference, not a generic
	// 2 sin(theta/2) formula which assumes symmetric incidence.
	carrier := div(ox.Neg(), on).Sub(div(rx.Neg(), rn)).Abs()
	if !carrier.IsZero() {
		period := div(p["wavelength_nm"].Shift(-3), carrier)
		put(f, "holo_fringe_period_um", period)
		put(f, "holo_fringe_period_pixels", div(period, p["pixel_x_um"]))
		if period.LessThan(n(2).Mul(p["pixel_x_um"])) {
			f["holo_sampling_state"] = "横向载频超过奈奎斯特，存在混叠风险"
		} else {
			f["holo_sampling_state"] = "横向载频满足至少两像素每周期（仅采样必要条件）"
		}
	} else {
		f["holo_sampling_state"] = "横向载频为零，无离轴横向条纹"
	}
	for _, key := range []string{"crop_columns", "crop_rows"} {
		v := p[key]
		if !v.Equal(v.Truncate(0)) || v.GreaterThan(n(100000)) {
			fail("裁剪像素数须为正整数且不超过100000")
		}
	}
	window := p["median_window"]
	if !window.Equal(window.Truncate(0)) || window.IsNegative() || window.GreaterThan(n(99)) || (!window.IsZero() && !window.Mod(n(2)).Equal(one)) {
		fail("中值窗口须为0（未做）或1至99奇数")
	}
	if p["wiener_setting"].IsNegative() || p["wiener_setting"].GreaterThan(n(100)) {
		fail("维纳原始软件参数须在讲义0至100范围")
	}
	for _, axis := range []struct{ key, count string }{{"x", "crop_columns"}, {"y", "crop_rows"}} {
		step := div(p["wavelength_nm"].Mul(p["reconstruction_distance_m"]).Mul(n(1000)), p[axis.count].Mul(p["pixel_"+axis.key+"_um"]))
		put(f, "holo_reconstruction_"+axis.key+"_um", step)
		put(f, "holo_reconstruction_"+axis.key+"_fov_mm", step.Mul(p[axis.count]).Shift(-3))
		put(f, "holo_sensor_"+axis.key+"_fov_mm", p["pixel_"+axis.key+"_um"].Mul(p[axis.count]).Shift(-3))
	}
	put(f, "holo_distance_difference_m", p["reconstruction_distance_m"].Sub(p["recording_distance_m"]))
	for i, span := range d["fringe_span_pixels"] {
		pos(span, "条纹像素跨距")
		count := d["fringe_period_count"][i]
		if !count.Equal(count.Truncate(0)) || !count.GreaterThan(zero) {
			fail("条纹跨越周期数须正整数")
		}
		period := div(span, count)
		chapterRow(f, "holo_measured_period_pixels", i, period)
		chapterRow(f, "holo_measured_period_um", i, period.Mul(p["pixel_x_um"]))
	}
}
