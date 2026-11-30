package experiments

import (
	"fmt"
	"math"
)

func nvPower(v D) {
	if v.LessThan(n(-30)) || v.GreaterThan(n(-10)) {
		fail("NV色心微波功率须在讲义−30至−10dBm范围")
	}
}
func nvCount(v D) {
	if !v.Equal(v.Truncate(0)) || !v.GreaterThan(zero) {
		fail("循环/累加次数须为正整数")
	}
}
func nvTimes(a []D) {
	for i, v := range a {
		if v.IsNegative() || (i > 0 && !v.GreaterThan(a[i-1])) {
			fail("时间须非负且严格递增")
		}
	}
}
func nvCenter(f map[string]string, d map[string][]D, p map[string]D) {
	frequencies := d["cw_frequency_mhz"]
	courseUnique(frequencies, "CW频率")
	lo, hi := frequencies[0], frequencies[0]
	for _, v := range frequencies {
		if v.LessThan(n(2500)) || v.GreaterThan(n(3000)) {
			fail("CW扫描须在2500至3000MHz范围")
		}
		if v.LessThan(lo) {
			lo = v
		}
		if v.GreaterThan(hi) {
			hi = v
		}
	}
	minus, plus := p["cw_minus_mhz"], p["cw_plus_mhz"]
	if minus.LessThan(lo) || plus.GreaterThan(hi) || !minus.LessThan(plus) {
		fail("两个共振频率须位于实际扫描范围且低频值小于高频值")
	}
	nvPower(p["cw_power_dbm"])
	nvCount(p["cw_cycles"])
	nvCount(p["dj_cycles"])
	put(f, "nv_splitting_mhz", plus.Sub(minus))
	put(f, "nv_center_mhz", div(plus.Add(minus), n(2)))
	coursePlot(f, "nv_cw_points", frequencies, d["cw_signal_mv"])
	for _, key := range []string{"mw1", "mw2"} {
		nvPower(p[key+"_rabi_power_dbm"])
		nvPower(p[key+"_echo_power_dbm"])
		nvCount(p[key+"_rabi_cycles"])
		nvCount(p[key+"_echo_cycles"])
		pos(p[key+"_echo_half_ns"], "实际π/2宽度")
		pos(p[key+"_echo_pi_ns"], "实际π宽度")
		ts := d[key+"_rabi_time_ns"]
		nvTimes(ts)
		nvTimes(d[key+"_peak_time_ns"])
		orders := d[key+"_peak_order"]
		for i, v := range orders {
			if !v.Equal(v.Truncate(0)) || v.IsNegative() || (i > 0 && !v.GreaterThan(orders[i-1])) {
				fail("同相极值编号须为非负递增整数")
			}
			t := d[key+"_peak_time_ns"][i]
			if t.LessThan(ts[0]) || t.GreaterThan(ts[len(ts)-1]) {
				fail("拉比周期标记须在实际扫描时间内")
			}
		}
		fit := chapterLinear(f, "nv_"+key+"_period", orders, d[key+"_peak_time_ns"])
		period := pos(fit.slope, "拉比周期")
		put(f, "nv_"+key+"_frequency_mhz", div(n(1000), period))
		put(f, "nv_"+key+"_half_ns", div(period, n(4)))
		put(f, "nv_"+key+"_pi_ns", div(period, n(2)))
		put(f, "nv_"+key+"_two_pi_ns", period)
		coursePlot(f, "nv_"+key+"_rabi_points", ts, d[key+"_rabi_signal_mv"])
		echoT, echoY := d[key+"_echo_time_ns"], d[key+"_echo_signal_mv"]
		nvTimes(echoT)
		coursePlot(f, "nv_"+key+"_echo_points", echoT, echoY)
		peak, amplitude := echoT[0], echoY[0].Sub(p[key+"_echo_baseline_mv"])
		for i, v := range echoY {
			delta := v.Sub(p[key+"_echo_baseline_mv"])
			if delta.Abs().GreaterThan(amplitude.Abs()) {
				peak = echoT[i]
				amplitude = delta
			}
		}
		put(f, "nv_"+key+"_echo_peak_ns", peak)
		put(f, "nv_"+key+"_echo_amplitude_mv", amplitude)
	}
	nvPower(p["dj_mw1_power_dbm"])
	nvPower(p["dj_mw2_power_dbm"])
	if p["dj_window_start_ns"].IsNegative() || !p["dj_window_end_ns"].GreaterThan(p["dj_window_start_ns"]) {
		fail("DJ判别时间窗须为非负起点且终点较大")
	}
	pos(p["dj_threshold_mv"], "DJ判别阈值")
	for i := 1; i <= 4; i++ {
		key := fmt.Sprintf("dj%d", i)
		ts, ys := d[key+"_time_ns"], d[key+"_signal_mv"]
		nvTimes(ts)
		if p["dj_window_start_ns"].LessThan(ts[0]) || p["dj_window_end_ns"].GreaterThan(ts[len(ts)-1]) {
			fail("DJ时间窗须位于每条实测曲线内")
		}
		peak, amp, found := zero, zero, false
		for j, t := range ts {
			if t.LessThan(p["dj_window_start_ns"]) || t.GreaterThan(p["dj_window_end_ns"]) {
				continue
			}
			a := ys[j].Sub(p[key+"_baseline_mv"])
			if !found || a.Abs().GreaterThan(amp.Abs()) {
				peak = t
				amp = a
			}
			found = true
		}
		if !found {
			fail("DJ时间窗没有实测点")
		}
		classification := "未分辨"
		if amp.Abs().GreaterThan(p["dj_threshold_mv"]) {
			if amp.IsPositive() {
				classification = "正向回波：常函数"
			} else {
				classification = "反向回波：平衡函数"
			}
		}
		f["nv_"+key+"_classification"] = classification
		put(f, "nv_"+key+"_peak_ns", peak)
		put(f, "nv_"+key+"_amplitude_mv", amp)
		coursePlot(f, "nv_"+key+"_points", ts, ys)
	}
	if len(d["power_dbm"]) > 0 {
		if len(d["power_dbm"]) < 3 {
			fail("功率拓展至少三个实际点")
		}
		courseUnique(d["power_dbm"], "拓展功率")
		roots, rabi := []D{}, []D{}
		for i, power := range d["power_dbm"] {
			nvPower(power)
			watts := floatD(math.Pow(10, fl(power)/10-3))
			freq := div(n(1000), pos(d["power_period_ns"][i], "实测拉比周期"))
			roots = append(roots, sqrt(watts.Shift(6)))
			rabi = append(rabi, freq)
			chapterRow(f, "nv_power_w", i, watts)
			chapterRow(f, "nv_power_rabi_mhz", i, freq)
		}
		chapterLinear(f, "nv_power", roots, rabi)
	}
	if len(d["t2_total_time_ns"]) > 0 {
		nvGaussian(f, d["t2_total_time_ns"], d["t2_signal_mv"])
	}
}

