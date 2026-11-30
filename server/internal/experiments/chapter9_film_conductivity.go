package experiments

import (
	"fmt"
	"math"
	"sort"
)

func filmCode(v D, label string) int {
	pos(v, label)
	if !v.Equal(v.Truncate(0)) || v.GreaterThan(n(10000)) {
		fail(label + "须为1至10000整数")
	}
	return int(v.IntPart())
}
func filmConductivity(f map[string]string, d map[string][]D, p map[string]D) {
	type specimen struct {
		index, material int
		size, factor, w D
	}
	samples := map[int]specimen{}
	hasSi, hasCu, pair := false, false, false
	for i, id := range d["sample_id"] {
		key := filmCode(id, "样品编号")
		if _, exists := samples[key]; exists {
			fail("样品编号不能重复")
		}
		material := filmCode(d["material_code"][i], "材料编码")
		if material > 3 {
			fail("材料编码仅允许1硅2铜3其他")
		}
		if material == 1 {
			hasSi = true
		}
		if material == 2 {
			hasCu = true
		}
		size := pos(d["sample_size_mm"][i], "样品尺寸")
		mode := filmCode(d["method_code"][i], "方法编码")
		s := pos(d["probe_spacing_mm"][i], "探针间距")
		w := nonneg(d["thickness_um"][i], "样品厚度")
		g := pos(d["thickness_g"][i], "厚度修正G")
		shape := pos(d["shape_d"][i], "形状修正D")
		if g.GreaterThan(one) || shape.GreaterThan(one) {
			fail("课程附录修正G和D应在0至1之间")
		}
		factor := zero
		switch mode {
		case 1:
			if !g.Equal(one) || !shape.Equal(one) {
				fail("半无限体方法不叠加G/D修正，请选有限厚度方法")
			}
			factor = pos(d["probe_c_cm"][i], "实际探头C（cm）")
		case 2:
			pos(w, "有限厚度样品厚度")
			factor = pos(d["probe_c_cm"][i], "实际探头C（cm）").Mul(g).Mul(shape)
		case 3:
			pos(w, "薄片厚度")
			if !div(w.Shift(-3), s).LessThan(dec("0.5")) {
				fail("薄片近似须满足W/S<0.5，注意μm与mm换算")
			}
			if !g.Equal(one) {
				fail("薄片近似已包含厚度，不再乘G；G字段填1")
			}
			factor = div(pi, floatD(math.Log(2))).Mul(w.Shift(-4)).Mul(shape)
		default:
			fail("方法编码仅允许1半无限体2有限厚度3等距薄片近似")
		}
		for _, other := range samples {
			if material == other.material && !size.Equal(other.size) {
				pair = true
			}
		}
		samples[key] = specimen{i, material, size, factor, w}
		chapterRow(f, "film_effective_factor_cm", i, factor)
	}
	if !hasSi || !hasCu || !pair {
		fail("需包括硅片、铜膜及同材料不同尺寸样品，以覆盖课程比较要求")
	}
	for id, sample := range samples {
		currents, volts := []D{}, []D{}
		for i, key := range d["iv_sample_id"] {
			code := filmCode(key, "伏安样品编号")
			if _, exists := samples[code]; !exists {
				fail("伏安记录引用未知样品编号")
			}
			if code == id {
				currents = append(currents, d["iv_current_ma"][i])
				volts = append(volts, d["iv_voltage_mv"][i])
			}
		}
		if len(currents) < 8 {
			fail("每个样品至少需要8个四探针伏安点")
		}
		courseUnique(currents, "同一样品电流")
		fit := chapterLinear(f, fmt.Sprintf("film_sample_%d", id), currents, volts)
		pos(fit.slope, "四探针电压电流斜率")
		rho := fit.slope.Mul(sample.factor)
		chapterRow(f, "film_sample_r_ohm", sample.index, fit.slope)
		chapterRow(f, "film_sample_rho_ohm_cm", sample.index, rho)
		chapterRow(f, "film_sample_sigma_s_m", sample.index, div(n(100), rho))
		if sample.w.IsPositive() {
			chapterRow(f, "film_sample_sheet_ohm", sample.index, div(rho, sample.w.Shift(-4)))
		}
		put(f, fmt.Sprintf("film_sample_%d_rho_u", id), fit.slopeU.Mul(sample.factor))
	}
	selected, exists := samples[filmCode(p["uniform_sample_id"], "均匀性样品编号")]
	if !exists || selected.material != 1 {
		fail("均匀性组须引用已定义硅片样品")
	}
	values := []D{}
	for i, v := range d["uniform_current_ma"] {
		for j := 0; j < i; j++ {
			if d["uniform_x_mm"][i].Equal(d["uniform_x_mm"][j]) && d["uniform_y_mm"][i].Equal(d["uniform_y_mm"][j]) {
				fail("五个均匀性测点的位置不能重复")
			}
		}
		pos(v, "五点正向电流")
		rho := div(pos(d["uniform_voltage_mv"][i], "五点正向电压"), v).Mul(selected.factor)
		chapterRow(f, "film_uniform_rho_ohm_cm", i, rho)
		values = append(values, rho)
	}
	lo, hi := values[0], values[0]
	for _, v := range values {
		if v.LessThan(lo) {
			lo = v
		}
		if v.GreaterThan(hi) {
			hi = v
		}
	}
	put(f, "film_uniform_mean", mean(values))
	put(f, "film_uniform_sd", sem(values).Mul(sqrt(n(5))))
	put(f, "film_uniform_sem", sem(values))
	put(f, "film_uniform_e_percent", div(hi.Sub(lo), div(hi.Add(lo), n(2))).Mul(n(100)))
	if p["electrode_b"].GreaterThan(one) {
		fail("有效面积系数B须为0至1")
	}
	diam, gap := p["electrode_diameter_cm"], p["electrode_gap_cm"]
	area := pi.Mul(sq(div(diam, n(2)).Add(div(p["electrode_b"].Mul(gap), n(2)))))
	surfaceFactor := div(pi.Mul(diam.Add(div(gap, n(2)))), gap)
	volumeFactor := div(area, p["insulator_thickness_um"].Shift(-4))
	put(f, "film_volume_area_cm2", area)
	put(f, "film_surface_factor", surfaceFactor)
	type highGroup struct {
		kind int
		temp D
		x, y []D
	}
	groups := map[string]*highGroup{}
	ordered := []string{}
	for i, v := range d["insulator_voltage_v"] {
		pos(v, "绝缘体测试电压")
		if v.GreaterThan(n(1000)) {
			fail("绝缘体测试电压超过1000V")
		}
		current := pos(d["insulator_current_pa"][i], "绝缘体实测正向电流pA")
		kind := filmCode(d["insulator_kind"][i], "绝缘体类型")
		if kind > 2 {
			fail("绝缘体类型仅允许1体电流2表面电流")
		}
		temp := courseTemp(d["insulator_temperature_c"][i], n(150))
		key := fmt.Sprintf("%d_%s", kind, temp.String())
		group, ok := groups[key]
		if !ok {
			group = &highGroup{kind: kind, temp: temp}
			groups[key] = group
			ordered = append(ordered, key)
		}
		group.x = append(group.x, current)
		group.y = append(group.y, v)
		r := div(v, current).Mul(dec("1e12"))
		chapterRow(f, "film_insulator_r_ohm", i, r)
		factor := surfaceFactor
		if kind == 1 {
			factor = volumeFactor
		}
		chapterRow(f, "film_insulator_corrected", i, r.Mul(factor))
	}
	volumeT, volumeR, surfaceT, surfaceR := []D{}, []D{}, []D{}, []D{}
	sort.Slice(ordered, func(i, j int) bool {
		a, b := groups[ordered[i]], groups[ordered[j]]
		if a.kind != b.kind {
			return a.kind < b.kind
		}
		return a.temp.LessThan(b.temp)
	})
	for i, key := range ordered {
		group := groups[key]
		if len(group.x) < 3 {
			fail("每种绝缘体接线和温度至少需3个实际电压档位，以进行带截距拟合")
		}
		courseUnique(group.y, "同温度测试电压")
		fit := chapterLinear(f, fmt.Sprintf("film_high_%02d", i+1), group.x, group.y)
		pos(fit.slope, "绝缘体伏安斜率")
		r := fit.slope.Mul(dec("1e12"))
		chapterRow(f, "film_high_kind", i, n(group.kind))
		chapterRow(f, "film_high_temperature_c", i, group.temp)
		chapterRow(f, "film_high_r_ohm", i, r)
		if group.kind == 1 {
			volumeT = append(volumeT, group.temp)
			volumeR = append(volumeR, r.Mul(volumeFactor))
			chapterRow(f, "film_high_corrected", i, r.Mul(volumeFactor))
		} else {
			surfaceT = append(surfaceT, group.temp)
			surfaceR = append(surfaceR, r.Mul(surfaceFactor))
			chapterRow(f, "film_high_corrected", i, r.Mul(surfaceFactor))
		}
	}
	if len(volumeT) < 3 || len(surfaceT) < 1 {
		fail("需至少三个温度的体电阻率及一组表面电阻测量")
	}
	put(f, "film_high_group_count", n(len(ordered)))
	coursePlot(f, "film_volume_temperature_points", volumeT, volumeR)
	coursePlot(f, "film_surface_temperature_points", surfaceT, surfaceR)
	for i, v := range d["meter_voltage_v"] {
		valid := false
		for _, voltage := range []int{10, 100, 250, 500, 1000} {
			if v.Equal(n(voltage)) {
				valid = true
			}
		}
		if !valid {
			fail("高阻计换算只支持讲义列出的10/100/250/500/1000V档")
		}
		courseTemp(d["meter_temperature_c"][i], n(150))
		kind := filmCode(d["meter_kind"][i], "高阻计接线类型")
		if kind > 2 {
			fail("高阻计接线类型仅为1体2表面")
		}
		r := pos(d["meter_reading_mohm"][i], "表盘MΩ读数").Mul(pos(d["meter_multiplier"][i], "倍率")).Mul(v).Mul(n(1000))
		chapterRow(f, "film_meter_voltage_factor", i, div(v, n(1000)))
		chapterRow(f, "film_meter_r_ohm", i, r)
		factor := surfaceFactor
		if kind == 1 {
			factor = volumeFactor
		}
		chapterRow(f, "film_meter_corrected", i, r.Mul(factor))
	}
}
