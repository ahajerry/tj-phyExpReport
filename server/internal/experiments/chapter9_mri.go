package experiments

import (
	"fmt"
	"math"
)

type mriRelaxFit struct{ t, a, b, r2 float64 }

// Fit signal=a*g(t/T)+b by variable projection. T uses a bounded logarithmic
// grid then golden-section refinement; retain raw amplitudes (no log floor).
func mriRelax(x, y []D, lo, hi D, kind string, eta D, mode int) mriRelaxFit {
	if !hi.GreaterThan(lo) {
		fail("弛豫搜索上限须大于下限")
	}
	times, signals := []float64{}, []float64{}
	ym, syy := 0.0, 0.0
	for i, v := range x {
		times = append(times, fl(v))
		signals = append(signals, fl(y[i]))
		ym += fl(y[i])
	}
	ym /= float64(len(y))
	for _, v := range signals {
		syy += (v - ym) * (v - ym)
	}
	if syy < 1e-20 {
		fail("平坦信号不能估计弛豫时间")
	}
	type trial struct {
		fit  mriRelaxFit
		loss float64
	}
	shape := func(t, T float64) float64 {
		e := math.Exp(-t / T)
		if kind == "t2" {
			return e
		}
		v := 1 - fl(eta)*e
		if mode == 2 {
			return math.Abs(v)
		}
		return v
	}
	evaluate := func(logT float64) trial {
		T := math.Exp(logT)
		gs := make([]float64, len(times))
		gm := 0.0
		for i, t := range times {
			gs[i] = shape(t, T)
			gm += gs[i]
		}
		gm /= float64(len(gs))
		xx, xy := 0.0, 0.0
		for i, g := range gs {
			xx += (g - gm) * (g - gm)
			xy += (g - gm) * (signals[i] - ym)
		}
		if xx < 1e-24 {
			return trial{loss: math.Inf(1)}
		}
		a := xy / xx
		b := ym - a*gm
		if a <= 0 {
			return trial{loss: math.Inf(1)}
		}
		sse := 0.0
		for i, g := range gs {
			sse += math.Pow(signals[i]-a*g-b, 2)
		}
		return trial{mriRelaxFit{T, a, b, 1 - sse/syy}, sse}
	}
	lower, upper := math.Log(fl(lo)), math.Log(fl(hi))
	best, idx := trial{loss: math.Inf(1)}, 0
	const grid = 240
	for i := 0; i <= grid; i++ {
		v := evaluate(lower + (upper-lower)*float64(i)/grid)
		if v.loss < best.loss {
			best = v
			idx = i
		}
	}
	if idx == 0 || idx == grid || math.IsInf(best.loss, 0) {
		fail("弛豫拟合落在搜索边界或无正振幅解，请核对数据/区间")
	}
	a, b := lower+(upper-lower)*float64(idx-1)/grid, lower+(upper-lower)*float64(idx+1)/grid
	r := (math.Sqrt(5) - 1) / 2
	c, e := b-r*(b-a), a+r*(b-a)
	fc, fe := evaluate(c), evaluate(e)
	for i := 0; i < 100; i++ {
		if fc.loss < fe.loss {
			b = e
			e = c
			fe = fc
			c = b - r*(b-a)
			fc = evaluate(c)
		} else {
			a = c
			c = e
			fc = fe
			e = a + r*(b-a)
			fe = evaluate(e)
		}
	}
	result := evaluate((a + b) / 2)
	if result.loss > best.loss {
		result = best
	}
	return result.fit
}
func mri(f map[string]string, d map[string][]D, p map[string]D) {
	seen := map[int]bool{}
	reference := zero
	freqs := []D{}
	for i, state := range d["fid_state"] {
		id := microwaveInteger(state, 1, 4, "FID状态")
		if seen[id] {
			fail("四类FID状态不能重复")
		}
		seen[id] = true
		freq := pos(d["fid_sf_mhz"][i].Add(d["fid_o1_hz"][i].Shift(-6)), "实际射频中心频率")
		freqs = append(freqs, freq)
		chapterRow(f, "nmr_rf_mhz", i, freq)
		if id == 4 {
			reference = freq
		}
	}
	put(f, "nmr_resonance_mhz", reference)
	put(f, "nmr_field_t", div(reference, p["proton_gamma_mhz_t"]))
	for i, freq := range freqs {
		chapterRow(f, "nmr_relative_offset_hz", i, freq.Sub(reference).Shift(6))
	}
	td := microwaveInteger(p["fid_points"], 2, 10000000, "采样点数")
	microwaveInteger(p["fid_averages"], 1, 1000000, "累加次数")
	put(f, "nmr_sample_interval_us", div(n(1000), p["fid_sample_khz"]))
	put(f, "nmr_acquisition_ms", div(n(td-1), p["fid_sample_khz"]))
	put(f, "nmr_bin_hz", div(p["fid_sample_khz"].Mul(n(1000)), n(td)))
	mode := microwaveInteger(p["ir_mode"], 1, 2, "IR模式")
	if p["ir_inversion_factor"].GreaterThan(n(2)) {
		fail("采用IR反转系数须在0至2内")
	}
	for _, kind := range []string{"t2", "t1"} {
		xkey, ykey := kind+"_echo_ms", kind+"_amplitude"
		if kind == "t1" {
			xkey = "t1_delay_ms"
			ykey = "t1_signal"
		}
		x, y := d[xkey], d[ykey]
		microwaveIncreasing(x, "实际弛豫时间")
		for i, t := range x {
			nonneg(t, "回波时间/IR延迟")
			if kind == "t2" || (kind == "t1" && mode == 2) {
				nonneg(y[i], "包络或幅值信号")
			}
		}
		fit := mriRelax(x, y, p["relax_min_ms"], p["relax_max_ms"], kind, p["ir_inversion_factor"], mode)
		for key, value := range map[string]float64{"ms": fit.t, "amplitude": fit.a, "baseline": fit.b, "r2": fit.r2} {
			put(f, "nmr_"+kind+"_"+key, floatD(value))
		}
		coursePlot(f, "nmr_"+kind+"_points", x, y)
		cx, cy := []D{}, []D{}
		for i := 0; i <= 300; i++ {
			time := x[0].Add(div(x[len(x)-1].Sub(x[0]).Mul(n(i)), n(300)))
			g := math.Exp(-fl(time) / fit.t)
			if kind == "t1" {
				g = 1 - fl(p["ir_inversion_factor"])*g
				if mode == 2 {
					g = math.Abs(g)
				}
			}
			cx = append(cx, time)
			cy = append(cy, floatD(fit.a*g+fit.b))
		}
		coursePlot(f, "nmr_"+kind+"_curve", cx, cy)
	}
	if !p["image_tr_ms"].GreaterThan(p["image_te_ms"]) {
		fail("成像TR须大于TE")
	}
	for _, axis := range []struct{ key, size string }{{"x", "columns"}, {"y", "rows"}} {
		microwaveInteger(p["image_"+axis.size], 1, 100000, "重建矩阵尺寸")
		put(f, fmt.Sprintf("nmr_image_%s_pixel_mm", axis.key), div(p["image_fov_"+axis.key+"_mm"], p["image_"+axis.size]))
	}
}
