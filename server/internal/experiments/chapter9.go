package experiments

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"phyexp/server/internal/domain"
	"strings"
)

//go:embed chapter9-specs.json
var chapter9JSON []byte

type chapter9Field struct {
	ID, Label, Group          string
	AllowBlank                bool
	Count, MinCount, MaxCount int
	Min, MinExclusive         *D
}
type chapter9Spec struct {
	ID, Title                string
	Measurements, Parameters []chapter9Field
}

var chapter9Specs = func() map[string]chapter9Spec {
	var entries []chapter9Spec
	if err := json.Unmarshal(chapter9JSON, &entries); err != nil {
		panic(err)
	}
	m := map[string]chapter9Spec{}
	for _, s := range entries {
		m[s.ID] = s
	}
	return m
}()

func calculateChapter9(f map[string]string, p domain.Payload) {
	s := chapter9Specs[p.ExperimentID]
	if len(p.Geometry) != 0 || len(p.Data) != len(s.Measurements) || len(p.Parameters) != len(s.Parameters) {
		fail("实验字段与第九章字段目录不一致")
	}
	d, params := map[string][]D{}, map[string]D{}
	groups := map[string]int{}
	for _, field := range s.Measurements {
		raw, exists := p.Data[field.ID]
		if !exists {
			fail("缺少读数字段 " + field.Label)
		}
		if len(raw) < field.MinCount || len(raw) > field.MaxCount {
			fail(field.Label + "读数数量无效")
		}
		if count, ok := groups[field.Group]; ok && count != len(raw) {
			fail(field.Group + "各列数量必须一致")
		}
		groups[field.Group] = len(raw)
		for i, x := range raw {
			if !field.AllowBlank {
				d[field.ID] = append(d[field.ID], number(x))
			}
			f[fmt.Sprintf("%s_%02d", field.ID, i+1)] = strings.TrimSpace(string(x))
		}
	}
	for _, field := range s.Parameters {
		raw, ok := p.Parameters[field.ID]
		if !ok {
			fail("缺少参数 " + field.Label)
		}
		x := number(raw)
		if field.Min != nil && x.LessThan(*field.Min) {
			fail(field.Label + "小于允许下限")
		}
		if field.MinExclusive != nil && !x.GreaterThan(*field.MinExclusive) {
			fail(field.Label + "必须大于允许下限")
		}
		params[field.ID] = x
		f[field.ID] = strings.TrimSpace(string(raw))
	}
	switch p.ExperimentID {
	case "potentiometer":
		potentiometer(f, d, params)
	case "dc-bridges":
		dcBridges(f, d, params)
	case "nonlinear-elements":
		nonlinearElements(f, d, params)
	case "telescope-sunspots":
		telescopeSunspots(f, d, params)
	case "air-heat-engine":
		airHeatEngine(f, d, params)
	case "joule-equivalent":
		jouleEquivalent(f, d, params)
	case "smart-cart-dynamics":
		smartCartDynamics(f, d, params)
	case "doppler":
		doppler(f, d, params)
	case "mass-density":
		massDensity(f, d, params)
	case "infrared-spectrum":
		infraredSpectrum(f, d, params)
	case "wireless-power":
		wirelessPower(f, d, params)
	case "liquid-ultrasound":
		liquidUltrasound(f, d, params)
	case "mri":
		mri(f, d, params)
	case "liquid-crystal":
		liquidCrystal(f, d, params)
	case "alpha-energy-loss":
		alphaEnergyLoss(f, d, params)
	case "microwave-spectrometer":
		microwaveSpectrometer(f, d, params)
	case "digital-holography":
		digitalHolography(f, d, params)
	case "pasco-oscillator":
		pascoOscillator(f, d, params)
	case "fuel-cell":
		fuelCell(f, d, params)
	case "bridge-vibration":
		bridgeVibration(f, d, params)
	case "sodium-spectrum":
		sodiumSpectrum(f, d, params)
	case "nv-center":
		nvCenter(f, d, params)
	case "weak-signal":
		weakSignal(f, d, params)
	case "ac-resonance":
		acResonance(f, d, params)
	case "sensor-characteristics":
		sensorCharacteristics(f, d, params)
	case "film-conductivity":
		filmConductivity(f, d, params)
	case "thermal-radiation":
		thermalRadiation(f, d, params)
	case "thermoelectric-effect":
		thermoelectricEffect(f, d, params)
	case "pn-junction":
		pnJunction(f, d, params)
	case "vacuum-diode":
		vacuumDiode(f, d, params)
	case "environmental-noise":
		environmentalNoise(f, d, params)
	case "optical-spectrum":
		opticalSpectrum(f, d, params)
	case "trifilar-pendulum":
		trifilarPendulum(f, d, params)
	case "cauchy-dispersion":
		cauchyDispersion(f, d, params)
	case "rotating-liquid":
		rotatingLiquid(f, d, params)
	case "surface-tension":
		surfaceTension(f, d, params)
	case "xray-diffraction":
		xrayDiffraction(f, d, params)
	case "photoelectric-effect":
		photoelectric(f, d, params)
	case domain.UltrasoundID:
		solidUltrasound(f, d, params, p.Data["defect_bottom_echo_us"])
	case "string-vibration":
		stringVibration(f, d, params)
	case "simple-pendulum":
		simplePendulum(f, d, params)
	case "metal-thermal-expansion":
		metalExpansion(f, d, params)
	case "metal-specific-heat":
		metalHeat(f, d, params)
	default:
		fail("第九章实验尚未实现")
	}
}

