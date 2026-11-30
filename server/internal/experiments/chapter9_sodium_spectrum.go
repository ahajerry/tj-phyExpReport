package experiments

import "fmt"

func sodiumInteger(v D, label string) int {
	if !v.Equal(v.Truncate(0)) || v.IsNegative() || v.GreaterThan(n(10000)) {
		fail(label + "须为0至10000整数")
	}
	return int(fl(v))
}
func sodiumSpectrum(f map[string]string, d map[string][]D, p map[string]D) {
	if p["pmt_voltage_v"].GreaterThan(n(800)) {
		fail("光电倍增管电压不得超过讲义800V")
	}
	if !p["intensity_mode"].Equal(one) && !p["intensity_mode"].Equal(n(2)) {
		fail("强度定义须为峰高1或积分面积2")
	}
	raw, ref := d["calibration_raw_nm"], d["calibration_reference_nm"]
	for _, v := range append(append([]D{}, raw...), ref...) {
		pos(v, "校准波长")
	}
	slope := div(ref[1].Sub(ref[0]), pos(raw[1].Sub(raw[0]), "校准实测波长须按升序"))
	pos(slope, "校准斜率")
	intercept := ref[0].Sub(slope.Mul(raw[0]))
	put(f, "na_calibration_slope", slope)
	put(f, "na_calibration_intercept_nm", intercept)
	calibrate := func(v D) D { return pos(slope.Mul(pos(v, "原始波长")).Add(intercept), "校准后波长") }
	ids := map[int]int{}
	families := map[int]bool{}
	centres := []D{}
	for i, id := range d["doublet_id"] {
		number := sodiumInteger(id, "双线组编号")
		if number == 0 {
			fail("双线组编号须大于0")
		}
		if _, ok := ids[number]; ok {
			fail("双线组编号不能重复")
		}
		ids[number] = i
		series := sodiumInteger(d["series_code"][i], "线系编码")
		if series < 1 || series > 3 {
			fail("线系须为主1锐2漫3")
		}
		families[series] = true
		upperN := sodiumInteger(d["upper_n"][i], "主量子数")
		if upperN < 3 || (series == 2 && upperN < 4) {
			fail("主/漫线n至少3，锐线n至少4")
		}
		for j := 0; j < i; j++ {
			if d["series_code"][j].Equal(d["series_code"][i]) && d["upper_n"][j].Equal(d["upper_n"][i]) {
				fail("同线系和n不能重复登记双线组")
			}
		}
		short, long := calibrate(d["short_raw_nm"][i]), calibrate(d["long_raw_nm"][i])
		if !short.LessThan(long) {
			fail("短波峰必须小于长波峰")
		}
		shortI := pos(d["short_signal"][i].Sub(d["short_background"][i]), "扣背景后短波强度")
		longI := pos(d["long_signal"][i].Sub(d["long_background"][i]), "扣背景后长波强度")
		centre := div(short.Add(long), n(2))
		centres = append(centres, centre)
		chapterRow(f, "na_short_nm", i, short)
		chapterRow(f, "na_long_nm", i, long)
		chapterRow(f, "na_mean_nm", i, centre)
		chapterRow(f, "na_wavenumber_cm", i, div(n(10000000), centre))
		chapterRow(f, "na_splitting_nm", i, long.Sub(short))
		chapterRow(f, "na_splitting_cm", i, div(n(10000000), short).Sub(div(n(10000000), long)))
		ratio := div(shortI, longI)
		theory := dec("0.5")
		if series == 1 {
			theory = n(2)
		}
		chapterRow(f, "na_short_net", i, shortI)
		chapterRow(f, "na_long_net", i, longI)
		chapterRow(f, "na_ratio", i, ratio)
		chapterRow(f, "na_ratio_theory", i, theory)
		chapterRow(f, "na_ratio_error_pct", i, div(ratio.Sub(theory), theory).Mul(n(100)))
	}
	if len(families) != 3 {
		fail("须记录主线、锐线、漫线三类实际双重结构")
	}
	for i, id := range d["defect_lower_id"] {
		low, ok := ids[sodiumInteger(id, "较低n组编号")]
		if !ok {
			fail("量子亏损引用未知双线组")
		}
		high, ok := ids[sodiumInteger(d["defect_upper_id"][i], "较高n组编号")]
		if !ok {
			fail("量子亏损引用未知双线组")
		}
		if !d["series_code"][low].Equal(d["series_code"][high]) || !d["upper_n"][high].Sub(d["upper_n"][low]).Equal(one) {
			fail("查表波数差必须来自同线系相邻n和n+1")
		}
		delta := pos(div(n(10000000), centres[high]).Sub(div(n(10000000), centres[low])), "相邻n波数差")
		m := d["defect_m"][i]
		sodiumInteger(m, "里德伯表m")
		a, b := d["defect_a_low"][i], d["defect_a_high"][i]
		if a.IsNegative() || !a.LessThan(b) || b.GreaterThanOrEqual(one) {
			fail("里德伯表节点须满足0≤a低<a高<1")
		}
		effectiveLow := pos(m.Add(a), "表内有效主量子数")
		term := func(e D) D { return div(p["rydberg_cm"], sq(e)) }
		tabLow := term(effectiveLow).Sub(term(effectiveLow.Add(one)))
		effectiveHigh := m.Add(b)
		tabHigh := term(effectiveHigh).Sub(term(effectiveHigh.Add(one)))
		if delta.GreaterThan(tabLow) || delta.LessThan(tabHigh) {
			fail("实测波数差未被所选里德伯表节点包围，请核对表行和量子数")
		}
		interpolated := a.Add(div(tabLow.Sub(delta), tabLow.Sub(tabHigh)).Mul(b.Sub(a)))
		effective := m.Add(interpolated)
		deficit := d["upper_n"][low].Sub(effective)
		upperTerm := term(effective)
		nextTerm := term(effective.Add(one))
		lowerTerm := div(n(10000000), centres[low]).Add(upperTerm)
		chapterRow(f, "na_defect_delta_cm", i, delta)
		chapterRow(f, "na_table_at_low", i, tabLow)
		chapterRow(f, "na_table_at_high", i, tabHigh)
		chapterRow(f, "na_interpolated_a", i, interpolated)
		chapterRow(f, "na_effective_n", i, effective)
		chapterRow(f, "na_quantum_defect", i, deficit)
		chapterRow(f, "na_upper_term_cm", i, upperTerm)
		chapterRow(f, "na_next_term_cm", i, nextTerm)
		chapterRow(f, "na_lower_term_cm", i, lowerTerm)
		chapterRow(f, "na_lower_quantum_defect", i, n(3).Sub(sqrt(div(p["rydberg_cm"], lowerTerm))))
	}
	scans := map[int][]int{}
	for i, id := range d["slit_scan_id"] {
		k := sodiumInteger(id, "扫描组编号")
		if k == 0 {
			fail("扫描组编号须正")
		}
		pos(d["slit_width_mm"][i], "狭缝宽度")
		scans[k] = append(scans[k], i)
	}
	for id, rows := range scans {
		if len(rows) < 3 {
			fail("每条狭缝扫描至少三个实际点")
		}
		x, y := []D{}, []D{}
		width := d["slit_width_mm"][rows[0]]
		for _, i := range rows {
			if !d["slit_width_mm"][i].Equal(width) {
				fail("同扫描组狭缝宽度须一致")
			}
			x = append(x, calibrate(d["slit_wavelength_nm"][i]))
			y = append(y, d["slit_signal"][i])
		}
		courseUnique(x, "扫描波长")
		coursePlot(f, fmt.Sprintf("na_slit_%d_points", id), x, y)
	}
}
