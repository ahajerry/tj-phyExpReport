package experiments

import "fmt"

func liquidCrossing(f map[string]string, key string, x, y []D, target D) {
	values := []D{}
	descending := true
	for i, v := range y {
		if v.Equal(target) {
			values = append(values, x[i])
			if (i > 0 && !y[i-1].GreaterThan(target)) || (i < len(y)-1 && !y[i+1].LessThan(target)) {
				descending = false
			}
		}
		if i > 0 && y[i-1].GreaterThan(target) && v.LessThan(target) {
			values = append(values, x[i-1].Add(div(y[i-1].Sub(target), y[i-1].Sub(v)).Mul(x[i].Sub(x[i-1]))))
		}
		if i > 0 && y[i-1].LessThan(target) && v.GreaterThan(target) {
			values = append(values, x[i-1])
			descending = false
		}
	}
	if len(values) == 1 && descending {
		put(f, key, values[0])
		f[key+"_state"] = "唯一下降交叉/实测阈值点"
	} else if len(values) == 0 {
		f[key+"_state"] = "测量范围内未确定，不外插"
	} else {
		f[key+"_state"] = "并非唯一下降交叉，需复测辨识"
	}
}
func liquidCrystal(f map[string]string, d map[string][]D, p map[string]D) {
	microwaveIncreasing(d["eo_voltage_v"], "电光扫描电压")
	if !d["eo_voltage_v"][0].IsZero() {
		fail("电光扫描须包含0V校准基准")
	}
	means := []D{}
	for i, v := range d["eo_voltage_v"] {
		if v.IsNegative() || v.GreaterThan(n(6)) {
			fail("电光特性电压采用讲义0至6V范围")
		}
		a := []D{}
		for trial := 1; trial <= 3; trial++ {
			a = append(a, nonneg(d[fmt.Sprintf("eo_transmission_%d", trial)][i], "相对透过率"))
		}
		avg := mean(a)
		means = append(means, avg)
		chapterRow(f, "lc_eo_mean_pct", i, avg)
		chapterRow(f, "lc_eo_u_pct", i, sem(a))
	}
	coursePlot(f, "lc_eo_points", d["eo_voltage_v"], means)
	liquidCrossing(f, "lc_threshold_v", d["eo_voltage_v"], means, n(90))
	liquidCrossing(f, "lc_cutoff_v", d["eo_voltage_v"], means, n(10))
	if p["response_voltage_v"].GreaterThan(dec("7.6")) || p["matrix_voltage_v"].GreaterThan(dec("7.6")) {
		fail("实际驱动电压超过装置7.60V上限")
	}
	span := pos(p["response_high_mv"].Sub(p["response_low_mv"]), "光功率信号高低平台差")
	put(f, "lc_response_level10_mv", p["response_low_mv"].Add(span.Mul(dec(".1"))))
	put(f, "lc_response_level90_mv", p["response_low_mv"].Add(span.Mul(dec(".9"))))
	for _, kind := range []string{"rise", "fall"} {
		start, end := "t10", "t90"
		if kind == "fall" {
			start, end = end, start
		}
		times := []D{}
		for i, v := range d[kind+"_"+start+"_ms"] {
			delta := pos(d[kind+"_"+end+"_ms"][i].Sub(v), "同一光强边沿10–90响应时长")
			times = append(times, delta)
			chapterRow(f, "lc_"+kind+"_ms", i, delta)
		}
		put(f, "lc_"+kind+"_mean_ms", mean(times))
		put(f, "lc_"+kind+"_u_ms", sem(times))
	}
	for _, direction := range []string{"horizontal", "vertical"} {
		angles := d[direction+"_angle_deg"]
		microwaveIncreasing(angles, "实际视角")
		validX, contrast := []D{}, []D{}
		for i, a := range angles {
			if a.LessThan(n(-75)) || a.GreaterThan(n(75)) {
				fail("视角采用讲义−75至75度扫描")
			}
			on := nonneg(d[direction+"_open_pct"][i], "开通透过率")
			off := nonneg(d[direction+"_closed_pct"][i], "关断透过率")
			if off.IsZero() {
				f[fmt.Sprintf("lc_%s_contrast_%02d", direction, i+1)] = "未确定（关断读数为零）"
				continue
			}
			ratio := div(on, off)
			chapterRow(f, "lc_"+direction+"_contrast", i, ratio)
			validX = append(validX, a)
			contrast = append(contrast, ratio)
		}
		coursePlot(f, "lc_"+direction+"_open_points", angles, d[direction+"_open_pct"])
		coursePlot(f, "lc_"+direction+"_closed_points", angles, d[direction+"_closed_pct"])
		// Isolate zero-floor observations; do not connect a line through unknown ratios.
		if len(validX) > 0 {
			coursePlot(f, "lc_"+direction+"_contrast_points", validX, contrast)
		}
	}
	seen := map[string]bool{}
	for i, row := range d["matrix_row"] {
		r := microwaveInteger(row, 1, 16, "像素行")
		c := microwaveInteger(d["matrix_column"][i], 1, 16, "像素列")
		state := microwaveInteger(d["matrix_state"][i], 0, 1, "像素亮暗状态")
		key := fmt.Sprintf("lc_pixel_%02d_%02d", r, c)
		if seen[key] {
			fail("同一帧像素行列不能重复")
		}
		seen[key] = true
		f[key] = fmt.Sprint(state)
	}
	if len(seen) > 0 && !p["matrix_voltage_v"].IsPositive() {
		fail("矩阵记录须填写实际动态驱动电压")
	}
}