func stringVibration(f map[string]string, d map[string][]D, p map[string]D) {
	if p["common_tension_kgf"].GreaterThan(p["common_max_kgf"]) {
		fail("张力不能超过弦线标签最大值")
	}
	for _, method := range []string{"mode", "length", "tension", "density"} {
		keys := map[string]string{"mode": "mode_number", "length": "length_cm", "tension": "tension_kgf", "density": "density_g_m"}
		x, y := []D{}, []D{}
		for i, v := range d[keys[method]] {
			pos(v, keys[method])
			freq := pos(d[method+"_frequency_hz"][i], "共振频率")
			for j := 0; j < i; j++ {
				if v.Equal(d[keys[method]][j]) {
					fail("同组自变量不能重复")
				}
			}
			length, density, tension, mode := p["mode_length_cm"].Shift(-2), p["common_density_g_m"].Shift(-3), p["common_tension_kgf"].Mul(dec("9.8")), one
			switch method {
			case "mode":
				if !v.Equal(v.Truncate(0)) || v.GreaterThan(n(100)) {
					fail("波腹数须为 1 至 100 的整数")
				}
				mode = v
			case "length":
				length = v.Shift(-2)
				v = div(one, v)
			case "tension":
				if v.GreaterThan(p["common_max_kgf"]) {
					fail("张力不能超过弦线标签最大值")
				}
				length = p["tension_length_cm"].Shift(-2)
				tension = v.Mul(dec("9.8"))
				v = sqrt(v)
			case "density":
				length = p["density_length_cm"].Shift(-2)
				density = v.Shift(-3)
				tension = p["density_tension_kgf"].Mul(dec("9.8"))
				if p["density_tension_kgf"].GreaterThan(pos(d["density_max_kgf"][i], "标签最大张力")) {
					fail("变线密度组张力超过该弦线标签最大值")
				}
				v = div(one, sqrt(v))
			}
			theoryV := sqrt(div(tension, density))
			waveLength := div(n(2).Mul(length), mode)
			theoryF := div(theoryV, waveLength)
			measuredV := freq.Mul(waveLength)
			chapterRow(f, method+"_x", i, v)
			chapterRow(f, method+"_theory_hz", i, theoryF)
			chapterRow(f, method+"_wavelength_m", i, waveLength)
			chapterRow(f, method+"_speed_ms", i, measuredV)
			chapterRow(f, method+"_theory_speed_ms", i, theoryV)
			// Course 9.44 uses signed relative error, not absolute percentage difference.
			chapterRow(f, method+"_error_percent", i, div(freq.Sub(theoryF), theoryF).Mul(n(100)))
			x = append(x, v)
			y = append(y, freq)
		}
		chapterLinear(f, method, x, y)
	}
}

// All algebra, fits and integration use the existing decimal calculation rules.
// Fit uncertainties describe residual scatter only, without instrument errors.
type chapterFit struct{ slope, intercept, slopeU, interceptU, r2 D }

