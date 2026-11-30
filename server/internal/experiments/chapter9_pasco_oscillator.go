package experiments

import (
	"fmt"
	"math"
)

type dampedFit struct{ score, beta, freq, a, b, c float64 }

// Variable projection: beta and f are nonlinear, cosine/sine amplitudes and
// the baseline are solved together by pivoted 3x3 linear least squares.
func fitDampedWave(x, y []D, minF, maxF, maxBeta float64) dampedFit {
	if len(x) < 12 || len(x) != len(y) {
		fail("阻尼正弦拟合至少十二个对应点")
	}
	nvTimes(x)
	start, span := fl(x[0]), fl(x[len(x)-1].Sub(x[0]))
	if span <= 0 || maxF <= minF {
		fail("阻尼拟合范围无效")
	}
	xf, yf := make([]float64, len(x)), make([]float64, len(y))
	for i, v := range x {
		xf[i] = fl(v) - start
		yf[i] = fl(y[i])
	}
	evaluate := func(beta, freq float64) dampedFit {
		result := dampedFit{score: math.Inf(1), beta: beta, freq: freq}
		if beta < 0 || beta > maxBeta || freq < minF || freq > maxF {
			return result
		}
		matrix := [3][4]float64{}
		for i, t := range xf {
			e := math.Exp(-beta * t)
			basis := [3]float64{e * math.Cos(2*math.Pi*freq*t), e * math.Sin(2*math.Pi*freq*t), 1}
			for r := 0; r < 3; r++ {
				for c := 0; c < 3; c++ {
					matrix[r][c] += basis[r] * basis[c]
				}
				matrix[r][3] += basis[r] * yf[i]
			}
		}
		for c := 0; c < 3; c++ {
			pivot := c
			for r := c + 1; r < 3; r++ {
				if math.Abs(matrix[r][c]) > math.Abs(matrix[pivot][c]) {
					pivot = r
				}
			}
			matrix[c], matrix[pivot] = matrix[pivot], matrix[c]
			if math.Abs(matrix[c][c]) < 1e-12 {
				return result
			}
			divisor := matrix[c][c]
			for j := c; j < 4; j++ {
				matrix[c][j] /= divisor
			}
			for r := 0; r < 3; r++ {
				if r != c {
					ratio := matrix[r][c]
					for j := c; j < 4; j++ {
						matrix[r][j] -= ratio * matrix[c][j]
					}
				}
			}
		}
		result.a, result.b, result.c = matrix[0][3], matrix[1][3], matrix[2][3]
		result.score = 0
		for i, t := range xf {
			prediction := math.Exp(-beta*t)*(result.a*math.Cos(2*math.Pi*freq*t)+result.b*math.Sin(2*math.Pi*freq*t)) + result.c
			result.score += math.Pow(yf[i]-prediction, 2)
		}
		return result
	}
	nf := int(math.Ceil((maxF - minF) * span * 4))
	if nf < 80 {
		nf = 80
	}
	if nf > 400 {
		nf = 400
	}
	best := dampedFit{score: math.Inf(1)}
	for i := 0; i <= 24; i++ {
		beta := maxBeta * math.Pow(float64(i)/24, 2)
		for j := 0; j <= nf; j++ {
			r := evaluate(beta, minF+(maxF-minF)*float64(j)/float64(nf))
			if r.score < best.score {
				best = r
			}
		}
	}
	sb, sf := maxBeta/12, (maxF-minF)/float64(nf)*2
	for iteration := 0; iteration < 160; iteration++ {
		improved := false
		candidate := best
		for _, db := range []float64{-sb, 0, sb} {
			for _, df := range []float64{-sf, 0, sf} {
				r := evaluate(best.beta+db, best.freq+df)
				if r.score < candidate.score {
					candidate = r
					improved = true
				}
			}
		}
		if improved {
			best = candidate
		} else {
			sb *= .5
			sf *= .5
		}
		if sb < 1e-10 && sf < 1e-10 {
			break
		}
	}
	if math.IsInf(best.score, 0) || math.IsNaN(best.score) || best.freq-minF < 1e-7*(maxF-minF) || maxF-best.freq < 1e-7*(maxF-minF) || maxBeta-best.beta < 1e-7*maxBeta {
		fail("阻尼拟合退化或落在搜索边界，请核对波形和扩大合理搜索范围")
	}
	if math.Hypot(best.a, best.b) < 1e-12 {
		fail("阻尼波形没有可辨识振荡幅度")
	}
	return best
}

