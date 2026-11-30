package experiments

import "fmt"

func thermalRadiation(f map[string]string, d map[string][]D, p map[string]D) {
	if p["temperature_distance_m"].GreaterThan(dec("0.6")) {
		fail("固定探测距离超过60cm导轨范围")
	}
	courseTemp(p["distance_temperature_c"], n(100))
	courseTemp(p["scan_temperature_c"], n(100))
	ts := d["radiation_temperature_k"]
	courseUnique(ts, "辐射体温度")
	fourth, wavelength := []D{}, []D{}
	for i, t := range ts {
		pos(t, "绝对温度K")
		if t.GreaterThan(dec("373.15")) {
			fail("辐射体温度超过讲义100℃上限；温度组单位为K")
		}
		t4 := sq(sq(t))
		scaled := t4.Shift(-8)
		peak := div(dec("2897.8"), t)
		chapterRow(f, "radiation_t4", i, t4)
		chapterRow(f, "radiation_exitance_w_m2", i, t4.Mul(dec("5.673e-8")))
		chapterRow(f, "radiation_peak_um", i, peak)
		fourth = append(fourth, scaled)
		wavelength = append(wavelength, peak)
		black := d["temperature_black_v"][i]
		if black.IsZero() {
			fail("黑面输出为零，不能计算相对表面信号比")
		}
		for _, surface := range []string{"smooth", "rough"} {
			ratio := div(d["temperature_"+surface+"_v"][i], black)
			chapterRow(f, "radiation_"+surface+"_ratio", i, ratio)
			for _, target := range []int{60, 70, 80} {
				if t.Sub(n(target).Add(dec("273.15"))).Abs().LessThanOrEqual(dec("0.05")) {
					key := fmt.Sprintf("radiation_%s_ratio_%d", surface, target)
					if _, exists := f[key]; exists {
						fail("同一目标温度附近有重复点，请明确用于60/70/80℃比较的实测温度")
					}
					put(f, key, ratio)
					put(f, fmt.Sprintf("radiation_target_%d_k", target), t)
				}
			}
		}
	}
	for _, surface := range []string{"black", "smooth", "rough"} {
		values := d["temperature_"+surface+"_v"]
		coursePlot(f, "ir_temperature_"+surface+"_points", ts, values)
		coursePlot(f, "ir_wien_"+surface+"_points", wavelength, values)
		chapterLinear(f, "ir_fourth_"+surface, fourth, values)
	}
	distances, inverse := []D{}, []D{}
	courseUnique(d["rail_position_m"], "导轨位置")
	for i, r := range d["rail_position_m"] {
		distance := pos(r.Sub(p["rail_zero_m"]), "相对零点的实际距离S")
		if distance.GreaterThan(dec("0.6")) {
			fail("实际距离超过60cm导轨范围")
		}
		inv := div(one, sq(distance))
		distances = append(distances, distance)
		inverse = append(inverse, inv)
		chapterRow(f, "radiation_distance_m", i, distance)
		chapterRow(f, "radiation_inverse_m2", i, inv)
	}
	for _, surface := range []string{"black", "smooth", "rough"} {
		coursePlot(f, "ir_distance_"+surface+"_points", distances, d["distance_"+surface+"_v"])
		chapterLinear(f, "ir_inverse_"+surface, inverse, d["distance_"+surface+"_v"])
	}
	if len(d["scan_voltage_v"]) > 0 {
		lo, hi := d["scan_voltage_v"][0], d["scan_voltage_v"][0]
		for i, v := range d["scan_voltage_v"] {
			for j := 0; j < i; j++ {
				if d["scan_x_mm"][i].Equal(d["scan_x_mm"][j]) && d["scan_y_mm"][i].Equal(d["scan_y_mm"][j]) {
					fail("红外扫描坐标不能重复")
				}
			}
			if v.LessThan(lo) {
				lo = v
			}
			if v.GreaterThan(hi) {
				hi = v
			}
		}
		put(f, "ir_scan_min_v", lo)
		put(f, "ir_scan_max_v", hi)
		for i, v := range d["scan_voltage_v"] {
			normalized := dec("0.5")
			if !hi.Equal(lo) {
				normalized = div(v.Sub(lo), hi.Sub(lo))
			}
			chapterRow(f, "ir_scan_normalized", i, normalized)
		}
	}
}
