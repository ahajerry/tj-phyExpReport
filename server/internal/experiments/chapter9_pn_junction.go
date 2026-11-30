package experiments

import (
	"fmt"
	"math"
	"strings"
)

func courseTemp(v, max D) D {
	if !v.GreaterThan(dec("-273.15")) || v.GreaterThan(max) {
		fail("温度须高于绝对零度且不超过该仪器温度上限")
	}
	return v
}
func courseUnique(a []D, label string) {
	for i, v := range a {
		for _, w := range a[:i] {
			if v.Equal(w) {
				fail(label + "不能重复")
			}
		}
	}
}
func coursePlot(f map[string]string, key string, x, y []D) {
	parts := []string{}
	for i, v := range x {
		parts = append(parts, point(v, y[i]))
	}
	f[key] = strings.Join(parts, " ")
}

type courseQuadratic struct{ a, b, c, lo, hi D }

func (q courseQuadratic) value(x D) D { return q.a.Add(q.b.Mul(x)).Add(q.c.Mul(sq(x))) }

// Centered decimal least squares for diagnostics and explicit quadratic
// calibration. This helper does not change existing experiment fit paths.
func courseQuadraticFit(f map[string]string, key string, x, y []D) courseQuadratic {
	if len(x) < 4 || len(x) != len(y) {
		fail("二次回归至少需要四个对应测量点")
	}
	courseUnique(x, "二次拟合横坐标")
	xm := mean(x)
	m := make([][]D, 3)
	for i := range m {
		m[i] = make([]D, 4)
	}
	lo, hi := x[0], x[0]
	for i, v := range x {
		if v.LessThan(lo) {
			lo = v
		}
		if v.GreaterThan(hi) {
			hi = v
		}
		z := v.Sub(xm)
		basis := []D{one, z, sq(z)}
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				m[r][c] = m[r][c].Add(basis[r].Mul(basis[c]))
			}
			m[r][3] = m[r][3].Add(basis[r].Mul(y[i]))
		}
	}
	for c := 0; c < 3; c++ {
		pivot := c
		for r := c + 1; r < 3; r++ {
			if m[r][c].Abs().GreaterThan(m[pivot][c].Abs()) {
				pivot = r
			}
		}
		m[c], m[pivot] = m[pivot], m[c]
		pos(m[c][c].Abs(), "独立二次拟合横坐标")
		divisor := m[c][c]
		for j := c; j < 4; j++ {
			m[c][j] = div(m[c][j], divisor)
		}
		for r := 0; r < 3; r++ {
			if r != c {
				factor := m[r][c]
				for j := c; j < 4; j++ {
					m[r][j] = m[r][j].Sub(factor.Mul(m[c][j]))
				}
			}
		}
	}
	q := courseQuadratic{m[0][3].Sub(m[1][3].Mul(xm)).Add(m[2][3].Mul(sq(xm))), m[1][3].Sub(n(2).Mul(m[2][3]).Mul(xm)), m[2][3], lo, hi}
	sse, syy, ym := zero, zero, mean(y)
	for i, v := range y {
		sse = sse.Add(sq(v.Sub(q.value(x[i]))))
		syy = syy.Add(sq(v.Sub(ym)))
		chapterRow(f, key+"_residual", i, v.Sub(q.value(x[i])))
	}
	put(f, key+"_a", q.a)
	put(f, key+"_b", q.b)
	put(f, key+"_c", q.c)
	r2 := one
	if !syy.IsZero() {
		r2 = one.Sub(div(sse, syy))
	}
	put(f, key+"_r2", r2)
	cx, cy := []D{}, []D{}
	for i := 0; i <= 100; i++ {
		v := lo.Add(div(hi.Sub(lo).Mul(n(i)), n(100)))
		cx = append(cx, v)
		cy = append(cy, q.value(v))
	}
	coursePlot(f, key+"_curve", cx, cy)
	return q
}
func pnJunction(f map[string]string, d map[string][]D, p map[string]D) {
	lnI := []D{}
	courseUnique(d["si_current_e7"], "硅管电流")
	for _, v := range d["si_current_e7"] {
		if v.LessThan(dec("0.02")) || v.GreaterThan(n(10000)) {
			fail("硅管电流须在仪器2nA至1mA范围，输入单位为×10⁻⁷A")
		}
		lnI = append(lnI, floatD(math.Log(fl(v.Shift(-7)))))
	}
	for _, k := range []string{"room", "30", "50", "80"} {
		temp := courseTemp(p["si_temperature_"+k+"_c"], n(100)).Add(dec("273.15"))
		voltage := d["si_voltage_"+k+"_v"]
		for _, v := range voltage {
			pos(v, "硅管正向电压")
			if v.GreaterThan(n(2)) {
				fail("硅管电压超过2V量程")
			}
		}
		fit := chapterLinear(f, "pn_si_"+k, lnI, voltage)
		pos(fit.slope, "硅管U-lnI斜率")
		coursePlot(f, "pn_si_"+k+"_raw_points", voltage, d["si_current_e7"])
		if k == "room" {
			kb := div(dec("1.602176634e-19").Mul(fit.slope), p["si_ideality"].Mul(temp))
			put(f, "pn_boltzmann", kb)
			put(f, "pn_boltzmann_u", div(kb.Mul(fit.slopeU), fit.slope))
			chapterError(f, "pn_boltzmann_error", kb, dec("1.38065e-23"))
		}
	}
	tx := []D{}
	for _, v := range d["si_temperature_c"] {
		tx = append(tx, courseTemp(v, n(100)).Add(dec("273.15")))
	}
	courseUnique(tx, "硅管降温温度")
	for _, v := range d["si_temperature_voltage_v"] {
		pos(v, "硅管降温电压")
		if v.GreaterThan(n(2)) {
			fail("硅管电压超过2V")
		}
	}
	if p["si_constant_ua"].LessThan(dec("0.002")) || p["si_constant_ua"].GreaterThan(n(1000)) {
		fail("恒流温度组电流须在2nA至1mA范围，参数单位μA")
	}
	silicon := chapterLinear(f, "pn_si_thermal", tx, d["si_temperature_voltage_v"])
	if !silicon.slope.IsNegative() {
		fail("硅管降温标定斜率须为负")
	}
	pos(silicon.intercept, "0K近似禁带宽度")
	put(f, "pn_sensitivity_mv_k", silicon.slope.Mul(n(1000)))
	put(f, "pn_gap_ev", silicon.intercept)
	chapterError(f, "pn_gap_error", silicon.intercept, dec("1.21"))
	for i, t := range d["duty_time_min"] {
		if !t.Equal(dec("0.5").Mul(n(i))) {
			fail("占空比组须记录0至5min、0.5min间隔的11点")
		}
	}
	for _, mode := range []string{"1000", "100", "50", "dc"} {
		vs, ts := d["duty_"+mode+"_v"], d["duty_"+mode+"_c"]
		for i, v := range vs {
			pos(v, "LED正向电压")
			courseTemp(ts[i], n(120))
		}
		coursePlot(f, "pn_duty_"+mode+"_voltage_points", d["duty_time_min"], vs)
		coursePlot(f, "pn_duty_"+mode+"_surface_points", d["duty_time_min"], ts)
		put(f, "pn_duty_"+mode+"_delta_v", vs[10].Sub(vs[0]))
		put(f, "pn_duty_"+mode+"_delta_c", ts[10].Sub(ts[0]))
	}
	temps := d["led_temperature_c"]
	courseUnique(temps, "LED标定温度")
	lo, hi := temps[0], temps[0]
	for _, t := range temps {
		courseTemp(t, n(120))
		if t.LessThan(lo) {
			lo = t
		}
		if t.GreaterThan(hi) {
			hi = t
		}
	}
	var linear chapterFit
	var quad courseQuadratic
	sx, sy := []D{}, []D{}
	currents := []int{5, 10, 30, 60, 100, 150, 200, 250, 300}
	for _, ma := range currents {
		key := fmt.Sprintf("pn_led_%d", ma)
		values := []D{}
		for i, v := range d[fmt.Sprintf("led_%d_mv", ma)] {
			pos(v, "LED标定电压")
			values = append(values, v.Shift(-3))
			chapterRow(f, key+"_voltage_v", i, v.Shift(-3))
		}
		fit := chapterLinear(f, key, temps, values)
		if !fit.slope.IsNegative() {
			fail("LED标定正向压降须随温度下降，请核对电流和温度")
		}
		sx = append(sx, n(ma))
		sy = append(sy, fit.slope)
		if ma == 300 {
			linear = fit
			quad = courseQuadraticFit(f, "pn_led_quadratic", temps, values)
		}
	}
	coursePlot(f, "pn_sensitivity_points", sx, sy)
	for i := range temps {
		vx, iy := []D{}, []D{}
		for _, ma := range currents {
			vx = append(vx, d[fmt.Sprintf("led_%d_mv", ma)][i].Shift(-3))
			iy = append(iy, n(ma))
		}
		coursePlot(f, fmt.Sprintf("pn_led_iv_%02d_points", i+1), vx, iy)
	}
	if len(d["led15_mv"]) > 0 {
		if len(d["led15_mv"]) < 3 {
			fail("15mA选测需至少三个温度点")
		}
		courseUnique(d["led15_temperature_c"], "15mA温度")
		values := []D{}
		for i, v := range d["led15_mv"] {
			courseTemp(d["led15_temperature_c"][i], n(120))
			values = append(values, pos(v, "15mA电压").Shift(-3))
		}
		chapterLinear(f, "pn_led15", d["led15_temperature_c"], values)
	}
	model := p["led_model"]
	if !model.Equal(one) && !model.Equal(n(2)) {
		fail("LED测温模型编码仅允许1线性或2二次")
	}
	if model.Equal(n(2)) && (!quad.b.Add(n(2).Mul(quad.c).Mul(lo)).IsNegative() || !quad.b.Add(n(2).Mul(quad.c).Mul(hi)).IsNegative()) {
		fail("所选二次标定在实测区间内必须严格单调下降")
	}
	inverse := func(v D) D {
		pos(v, "待反演正向电压")
		a, b := lo, hi
		predict := func(t D) D {
			if model.Equal(one) {
				return linear.slope.Mul(t).Add(linear.intercept)
			}
			return quad.value(t)
		}
		tol := dec("0.000000001")
		if v.GreaterThan(predict(lo).Add(tol)) || v.LessThan(predict(hi).Sub(tol)) {
			fail("LED待测电压超出标定区间；不外推结温")
		}
		for i := 0; i < 120; i++ {
			mid := div(a.Add(b), n(2))
			if predict(mid).GreaterThan(v) {
				a = mid
			} else {
				b = mid
			}
		}
		return div(a.Add(b), n(2))
	}
	lightT, lux, lnLux := []D{}, d["light_lux"], []D{}
	for i, t := range d["light_time_s"] {
		nonneg(t, "照度记录时刻")
		if i > 0 && !t.GreaterThan(d["light_time_s"][i-1]) {
			fail("照度时刻须严格递增")
		}
		courseTemp(d["light_surface_c"][i], n(120))
		tj := inverse(d["light_voltage_v"][i])
		chapterRow(f, "pn_light_junction_c", i, tj)
		lightT = append(lightT, tj)
		lnLux = append(lnLux, floatD(math.Log(fl(pos(lux[i], "照度指数拟合需正照度，请检查探头")))))
	}
	lightFit := chapterLinear(f, "pn_light_log", lightT, lnLux)
	coursePlot(f, "pn_light_raw_points", lightT, lux)
	put(f, "pn_light_beta", lightFit.slope.Neg())
	xcurve, ycurve := []D{}, []D{}
	tl, th := lightT[0], lightT[0]
	for _, v := range lightT {
		if v.LessThan(tl) {
			tl = v
		}
		if v.GreaterThan(th) {
			th = v
		}
	}
	for i := 0; i <= 100; i++ {
		x := tl.Add(div(th.Sub(tl).Mul(n(i)), n(100)))
		xcurve = append(xcurve, x)
		ycurve = append(ycurve, floatD(math.Exp(fl(lightFit.slope.Mul(x).Add(lightFit.intercept)))))
	}
	coursePlot(f, "pn_light_exp_curve", xcurve, ycurve)
	if p["heat_fraction"].GreaterThan(one) {
		fail("转热比例须在0至1之间")
	}
	for i, v := range d["thermal_voltage_v"] {
		tj := inverse(v)
		ref := courseTemp(d["thermal_reference_c"][i], n(120))
		rise := nonneg(tj.Sub(ref), "稳态结温相对参考点温升")
		power := v.Mul(dec("0.3")).Mul(p["heat_fraction"])
		chapterRow(f, "pn_thermal_junction_c", i, tj)
		chapterRow(f, "pn_thermal_power_w", i, power)
		chapterRow(f, "pn_thermal_r_k_w", i, div(rise, power))
	}
}