func pascoOscillator(f map[string]string, d map[string][]D, p map[string]D) {
	pi := floatD(math.Pi)
	mass, radius := p["disk_mass_g"].Shift(-3), div(p["disk_diameter_mm"], n(2000))
	inertia := div(mass.Mul(sq(radius)), n(2))
	torque := p["calibration_mass_g"].Shift(-3).Mul(p["gravity_ms2"]).Mul(div(p["pulley_diameter_mm"], n(2000)))
	k := div(torque, p["calibration_angle_rad"])
	omega0 := sqrt(div(k, inertia))
	theoryF := div(omega0, n(2).Mul(pi))
	put(f, "pasco_inertia", inertia)
	put(f, "pasco_torque", torque)
	put(f, "pasco_k", k)
	put(f, "pasco_theory_hz", theoryF)
	put(f, "pasco_theory_period_s", div(one, theoryF))
	nvTimes(d["free_half_times_s"])
	differences := []D{}
	for i := 0; i < 5; i++ {
		v := d["free_half_times_s"][i+5].Sub(d["free_half_times_s"][i])
		differences = append(differences, v)
		chapterRow(f, "pasco_half_difference_s", i, v)
	}
	period := mean(differences).Mul(dec("0.4"))
	freeF := div(one, period)
	put(f, "pasco_free_period_s", period)
	put(f, "pasco_free_hz", freeF)
	chapterError(f, "pasco_free_error_pct", freeF, theoryF)
	minF, maxF, maxBeta := fl(p["fit_frequency_min_hz"]), fl(p["fit_frequency_max_hz"]), fl(p["fit_beta_max_s"])
	if maxF <= minF || maxF >= fl(p["sample_rate_hz"])/2 {
		fail("频率搜索须下限<上限<实际采样率一半")
	}
	betas := map[int]D{}
	leastBeta := n(100000000)
	leastGap := 0
	for _, gap := range []int{6, 5, 4, 3} {
		key := fmt.Sprintf("gap%d", gap)
		x, y := d[key+"_time_s"], d[key+"_angle_rad"]
		for i := 1; i < len(x); i++ {
			step := x[i].Sub(x[i-1])
			if step.GreaterThan(div(one, p["sample_rate_hz"]).Mul(dec("1.1"))) {
				fail("阻尼时间步长超过记录采样间隔，请核对遗漏点或实际采样率")
			}
		}
		fit := fitDampedWave(x, y, minF, maxF, maxBeta)
		beta := floatD(fit.beta)
		betas[gap] = beta
		if beta.LessThan(leastBeta) {
			leastBeta = beta
			leastGap = gap
		}
		prefix := "pasco_" + key
		put(f, prefix+"_beta_s", beta)
		put(f, prefix+"_b", n(2).Mul(inertia).Mul(beta))
		put(f, prefix+"_damped_hz", floatD(fit.freq))
		put(f, prefix+"_amplitude_rad", floatD(math.Hypot(fit.a, fit.b)))
		put(f, prefix+"_phase_rad", floatD(math.Atan2(-fit.b, fit.a)))
		put(f, prefix+"_baseline_rad", floatD(fit.c))
		sst := 0.0
		ym := fl(mean(y))
		for _, v := range y {
			sst += math.Pow(fl(v)-ym, 2)
		}
		if sst < 1e-24 {
			fail("阻尼角位移为常量，无法拟合")
		}
		put(f, prefix+"_r2", floatD(1-fit.score/sst))
		coursePlot(f, prefix+"_points", x, y)
		fitX, fitY := []D{}, []D{}
		start, stop := fl(x[0]), fl(x[len(x)-1])
		for i := 0; i <= 400; i++ {
			time := start + (stop-start)*float64(i)/400
			t := time - start
			fitX = append(fitX, floatD(time))
			fitY = append(fitY, floatD(math.Exp(-fit.beta*t)*(fit.a*math.Cos(2*math.Pi*fit.freq*t)+fit.b*math.Sin(2*math.Pi*fit.freq*t))+fit.c))
		}
		coursePlot(f, prefix+"_curve", fitX, fitY)
		fxs, amps := d[key+"_drive_hz"], d[key+"_amplitude_rad"]
		courseUnique(fxs, "幅频驱动频率")
		peak, index := zero, 0
		for i, freq := range fxs {
			bridgeFrequency(freq, p["sample_rate_hz"])
			if amps[i].IsNegative() {
				fail("角振幅不能为负")
			}
			if amps[i].GreaterThan(peak) {
				peak = amps[i]
				index = i
			}
		}
		pos(peak, "幅频最大实测角振幅")
		coursePlot(f, prefix+"_response_points", fxs, amps)
		put(f, prefix+"_peak_hz", fxs[index])
		put(f, prefix+"_peak_rad", peak)
		radicand := sq(omega0).Sub(n(2).Mul(sq(beta)))
		if radicand.IsPositive() {
			resonance := div(sqrt(radicand), n(2).Mul(pi))
			put(f, prefix+"_resonance_hz", resonance)
			chapterError(f, prefix+"_peak_error_pct", fxs[index], resonance)
		}
	}
	put(f, "pasco_least_beta_gap", n(leastGap))
	phaseX, phaseY, phaseTheory := map[int][]D{}, map[int][]D{}, map[int][]D{}
	for i, g := range d["phase_gap_code"] {
		gap := sodiumInteger(g, "相频磁铁间距编码")
		beta, ok := betas[gap]
		if !ok {
			fail("相频距离编码只能3/4/5/6")
		}
		freq := d["phase_frequency_hz"][i]
		bridgeFrequency(freq, p["sample_rate_hz"])
		delay := d["phase_disk_time_s"][i].Sub(d["phase_driver_time_s"][i])
		if delay.IsNegative() || delay.GreaterThan(div(one, freq)) {
			fail("同相位特征滞后须在0至一个周期内，检查配对和传感器方向")
		}
		phase := delay.Mul(freq).Mul(n(360))
		w := n(2).Mul(pi).Mul(freq)
		theory := floatD(math.Atan2(fl(n(2).Mul(beta).Mul(w)), fl(sq(omega0).Sub(sq(w)))) * 180 / math.Pi)
		chapterRow(f, "pasco_phase_degrees", i, phase)
		chapterRow(f, "pasco_phase_theory_degrees", i, theory)
		phaseX[gap] = append(phaseX[gap], freq)
		phaseY[gap] = append(phaseY[gap], phase)
		phaseTheory[gap] = append(phaseTheory[gap], theory)
	}
	for gap, frequencies := range phaseX {
		courseUnique(frequencies, "同阻尼相频频率")
		coursePlot(f, fmt.Sprintf("pasco_gap%d_phase_points", gap), frequencies, phaseY[gap])
		coursePlot(f, fmt.Sprintf("pasco_gap%d_phase_line", gap), frequencies, phaseTheory[gap])
	}
}
