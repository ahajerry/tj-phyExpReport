package experiments

import (
	"fmt"
	"math"
	"strings"
)

func diodeRange(p map[string]D, key string, length int) (int, int) {
	a, b := p[key+"_start"], p[key+"_end"]
	if !a.Equal(a.Truncate(0)) || !b.Equal(b.Truncate(0)) || a.LessThan(one) || b.GreaterThan(n(length)) || b.Sub(a).LessThan(n(2)) {
		fail("拟合区间须为有效行号且至少含三个实测点")
	}
	return int(a.IntPart()) - 1, int(b.IntPart())
}
func diodeCurrent(x D) D {
	if x.Abs().GreaterThan(n(20000)) {
		fail("阳极电流超出 20 mA 量程，请检查 μA 单位")
	}
	return x
}
func diodeIncreasing(a []D, label string, max D, allowZero bool) {
	for i, v := range a {
		if allowZero {
			nonneg(v, label)
		} else {
			pos(v, label)
		}
		if v.GreaterThan(max) {
			fail(label + "超过仪器量程")
		}
		if i > 0 && !v.GreaterThan(a[i-1]) {
			fail(label + "须严格递增")
		}
	}
}
func vacuumDiode(f map[string]string, d map[string][]D, p map[string]D) {
	for _, key := range []string{"iv_filament_ma", "magnetic_filament_ma", "energy_filament_ma"} {
		if p[key].GreaterThan(n(800)) {
			fail("灯丝电流超过讲义仪器 800 mA 上限；现场额定条件须另行核定")
		}
	}
	if !p["coil_turns"].Equal(p["coil_turns"].Truncate(0)) {
		fail("线圈匝数须为整数")
	}
	diodeIncreasing(d["iv_voltage_v"], "伏安阳极电压", n(12), false)
	x, y := []D{}, []D{}
	for i, v := range d["iv_voltage_v"] {
		xx := v.Mul(sqrt(v))
		yy := diodeCurrent(d["iv_current_ua"][i]).Shift(-6)
		chapterRow(f, "iv_power_3_2", i, xx)
		chapterRow(f, "iv_current_a", i, yy)
		x = append(x, xx)
		y = append(y, yy)
	}
	a, b := diodeRange(p, "iv_fit", len(x))
	r := chapterLinear(f, "iv", x[a:b], y[a:b])
	pos(r.slope, "空间电荷区斜率")
	// Course equation (3) uses beta≈1 and epsilon0=8.85e-12.
	em := div(n(81).Mul(sq(r.slope)).Mul(sq(p["anode_radius_mm"])), n(128).Mul(sq(pi)).Mul(sq(dec("8.85e-12"))).Mul(sq(p["anode_length_mm"])))
	put(f, "iv_em", em)
	put(f, "iv_em_u", div(n(2).Mul(em).Mul(r.slopeU), r.slope))
	chapterError(f, "iv_em_error_percent", em, p["reference_em"])
	raw := []string{}
	for i, v := range x {
		raw = append(raw, point(v, y[i]))
	}
	f["iv_all_points"] = strings.Join(raw, " ")
	put(f, "iv_temperature_k", n(920).Add(p["iv_filament_ma"].Mul(dec("1.6"))))
	diodeIncreasing(d["heat_voltage_v"], "逸出功阳极电压", n(160), false)
	roots := []D{}
	for i, v := range d["heat_voltage_v"] {
		roots = append(roots, sqrt(v))
		chapterRow(f, "heat_root_voltage", i, roots[i])
	}
	rx, ry := []D{}, []D{}
	// Zero-field log-current intercepts are kept in log form, avoiding pow10
	// overflow and preserving the distinction between μA readings and A.
	for i, ma := range []int{550, 600, 650, 700, 750} {
		key := fmt.Sprintf("heat_%d", ma)
		logs := []D{}
		for j, current := range d[fmt.Sprintf("heat_current_%d_ua", ma)] {
			pos(diodeCurrent(current), "肖特基外推电流")
			value := floatD(math.Log10(fl(current))).Sub(n(6))
			logs = append(logs, value)
			chapterRow(f, key+"_log_current_a", j, value)
		}
		fit := chapterLinear(f, key, roots, logs)
		temp := n(920).Add(dec("1.6").Mul(n(ma)))
		inverse := div(one, temp)
		ordinate := fit.intercept.Sub(n(2).Mul(floatD(math.Log10(fl(temp)))))
		chapterRow(f, "heat_temperature_k", i, temp)
		chapterRow(f, "heat_inverse_temperature", i, inverse)
		chapterRow(f, "heat_log_zero_a", i, fit.intercept)
		chapterRow(f, "heat_richardson_y", i, ordinate)
		rx = append(rx, inverse)
		ry = append(ry, ordinate)
	}
	rich := chapterLinear(f, "richardson", rx, ry)
	if !rich.slope.IsNegative() {
		fail("Richardson 斜率须为负，请检查零场外推和温度数据")
	}
	work := div(rich.slope.Neg(), n(5040))
	put(f, "work_ev", work)
	put(f, "work_ev_u", div(rich.slopeU, n(5040)))
	chapterError(f, "work_error_percent", work, p["reference_work_ev"])
	inner, outer, half := p["coil_inner_mm"].Shift(-3), p["coil_outer_mm"].Shift(-3), p["coil_half_length_mm"].Shift(-3)
	pos(outer.Sub(inner), "线圈外内半径差")
	outerTerm := outer.Add(sqrt(sq(outer).Add(sq(half))))
	innerTerm := inner.Add(sqrt(sq(inner).Add(sq(half))))
	logRatio := floatD(math.Log(fl(div(outerTerm, innerTerm))))
	coefficient := div(n(4).Mul(pi).Mul(dec("1e-7")).Mul(p["coil_turns"]), n(2).Mul(outer.Sub(inner))).Mul(logRatio)
	put(f, "coil_t_per_a", coefficient)
	diodeIncreasing(d["magnetic_coil_a"], "磁控励磁电流", one, true)
	mx, my := []D{}, []D{}
	for i, v := range []int{2, 3, 4, 5} {
		key := fmt.Sprintf("magnetic_%d", v)
		currents := d[fmt.Sprintf("magnetic_current_%d_ua", v)]
		pts := []string{}
		for j, current := range currents {
			diodeCurrent(current)
			pts = append(pts, point(d["magnetic_coil_a"][j], current))
		}
		f[key+"_all_points"] = strings.Join(pts, " ")
		a, b := diodeRange(p, key+"_plateau", len(currents))
		c, e := diodeRange(p, key+"_drop", len(currents))
		if c < b {
			fail("磁控平台和陡降拟合段须依次排列且不重叠")
		}
		plateau := chapterLinear(f, key+"_plateau", d["magnetic_coil_a"][a:b], currents[a:b])
		drop := chapterLinear(f, key+"_drop", d["magnetic_coil_a"][c:e], currents[c:e])
		pos(mean(currents[a:b]), "磁控平台电流")
		if !drop.slope.LessThan(plateau.slope) || !drop.slope.IsNegative() {
			fail("磁控陡降段斜率须为负且小于平台斜率")
		}
		ic := div(drop.intercept.Sub(plateau.intercept), plateau.slope.Sub(drop.slope))
		if ic.LessThan(d["magnetic_coil_a"][b-1]) || ic.GreaterThan(d["magnetic_coil_a"][e-1]) {
			fail("平台与陡降延长线交点须处于平台末端至陡降末端内，请重选线性段")
		}
		pos(ic, "临界励磁电流")
		chapterRow(f, "magnetic_critical_a", i, ic)
		chapterRow(f, "magnetic_critical_square", i, sq(ic))
		chapterRow(f, "magnetic_critical_voltage", i, n(v))
		// Extend both selected lines to the actual intersection, making the
		// graphical construction reviewable without fitting a fabricated curve.
		f[key+"_plateau_line"] = point(d["magnetic_coil_a"][a], plateau.slope.Mul(d["magnetic_coil_a"][a]).Add(plateau.intercept)) + " " + point(ic, plateau.slope.Mul(ic).Add(plateau.intercept))
		f[key+"_drop_line"] = point(ic, drop.slope.Mul(ic).Add(drop.intercept)) + " " + point(d["magnetic_coil_a"][e-1], drop.slope.Mul(d["magnetic_coil_a"][e-1]).Add(drop.intercept))
		mx = append(mx, sq(ic))
		my = append(my, n(v))
	}
	fit := chapterLinear(f, "magnetic_result", mx, my)
	pos(fit.slope, "磁控比荷拟合斜率")
	emMag := div(n(8).Mul(fit.slope), sq(p["anode_radius_mm"].Shift(-3)).Mul(sq(coefficient)))
	put(f, "magnetic_em", emMag)
	put(f, "magnetic_em_u", div(emMag.Mul(fit.slopeU), fit.slope))
	chapterError(f, "magnetic_em_error_percent", emMag, p["reference_em"])
	coil := d["energy_coil_ma"]
	diodeIncreasing(coil, "能量分布励磁电流", n(1000), true)
	if !coil[0].IsZero() {
		fail("能量分布首点励磁电流须为零")
	}
	initial := pos(diodeCurrent(d["energy_current_ua"][0]), "零场阳极电流 IP0")
	step := div(sq(coil[20].Shift(-3)), n(20))
	ratioPoints, diffPoints := []string{}, []string{}
	for i, current := range d["energy_current_ua"] {
		diodeCurrent(current)
		is := coil[i].Shift(-3)
		square := sq(is)
		// Accept the rounding of actual coil readings to 1 mA, plus 1% of
		// the intended squared-current step; do not silently resample data.
		tolerance := n(2).Mul(is).Mul(dec("0.001")).Add(dec("0.000001")).Add(step.Mul(dec("0.01")))
		if square.Sub(step.Mul(n(i))).Abs().GreaterThan(tolerance) {
			fail("能量分布须按 20 个等 Is² 区间测量（允许 1 mA 读数修约），不能用等 Is 间隔替代")
		}
		chapterRow(f, "energy_square_a2", i, square)
		chapterRow(f, "energy_ratio", i, div(current, initial))
		ratioPoints = append(ratioPoints, point(n(i+1), div(current, initial)))
		if i < 20 {
			delta := d["energy_current_ua"][i+1].Sub(current)
			chapterRow(f, "energy_difference_ua", i, delta)
			chapterRow(f, "energy_difference_ratio", i, div(delta, initial))
			diffPoints = append(diffPoints, point(n(i+1).Add(dec("0.5")), div(delta, initial)))
		}
	}
	put(f, "energy_zero_ua", initial)
	put(f, "energy_square_step", step)
	f["energy_ratio_points"] = strings.Join(ratioPoints, " ")
	f["energy_difference_points"] = strings.Join(diffPoints, " ")
}