// For fixed log(T2), A and B are a linear least-squares problem. Search a
// bounded log grid, then refine its best interior interval. No log of measured
// signal or assumed zero background is used. Optional results use float64.
func nvGaussian(f map[string]string, x, y []D) {
	if len(x) < 6 {
		fail("T2三参数拟合至少六个实际总演化时间点")
	}
	nvTimes(x)
	scale := fl(x[len(x)-1])
	if scale <= 0 {
		fail("T2时间范围须大于零")
	}
	type trial struct{ score, a, b, t float64 }
	evaluate := func(logT float64) trial {
		t := math.Exp(logT)
		em, ym := 0.0, 0.0
		for i, v := range x {
			em += math.Exp(-math.Pow(fl(v)/t, 2))
			ym += fl(y[i])
		}
		em /= float64(len(x))
		ym /= float64(len(x))
		xx, xy := 0.0, 0.0
		for i, v := range x {
			z := math.Exp(-math.Pow(fl(v)/t, 2)) - em
			xx += z * z
			xy += z * (fl(y[i]) - ym)
		}
		if xx < 1e-24 {
			return trial{score: math.Inf(1)}
		}
		a := xy / xx
		b := ym - a*em
		sse := 0.0
		for i, v := range x {
			r := fl(y[i]) - a*math.Exp(-math.Pow(fl(v)/t, 2)) - b
			sse += r * r
		}
		return trial{sse, a, b, t}
	}
	lower, upper := math.Log(scale*.001), math.Log(scale*1000)
	best, index := trial{score: math.Inf(1)}, 0
	const grid = 240
	for i := 0; i <= grid; i++ {
		candidate := evaluate(lower + (upper-lower)*float64(i)/grid)
		if candidate.score < best.score {
			best = candidate
			index = i
		}
	}
	if index == 0 || index == grid || math.IsInf(best.score, 0) {
		fail("T2拟合落在搜索边界或无法辨识，需扩展实际衰减范围")
	}
	a, b := lower+(upper-lower)*float64(index-1)/grid, lower+(upper-lower)*float64(index+1)/grid
	const ratio = .6180339887498949
	c, e := b-ratio*(b-a), a+ratio*(b-a)
	fc, fe := evaluate(c), evaluate(e)
	for i := 0; i < 100; i++ {
		if fc.score < fe.score {
			b = e
			e = c
			fe = fc
			c = b - ratio*(b-a)
			fc = evaluate(c)
		} else {
			a = c
			c = e
			fc = fe
			e = a + ratio*(b-a)
			fe = evaluate(e)
		}
	}
	best = evaluate((a + b) / 2)
	ym := fl(mean(y))
	sst := 0.0
	for _, v := range y {
		sst += math.Pow(fl(v)-ym, 2)
	}
	if sst < 1e-24 || math.Abs(best.a) < 1e-12 {
		fail("T2曲线缺少可辨识的衰减幅度")
	}
	put(f, "nv_t2_ns", floatD(best.t))
	put(f, "nv_t2_amplitude_mv", floatD(best.a))
	put(f, "nv_t2_background_mv", floatD(best.b))
	put(f, "nv_t2_r2", floatD(1-best.score/sst))
	fitX, fitY := []D{}, []D{}
	for i := 0; i <= 100; i++ {
		t := fl(x[0]) + (scale-fl(x[0]))*float64(i)/100
		fitX = append(fitX, floatD(t))
		fitY = append(fitY, floatD(best.a*math.Exp(-math.Pow(t/best.t, 2))+best.b))
	}
	coursePlot(f, "nv_t2_points", x, y)
	coursePlot(f, "nv_t2_curve", fitX, fitY)
}
