package experiments

import (
	"fmt"
	"math"
)

func weakSignal(f map[string]string, d map[string][]D, p map[string]D) {
	validSlope := func(v D) (D, D) {
		switch {
		case v.Equal(n(6)):
			return dec("0.25"), n(5)
		case v.Equal(n(12)):
			return dec("0.125"), n(7)
		case v.Equal(n(18)):
			return dec("0.09375"), n(9)
		case v.Equal(n(24)):
			return dec("0.078125"), n(10)
		}
		fail("低通陡降只支持讲义6/12/18/24dB每倍频程")
		return zero, zero
	}
	validSlope(p["signal_slope_db"])
	for i, input := range d["signal_input_mv"] {
		pos(input, "待测正弦有效值")
		noise := pos(d["signal_noise_mv"][i], "叠加噪声有效值")
		if d["signal_lockin_mv"][i].IsNegative() || d["signal_scope_mv"][i].IsNegative() {
			fail("R和示波器有效值不能为负")
		}
		chapterRow(f, "weak_snr_db", i, floatD(20*math.Log10(fl(div(input, noise)))))
		chapterRow(f, "weak_signal_error_pct", i, div(d["signal_lockin_mv"][i].Sub(input), input).Mul(n(100)))
	}
	attenuation := floatD(math.Pow(10, -fl(p["attenuation_db"])/20))
	squareUV := p["ttl_vpp_v"].Mul(attenuation).Shift(6)
	pos(squareUV, "衰减后方波峰峰值")
	put(f, "weak_square_vpp_uv", squareUV)
	courseUnique(d["harmonic_order"], "谐波阶数")
	theories := []D{}
	for i, order := range d["harmonic_order"] {
		if !order.Equal(order.Truncate(0)) || order.LessThan(one) || order.GreaterThan(n(199)) || !order.Mod(n(2)).Equal(one) {
			fail("谐波阶数须为1至199之间不同正奇数")
		}
		theory := div(n(2).Mul(squareUV), sqrt(n(2)).Mul(floatD(math.Pi)).Mul(order))
		theories = append(theories, theory)
		if d["harmonic_r_uv"][i].IsNegative() {
			fail("谐波有效值不能为负")
		}
		chapterRow(f, "weak_harmonic_theory_uv", i, theory)
		chapterRow(f, "weak_harmonic_error_pct", i, div(d["harmonic_r_uv"][i].Sub(theory), theory).Mul(n(100)))
	}
	coursePlot(f, "weak_harmonic_theory_points", d["harmonic_order"], theories)
	coursePlot(f, "weak_harmonic_measured_points", d["harmonic_order"], d["harmonic_r_uv"])
	for _, key := range []string{"manual_r", "manual_c", "auto_r", "auto_c"} {
		freqs := d[key+"_frequency_hz"]
		courseUnique(freqs, "阻抗测量频率")
		reals, imags, cs := []D{}, []D{}, []D{}
		isC := key == "manual_c" || key == "auto_c"
		for i, freq := range freqs {
			pos(freq, "阻抗频率")
			real, imag := zero, zero
			if key == "manual_r" || key == "manual_c" {
				x, y, a, b := d[key+"_dut_x_mv"][i], d[key+"_dut_y_mv"][i], d[key+"_standard_x_mv"][i], d[key+"_standard_y_mv"][i]
				denominator := pos(sq(a).Add(sq(b)), "标准电阻复数电压模平方")
				real = div(x.Mul(a).Add(y.Mul(b)).Mul(p["standard_r_ohm"]), denominator)
				imag = div(y.Mul(a).Sub(x.Mul(b)).Mul(p["standard_r_ohm"]), denominator)
			} else {
				real = d[key+"_real_ohm"][i]
				imag = d[key+"_imag_ohm"][i]
			}
			chapterRow(f, "weak_"+key+"_real", i, real)
			chapterRow(f, "weak_"+key+"_imag", i, imag)
			reals = append(reals, real)
			imags = append(imags, imag)
			reference := p["reference_r_ohm"]
			measured := real
			if isC {
				if !imag.LessThan(zero) {
					fail("电容虚部须为负，请核对参考相位与符号，不能取绝对值掩盖接线")
				}
				measured = div(one, n(2).Mul(floatD(math.Pi)).Mul(freq).Mul(imag.Neg())).Shift(9)
				reference = p["reference_c_nf"]
				cs = append(cs, measured)
				chapterRow(f, "weak_"+key+"_c_nf", i, measured)
				chapterRow(f, "weak_"+key+"_reference_imag", i, div(one, n(2).Mul(floatD(math.Pi)).Mul(freq).Mul(reference.Shift(-9))).Neg())
			}
			chapterRow(f, "weak_"+key+"_error_pct", i, div(measured.Sub(reference), reference).Mul(n(100)))
		}
		coursePlot(f, "weak_"+key+"_real_points", freqs, reals)
		coursePlot(f, "weak_"+key+"_imag_points", freqs, imags)
		if isC {
			coursePlot(f, "weak_"+key+"_cap_points", freqs, cs)
		}
	}
	courseUnique(d["varactor_bias_v"], "反偏电压")
	caps := []D{}
	for i, v := range d["varactor_r_mv"] {
		if d["varactor_bias_v"][i].IsNegative() {
			fail("反偏幅值须为零或正")
		}
		pos(v, "变容分压有效值")
		den := pos(p["varactor_input_mv"].Sub(v), "激励电压须大于输出分压")
		cap := div(v, den).Mul(p["varactor_c0_nf"])
		caps = append(caps, cap)
		chapterRow(f, "weak_varactor_c_nf", i, cap)
	}
	coursePlot(f, "weak_varactor_points", d["varactor_bias_v"], caps)
	coefficient, wait := validSlope(p["noise_slope_db"])
	bandwidth := div(coefficient, p["noise_tc_s"])
	put(f, "weak_noise_enbw_hz", bandwidth)
	put(f, "weak_noise_wait_s", wait.Mul(p["noise_tc_s"]))
	variances := map[string]D{}
	for _, key := range []string{"50", "1k", "10k", "100k"} {
		a := d["noise_"+key+"_x_nv"]
		avg := mean(a)
		variance := zero
		lo, hi := a[0], a[0]
		for _, v := range a {
			variance = variance.Add(sq(v.Sub(avg)))
			if v.LessThan(lo) {
				lo = v
			}
			if v.GreaterThan(hi) {
				hi = v
			}
		}
		variance = div(variance, n(len(a)))
		variances[key] = variance
		put(f, "weak_noise_"+key+"_mean_nv", avg)
		put(f, "weak_noise_"+key+"_variance_nv2", variance)
		put(f, "weak_noise_"+key+"_rms_nv", sqrt(variance))
		put(f, "weak_noise_"+key+"_density", div(sqrt(variance), sqrt(bandwidth)))
		put(f, "weak_noise_"+key+"_duration_s", n(len(a)-1).Mul(p["noise_sample_interval_s"]))
		bins := make([]D, 20)
		span := hi.Sub(lo)
		centres := []D{}
		for i := range bins {
			centre := lo
			if !span.IsZero() {
				centre = lo.Add(span.Mul(div(n(2*i+1), n(40))))
			}
			centres = append(centres, centre)
		}
		for _, v := range a {
			idx := 0
			if !span.IsZero() {
				idx = int(fl(div(v.Sub(lo), span).Mul(n(20))))
				if idx > 19 {
					idx = 19
				}
			}
			bins[idx] = bins[idx].Add(one)
		}
		coursePlot(f, "weak_noise_"+key+"_hist_points", centres, bins)
	}
	for _, entry := range []struct {
		key string
		r   D
	}{{"1k", n(1000)}, {"10k", n(10000)}, {"100k", n(100000)}} {
		delta := variances[entry.key].Sub(variances["50"])
		put(f, "weak_noise_"+entry.key+"_subtracted_nv2", delta)
		if delta.IsNegative() {
			f["weak_noise_"+entry.key+"_resolved"] = "0"
		} else {
			f["weak_noise_"+entry.key+"_resolved"] = "1"
			put(f, "weak_noise_"+entry.key+"_corrected_density", div(sqrt(delta), sqrt(bandwidth)))
		}
		theory := sqrt(n(4).Mul(dec("1.38e-23")).Mul(p["noise_temperature_k"]).Mul(entry.r)).Shift(9)
		put(f, "weak_noise_"+entry.key+"_theory_density", theory)
		if !delta.IsNegative() {
			put(f, "weak_noise_"+entry.key+"_error_pct", div(div(sqrt(delta), sqrt(bandwidth)).Sub(theory), theory).Mul(n(100)))
		}
	}
	f["weak_noise_total_samples"] = fmt.Sprint(len(d["noise_50_x_nv"]) + len(d["noise_1k_x_nv"]) + len(d["noise_10k_x_nv"]) + len(d["noise_100k_x_nv"]))
}