func chapterLinear(f map[string]string, key string, x, y []D) chapterFit {
	if len(x) < 3 || len(x) != len(y) {
		fail("线性拟合至少需要三个对应点")
	}
	xm, ym := mean(x), mean(y)
	sxx, sxy, syy := zero, zero, zero
	for i := range x {
		dx, dy := x[i].Sub(xm), y[i].Sub(ym)
		sxx = sxx.Add(sq(dx))
		sxy = sxy.Add(dx.Mul(dy))
		syy = syy.Add(sq(dy))
	}
	pos(sxx, "拟合横坐标方差")
	a := div(sxy, sxx)
	b := ym.Sub(a.Mul(xm))
	sse, pts := zero, []string{}
	lo, hi := x[0], x[0]
	for i := range x {
		sse = sse.Add(sq(y[i].Sub(a.Mul(x[i]).Add(b))))
		pts = append(pts, point(x[i], y[i]))
		if x[i].LessThan(lo) {
			lo = x[i]
		}
		if x[i].GreaterThan(hi) {
			hi = x[i]
		}
	}
	variance := div(sse, n(len(x)-2))
	r2 := one
	if !syy.IsZero() {
		r2 = one.Sub(div(sse, syy))
	}
	r := chapterFit{a, b, sqrt(div(variance, sxx)), sqrt(variance.Mul(div(one, n(len(x))).Add(div(sq(xm), sxx)))), r2}
	put(f, key+"_slope", a)
	put(f, key+"_intercept", b)
	put(f, key+"_slope_u", r.slopeU)
	put(f, key+"_intercept_u", r.interceptU)
	put(f, key+"_r2", r2)
	f[key+"_points"] = strings.Join(pts, " ")
	f[key+"_line"] = point(lo, a.Mul(lo).Add(b)) + " " + point(hi, a.Mul(hi).Add(b))
	return r
}
func chapterError(f map[string]string, key string, value, reference D) {
	put(f, key, div(value.Sub(reference).Abs(), pos(reference, "参考值")).Mul(n(100)))
}
func chapterRow(f map[string]string, key string, i int, value D) {
	put(f, fmt.Sprintf("%s_%02d", key, i+1), value)
}

func simplePendulum(f map[string]string, d map[string][]D, p map[string]D) {
	if !p["small_angle_deg"].LessThan(n(3)) {
		fail("改变摆长时摆角必须小于 3°")
	}
	length := p["string_length_m"].Add(p["ball_radius_m"])
	put(f, "fixed_length_m", length)
	for _, method := range []string{"angle", "length"} {
		x, y := []D{}, []D{}
		key := "angle_deg"
		if method == "length" {
			key = "length_m"
		}
		for i, v := range d[key] {
			pos(v, key)
			if method == "angle" && !v.LessThan(n(90)) {
				fail("摆角必须小于 90°")
			}
			for j := 0; j < i; j++ {
				if v.Equal(d[key][j]) {
					fail("拟合测量点不能重复")
				}
			}
			times := []D{}
			for trial := 1; trial <= 5; trial++ {
				times = append(times, pos(d[fmt.Sprintf("%s_time_%d", method, trial)][i], "周期计时"))
			}
			t := mean(times)
			chapterRow(f, method+"_time_mean", i, t)
			chapterRow(f, method+"_time_sem", i, sem(times))
			if method == "angle" {
				v = sq(floatD(math.Sin(fl(v) * math.Pi / 360)))
			} else {
				t = sq(t)
			}
			x = append(x, v)
			y = append(y, t)
			chapterRow(f, method+"_x", i, v)
			chapterRow(f, method+"_y", i, t)
		}
		r := chapterLinear(f, method, x, y)
		var g, u D
		if method == "angle" {
			t0 := div(pos(r.intercept, "零角双周期截距"), n(2))
			put(f, "zero_angle_period_s", t0)
			g = div(n(4).Mul(sq(pi)).Mul(length), sq(t0))
			u = n(2).Mul(g).Mul(div(r.interceptU, r.intercept))
		} else {
			g = div(n(4).Mul(sq(pi)), pos(r.slope, "T²-L 斜率"))
			u = g.Mul(div(r.slopeU, r.slope))
		}
		pair(f, method+"_g", method+"_g_u", g, u)
		chapterError(f, method+"_error_percent", g, p["reference_g"])
	}
}

func metalExpansion(f map[string]string, d map[string][]D, p map[string]D) {
	temp, indicator := d["temperature_c"], d["indicator_mm"]
	x, y := []D{}, []D{}
	for i, t := range temp {
		if t.LessThanOrEqual(dec("-273.15")) || t.GreaterThan(n(60)) || d["set_temperature_c"][i].GreaterThan(n(60)) || d["set_temperature_c"][i].LessThanOrEqual(dec("-273.15")) {
			fail("温控仪温度应在绝对零度以上且不超过 60°C")
		}
		if i > 0 && !t.GreaterThan(temp[i-1]) {
			fail("升温实验实测温度应严格递增")
		}
		x = append(x, t.Sub(temp[0]))
		y = append(y, indicator[i].Sub(indicator[0]))
		chapterRow(f, "delta_temperature", i, x[i])
		chapterRow(f, "delta_length", i, y[i])
	}
	r := chapterLinear(f, "expansion", x, y)
	alpha := div(pos(r.slope, "伸长量对温差斜率"), p["initial_length_mm"])
	pair(f, "alpha", "alpha_u", alpha, div(r.slopeU, p["initial_length_mm"]))
	chapterError(f, "alpha_error_percent", alpha, p["reference_alpha"])
}

