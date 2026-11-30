package experiments

import (
	"fmt"
	"math"
)

func infraredSpectrum(f map[string]string, d map[string][]D, p map[string]D) {
	microwaveInteger(p["scan_count"], 1, 100000, "扫描次数")
	groups := map[int][]int{}
	modes := map[int]int{}
	for i, code := range d["spectrum_sample"] {
		sample := microwaveInteger(code, 1, 4, "光谱样品代码")
		mode := microwaveInteger(d["spectrum_mode"][i], 1, 2, "光谱纵坐标模式")
		if old, ok := modes[sample]; ok && old != mode {
			fail("同一样品原始谱纵坐标模式须一致")
		}
		modes[sample] = mode
		groups[sample] = append(groups[sample], i)
		pos(d["spectrum_wavenumber_cm"][i], "实际波数")
	}
	lo, hi := map[int]D{}, map[int]D{}
	for sample := 1; sample <= 4; sample++ {
		rows := groups[sample]
		if len(rows) < 5 {
			fail("未知样品与三种薄膜须分别有至少5点原始实际谱")
		}
		wave, t, aX, absorbance := []D{}, []D{}, []D{}, []D{}
		min, max := d["spectrum_wavenumber_cm"][rows[0]], d["spectrum_wavenumber_cm"][rows[0]]
		direction := zero
		missing := 0
		for j, i := range rows {
			w := d["spectrum_wavenumber_cm"][i]
			if j == 1 {
				direction = w.Sub(wave[0])
				if direction.IsZero() {
					fail("各原始谱波数不能重复")
				}
			}
			if j > 1 && w.Sub(wave[j-1]).Mul(direction).Sign() <= 0 {
				fail("每个样品波数须严格单调，保留仪器升/降序")
			}
			wave = append(wave, w)
			if w.LessThan(min) {
				min = w
			}
			if w.GreaterThan(max) {
				max = w
			}
			raw := d["spectrum_value"][i]
			trans := raw
			if modes[sample] == 1 {
				if raw.IsPositive() {
					exponent := adjusted(raw)
					aX = append(aX, w)
					absorbance = append(absorbance, floatD(2-float64(exponent)-math.Log10(fl(raw.Shift(int32(-exponent))))))
				} else {
					missing++
				}
			} else {
				if raw.Abs().GreaterThan(n(100)) {
					fail("吸光度绝对值超过本计算数值范围100，请检查模式/单位")
				}
				trans = floatD(100 * math.Pow(10, -fl(raw)))
				aX = append(aX, w)
				absorbance = append(absorbance, raw)
			}
			t = append(t, trans)
		}
		lo[sample], hi[sample] = min, max
		coursePlot(f, fmt.Sprintf("ftir_trans_%02d_points", sample), wave, t)
		if len(aX) > 0 {
			coursePlot(f, fmt.Sprintf("ftir_abs_%02d_points", sample), aX, absorbance)
		}
		for field, value := range map[string]D{"count": n(len(rows)), "min_cm": min, "max_cm": max, "mode": n(modes[sample]), "unresolved": n(missing)} {
			put(f, fmt.Sprintf("ftir_sample_%02d_%s", sample, field), value)
		}
	}
	for i, w := range d["peak_wavenumber_cm"] {
		if w.LessThan(lo[1]) || w.GreaterThan(hi[1]) {
			fail("定性峰位须在未知样品实际谱范围内")
		}
		ref := pos(d["peak_reference_cm"][i], "参考谱线")
		chapterRow(f, "ftir_peak_difference_cm", i, w.Sub(ref))
		chapterRow(f, "ftir_peak_wavelength_um", i, div(n(10000), w))
	}
	thin := map[int]D{2: p["pp_thin_um"], 3: p["pp_thick_um"], 4: p["pe_thickness_um"]}
	indices := map[int][]int{}
	for i, v := range d["fringe_sample"] {
		sample := microwaveInteger(v, 2, 4, "干涉薄膜代码")
		low, high := d["fringe_low_cm"][i], d["fringe_high_cm"][i]
		if !high.GreaterThan(low) || low.LessThan(lo[sample]) || high.GreaterThan(hi[sample]) {
			fail("同类极大波数端点须有序且在本次对应谱范围内")
		}
		order := microwaveInteger(d["fringe_order_intervals"][i], 1, 10000, "完整干涉间隔数")
		midpoint := div(low.Add(high), n(2))
		index := div(n(order), n(2).Mul(high.Sub(low)).Mul(thin[sample].Shift(-4)))
		indices[sample] = append(indices[sample], i)
		chapterRow(f, "ftir_interval_cm", i, high.Sub(low))
		chapterRow(f, "ftir_midpoint_cm", i, midpoint)
		chapterRow(f, "ftir_effective_index", i, index)
	}
	for sample := 2; sample <= 4; sample++ {
		rows := indices[sample]
		if len(rows) == 0 {
			fail("三种薄膜均须有实际同类极大区间")
		}
		x, y := []D{}, []D{}
		for _, i := range rows {
			low, high := d["fringe_low_cm"][i], d["fringe_high_cm"][i]
			x = append(x, div(low.Add(high), n(2)))
			y = append(y, div(d["fringe_order_intervals"][i], n(2).Mul(high.Sub(low)).Mul(thin[sample].Shift(-4))))
		}
		coursePlot(f, fmt.Sprintf("ftir_index_%02d_points", sample), x, y)
	}
}