func metalHeat(f map[string]string, d map[string][]D, p map[string]D) {
	times, temps := d["time_s"], d["temperature_c"]
	start, end := p["mix_start_s"], p["mix_end_s"]
	if !end.GreaterThan(start) {
		fail("混合结束时刻必须晚于开始时刻")
	}
	a, b := -1, -1
	for i, t := range times {
		nonneg(t, "采样时刻")
		if i > 0 && !t.GreaterThan(times[i-1]) {
			fail("采样时刻必须严格递增")
		}
		if !temps[i].GreaterThan(dec("-273.15")) {
			fail("温度必须高于绝对零度")
		}
		if t.Equal(start) {
			a = i
		}
		if t.Equal(end) {
			b = i
		}
	}
	if a < 2 || b < a+2 || b > len(times)-3 {
		fail("混合起止须对应实测点，混合区间至少三点，两侧冷却区各至少三点（含端点）")
	}
	before := chapterLinear(f, "before", times[:a+1], temps[:a+1])
	after := chapterLinear(f, "after", times[b:], temps[b:])
	if before.slope.IsPositive() || after.slope.IsPositive() {
		fail("混合前后应选取冷却区间")
	}
	line := func(r chapterFit, t D) D { return r.slope.Mul(t).Add(r.intercept) }
	if !line(before, start).GreaterThan(line(after, start)) || !line(before, end).GreaterThan(line(after, end)) {
		fail("混合前冷却拟合线应在混合后拟合线上方")
	}
	integral := func(r chapterFit, lo, hi D) D {
		return div(r.slope.Mul(sq(hi).Sub(sq(lo))), n(2)).Add(r.intercept.Mul(hi.Sub(lo)))
	}
	area := zero
	for i := a; i < b; i++ {
		area = area.Add(div(temps[i].Add(temps[i+1]).Mul(times[i+1].Sub(times[i])), n(2)))
	}
	target := area.Sub(integral(after, start, end))
	diff := chapterFit{slope: before.slope.Sub(after.slope), intercept: before.intercept.Sub(after.intercept)}
	if !target.IsPositive() || !target.LessThan(integral(diff, start, end)) {
		fail("实测混合曲线不满足区间内等面积补偿条件，请检查混合区间")
	}
	lo, hi := start, end
	for i := 0; i < 160; i++ {
		mid := div(lo.Add(hi), n(2))
		if integral(diff, start, mid).LessThan(target) {
			lo = mid
		} else {
			hi = mid
		}
	}
	tg := div(lo.Add(hi), n(2))
	t2, t3 := line(before, tg), line(after, tg)
	pos(t3.Sub(p["metal_initial_c"]), "修正终温与金属初温差")
	water := pos(p["total_mass_g"].Sub(p["container_mass_g"]).Sub(p["metal_mass_g"]), "水质量")
	heatCapacity := water.Mul(p["water_heat_j_gk"]).Add(p["container_mass_g"].Mul(p["container_heat_j_gk"]))
	c := div(heatCapacity.Mul(t2.Sub(t3)), p["metal_mass_g"].Mul(t3.Sub(p["metal_initial_c"])))
	put(f, "water_mass_g", water)
	put(f, "correction_time_s", tg)
	put(f, "corrected_before_c", t2)
	put(f, "corrected_after_c", t3)
	put(f, "specific_heat_j_gk", c)
	put(f, "specific_heat_j_kgk", c.Mul(n(1000)))
	chapterError(f, "heat_error_percent", c, p["reference_heat_j_gk"])
	put(f, "area_residual", integral(diff, start, tg).Sub(target))
	pts := []string{}
	for i, t := range times {
		pts = append(pts, point(t, temps[i]))
	}
	f["cooling_points"] = strings.Join(pts, " ")
	for key, r := range map[string]chapterFit{"before": before, "after": after} {
		f[key+"_line"] = point(times[0], line(r, times[0])) + " " + point(times[len(times)-1], line(r, times[len(times)-1]))
	}
	f["correction_line"] = point(tg, t2) + " " + point(tg, t3)
}
