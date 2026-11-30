package experiments

import (
	"fmt"
	"math"
)

func potentiometer(f map[string]string, d map[string][]D, p map[string]D) {
	if p["room_c"].LessThan(n(10)) || p["room_c"].GreaterThan(n(35)) {
		fail("DH325工作温度为10至35℃")
	}
	dt := p["room_c"].Sub(n(20))
	en := pos(p["standard_emf_20_v"].Sub(dec(".000001").Mul(dec("40.6").Mul(dt).Add(dec(".93").Mul(sq(dt))))), "温度修正标准电势")
	put(f, "pot_standard_v", en)
	length := func(v D, zero bool) D {
		if zero {
			nonneg(v, "平衡长度")
		} else {
			pos(v, "平衡长度")
		}
		if v.GreaterThan(n(11)) {
			fail("平衡长度超过十一米")
		}
		return v
	}
	gradient := func(l D) D {
		k := div(en, length(l, false))
		if k.GreaterThan(dec(".3").Add(dec(".00000001"))) {
			fail("实际梯度超过30mA对应0.3V/m")
		}
		return k
	}
	for i, k := range d["standard_target_v_m"] {
		if i > 2 || !k.Equal(dec([]string{".1", ".2", ".3"}[i])) {
			fail("标准化按0.1、0.2、0.3V/m依次记录")
		}
		chapterRow(f, "pot_standard_target_m", i, div(en, k))
		actual := gradient(d["standard_length_m"][i])
		chapterRow(f, "pot_standard_actual_v_m", i, actual)
	}
	emfs := map[int]D{}
	for i, id := range d["cell_id"] {
		c := microwaveInteger(id, 1, 3, "电池编号")
		if _, ok := emfs[c]; ok {
			fail("开路电池编号重复")
		}
		k := gradient(d["cell_standard_m"][i])
		e := k.Mul(length(d["cell_open_m"][i], false))
		emfs[c] = e
		chapterRow(f, "pot_cell_k", i, k)
		chapterRow(f, "pot_cell_emf_v", i, e)
	}
	if len(emfs) != 3 {
		fail("需要两电池及串联三组")
	}
	put(f, "pot_series_difference_v", emfs[3].Sub(emfs[1].Add(emfs[2])))
	seen := map[int]bool{}
	for i, id := range d["loaded_cell_id"] {
		c := microwaveInteger(id, 1, 2, "负载电池编号")
		if seen[c] {
			fail("负载电池重复")
		}
		seen[c] = true
		k := gradient(d["loaded_standard_m"][i])
		u := pos(k.Mul(length(d["loaded_length_m"][i], false)), "路端电压")
		r := div(emfs[c], u).Sub(one).Mul(pos(d["loaded_external_ohm"][i], "外接电阻"))
		chapterRow(f, "pot_loaded_v", i, u)
		chapterRow(f, "pot_internal_ohm", i, r)
		if r.IsNegative() {
			f[fmt.Sprintf("pot_internal_warning_%02d", i+1)] = "路端电压大于开路值，负内阻估计保留，请核对漂移与读数"
		}
	}
	for _, prefix := range []string{"voltage", "current"} {
		if len(d[prefix+"_length_m"]) == 0 {
			continue
		}
		if len(d[prefix+"_length_m"]) < 3 {
			fail("校准曲线至少三刻度")
		}
		unit := "v"
		scale := pos(p["voltage_fullscale_v"], "电压满量程")
		nominal := p["voltage_nominal_class"]
		if prefix == "current" {
			unit = "ma"
			scale = pos(p["current_fullscale_ma"], "电流满量程")
			nominal = p["current_nominal_class"]
			pos(p["current_standard_ohm"], "电流标准电阻")
		}
		valid := false
		for _, c := range []string{".1", ".2", ".5", "1", "1.5", "2.5", "5"} {
			if nominal.Equal(dec(c)) {
				valid = true
			}
		}
		if !valid {
			fail("表头等级不在课程七个等级中")
		}
		xs, ys := []D{}, []D{}
		maximum := zero
		for i, l := range d[prefix+"_length_m"] {
			k := gradient(d[prefix+"_standard_m"][i])
			ref := k.Mul(length(l, true))
			if prefix == "current" {
				ref = div(ref, p["current_standard_ohm"]).Mul(n(1000))
			}
			ind := nonneg(d[prefix+"_indicated_"+unit][i], "待校表示值")
			if ind.GreaterThan(scale) {
				fail("待校表示值超量程")
			}
			err := ind.Sub(ref)
			if err.Abs().GreaterThan(maximum) {
				maximum = err.Abs()
			}
			chapterRow(f, "pot_"+prefix+"_reference", i, ref)
			chapterRow(f, "pot_"+prefix+"_error", i, err)
			chapterRow(f, "pot_"+prefix+"_correction", i, err.Neg())
			xs = append(xs, ind)
			ys = append(ys, err)
		}
		microwaveIncreasing(xs, "校准刻度")
		coursePlot(f, "pot_"+prefix+"_points", xs, ys)
		pct := div(maximum, scale).Mul(n(100))
		put(f, "pot_"+prefix+"_max_error", maximum)
		put(f, "pot_"+prefix+"_required_pct", pct)
		f["pot_"+prefix+"_class"] = "超过5级覆盖"
		for _, c := range []string{".1", ".2", ".5", "1", "1.5", "2.5", "5"} {
			if !pct.GreaterThan(dec(c)) {
				f["pot_"+prefix+"_class"] = c
				break
			}
		}
		f["pot_"+prefix+"_nominal_check"] = "已测刻度满足标注等级"
		if pct.GreaterThan(nominal) {
			f["pot_"+prefix+"_nominal_check"] = "已测刻度存在超出标注等级"
		}
	}
	for i, l := range d["resistance_unknown_m"] {
		gradient(d["resistance_standard_m"][i])
		rx := pos(d["resistance_standard_ohm"][i], "标准电阻").Mul(div(length(l, false), length(d["resistance_ref_m"][i], false)))
		chapterRow(f, "pot_resistance_ohm", i, rx)
	}
}

func dcBridges(f map[string]string, d map[string][]D, p map[string]D) {
	pos(p["qj_supply_v"], "QJ23电源")
	pos(p["single_supply_v"], "自组电源")
	nonneg(p["diameter_limit_mm"], "测径误差限")
	for i, r0 := range d["qj_dial_ohm"] {
		pos(r0, "测量盘")
		ratio := pos(d["qj_ratio"][i], "倍率")
		valid := false
		for _, r := range []string{".001", ".01", ".1", "1", "10", "100", "1000"} {
			if ratio.Equal(dec(r)) {
				valid = true
			}
		}
		if !valid {
			fail("QJ23倍率非七档之一")
		}
		rx := ratio.Mul(r0)
		limit := ratio.Mul(div(pos(d["qj_class_pct"][i], "等级指数"), n(100)).Mul(div(pos(d["qj_reference_ohm"][i], "基准值"), n(10)).Add(r0)))
		chapterRow(f, "dcb_qj_rx_ohm", i, rx)
		chapterRow(f, "dcb_qj_limit_ohm", i, limit)
		chapterRow(f, "dcb_qj_difference_pct", i, div(rx.Sub(pos(d["qj_nominal_ohm"][i], "标称值")).Abs(), d["qj_nominal_ohm"][i]).Mul(n(100)))
	}
	for i, r0 := range d["single_r0_ohm"] {
		pos(r0, "单臂R0")
		r1, r2 := pos(d["single_r1_ohm"][i], "R1"), pos(d["single_r2_ohm"][i], "R2")
		ratio := div(r1, r2)
		rx := ratio.Mul(r0)
		u := rx.Mul(sqrt(sq(div(nonneg(d["single_u1_ohm"][i], "uR1"), r1)).Add(sq(div(nonneg(d["single_u2_ohm"][i], "uR2"), r2))).Add(sq(div(nonneg(d["single_u0_ohm"][i], "uR0"), r0)))))
		delta, nGrid := pos(d["single_delta_r0_ohm"][i], "失衡电阻变化"), pos(d["single_delta_n"][i], "失衡偏转格数")
		courseU := div(delta, nGrid.Mul(n(10)))
		physicalU := ratio.Mul(courseU)
		chapterRow(f, "dcb_single_rx_ohm", i, rx)
		chapterRow(f, "dcb_single_arm_u", i, u)
		chapterRow(f, "dcb_single_sensitivity", i, div(nGrid.Mul(r0), delta))
		chapterRow(f, "dcb_single_course_u2", i, courseU)
		chapterRow(f, "dcb_single_u2", i, physicalU)
		chapterRow(f, "dcb_single_u", i, sqrt(sq(u).Add(sq(physicalU))))
		chapterRow(f, "dcb_single_difference_pct", i, div(rx.Sub(pos(d["single_nominal_ohm"][i], "标称值")).Abs(), d["single_nominal_ohm"][i]).Mul(n(100)))
	}
	for i, a := range d["swap_r0_ohm"] {
		pos(a, "互易R0")
		b := pos(d["swap_r0_prime_ohm"][i], "互易R0′")
		rx := sqrt(a.Mul(b))
		u := div(rx, n(2)).Mul(sqrt(sq(div(nonneg(d["swap_u0_ohm"][i], "互易u"), a)).Add(sq(div(nonneg(d["swap_uprime_ohm"][i], "互易u′"), b)))))
		chapterRow(f, "dcb_swap_rx_ohm", i, rx)
		chapterRow(f, "dcb_swap_u", i, u)
	}
	diam := map[int][]D{}
	for i, m := range d["wire_material"] {
		id := microwaveInteger(m, 1, 3, "金属编号")
		diam[id] = append(diam[id], pos(d["wire_diameter_mm"][i].Sub(p["diameter_zero_mm"]), "零点修正直径"))
	}
	means := map[int]D{}
	for id := 1; id <= 3; id++ {
		if len(diam[id]) < 5 {
			fail("每种金属至少五次测径")
		}
		means[id] = mean(diam[id])
		put(f, fmt.Sprintf("dcb_diameter_%d", id), means[id])
		put(f, fmt.Sprintf("dcb_diameter_u_%d", id), sqrt(sq(sem(diam[id])).Add(div(sq(p["diameter_limit_mm"]), n(3)))))
	}
	lengths := map[int][]D{}
	resistances := map[int][]D{}
	mismatched := map[int]bool{}
	for i, m := range d["kelvin_material"] {
		id := microwaveInteger(m, 1, 3, "金属编号")
		mode := microwaveInteger(d["kelvin_mode"][i], 1, 2, "匹配模式")
		l := pos(d["kelvin_length_mm"][i], "金属有效长度")
		r1, r2, r3, r4 := pos(d["kelvin_r1_ohm"][i], "R1"), pos(d["kelvin_r2_ohm"][i], "R2"), pos(d["kelvin_r3_ohm"][i], "R3"), pos(d["kelvin_r4_ohm"][i], "R4")
		for _, r := range []D{r1, r2, r3, r4} {
			if r.LessThan(n(100)) {
				fail("课程桥臂不少于100Ω")
			}
		}
		matched := r3.Mul(r2).Equal(r4.Mul(r1))
		if (mode == 1) != matched {
			fail("匹配模式与实际桥臂比不符")
		}
		link := nonneg(d["kelvin_link_ohm"][i], "连接线电阻")
		ratio := div(r3, r1)
		a, b := nonneg(d["kelvin_forward_ohm"][i], "正向RN"), nonneg(d["kelvin_reverse_ohm"][i], "反向RN")
		rn := div(a.Add(b), n(2))
		base := ratio.Mul(rn)
		correction := div(link.Mul(r2), r2.Add(r4).Add(link)).Mul(ratio.Sub(div(r4, r2)))
		rx := pos(base.Add(correction), "开尔文更正电阻")
		rho := div(pi.Mul(sq(means[id])).Mul(rx), l.Mul(n(4000)))
		chapterRow(f, "dcb_kelvin_base", i, base)
		chapterRow(f, "dcb_kelvin_correction", i, correction)
		chapterRow(f, "dcb_kelvin_rx", i, rx)
		chapterRow(f, "dcb_kelvin_rho", i, rho)
		chapterRow(f, "dcb_kelvin_forward", i, ratio.Mul(a).Add(correction))
		chapterRow(f, "dcb_kelvin_reverse", i, ratio.Mul(b).Add(correction))
		if mode == 1 {
			lengths[id] = append(lengths[id], l)
			resistances[id] = append(resistances[id], rx)
		} else {
			mismatched[id] = true
		}
	}
	for id := 1; id <= 3; id++ {
		if len(lengths[id]) < 2 || !mismatched[id] {
			fail("三种金属各需至少两个匹配长度及一个故意失配对照")
		}
		different := false
		for _, l := range lengths[id][1:] {
			if !l.Equal(lengths[id][0]) {
				different = true
			}
		}
		if !different {
			fail("匹配测量需改变金属丝长度")
		}
		coursePlot(f, fmt.Sprintf("dcb_wire_%d_points", id), lengths[id], resistances[id])
	}
}

func nonlinearElements(f map[string]string, d map[string][]D, p map[string]D) {
	pos(p["sample_rate_hz"], "采样率")
	pos(p["lamp_current_limit_ma"], "灯电流量程")
	ledLimit := pos(p["led_current_limit_ma"], "LED额定电流")
	if ledLimit.GreaterThan(n(50)) {
		fail("课程LED电流上限不得超过50mA")
	}
	lx, ly := []D{}, []D{}
	for i, u := range d["lamp_v"] {
		current := d["lamp_ma"][i]
		if u.Abs().GreaterThan(n(5)) || current.Abs().GreaterThan(p["lamp_current_limit_ma"]) {
			fail("灯伏安读数超本次量程")
		}
		if !current.IsZero() {
			chapterRow(f, "nl_lamp_static_ohm", i, div(u, current.Shift(-3)))
		}
		if u.IsPositive() && current.IsPositive() {
			lx = append(lx, liquidLog(current.Shift(-3)))
			ly = append(ly, liquidLog(u))
		}
	}
	if len(lx) < 3 {
		fail("灯幂律至少三组正电压/电流")
	}
	fit := chapterLinear(f, "nl_lamp_log", lx, ly)
	put(f, "nl_lamp_exponent", fit.slope)
	put(f, "nl_lamp_k", floatD(math.Exp(fl(fit.intercept))))
	coursePlot(f, "nl_lamp_points", d["lamp_v"], d["lamp_ma"])
	// Local measured secants retain the acquisition order and never divide by a repeated current.
	for i := 1; i < len(d["lamp_v"]); i++ {
		di := d["lamp_ma"][i].Sub(d["lamp_ma"][i-1])
		if !di.IsZero() {
			chapterRow(f, "nl_lamp_dynamic_ohm", i, div(d["lamp_v"][i].Sub(d["lamp_v"][i-1]), di.Shift(-3)))
		}
	}
	for color := 1; color <= 3; color++ {
		x, y, fx, fy := []D{}, []D{}, []D{}, []D{}
		for i, c := range d["led_color"] {
			id := microwaveInteger(c, 1, 3, "LED颜色")
			selected := microwaveInteger(d["led_fit"][i], 0, 1, "人工拟合选点")
			u, current := d["led_v"][i], d["led_ma"][i]
			if u.Abs().GreaterThan(n(5)) || current.Abs().GreaterThan(ledLimit) {
				fail("LED读数超过本次额定上限/5V量程")
			}
			if id != color {
				continue
			}
			x = append(x, u)
			y = append(y, current)
			if selected == 1 {
				pos(u, "拟合正向电压")
				pos(current, "拟合正向电流")
				fx = append(fx, u)
				fy = append(fy, current)
			}
		}
		if len(x) < 4 || len(fx) < 3 {
			fail("红绿蓝各至少四原始点及三个实际选定直线点")
		}
		prefix := fmt.Sprintf("nl_led_%d", color)
		lf := chapterLinear(f, prefix, fx, fy)
		pos(lf.slope, "LED导通段斜率")
		threshold := pos(div(lf.intercept.Neg(), lf.slope), "外推正向阈值")
		put(f, prefix+"_threshold_v", threshold)
		put(f, prefix+"_wavelength_nm", div(dec("1239.8419843320026"), threshold))
		coursePlot(f, prefix+"_raw_points", x, y)
	}
	type trace struct {
		x, y     []D
		kind, id int
	}
	traces := []trace{}
	index := map[string]int{}
	for i, k := range d["device_kind"] {
		kind := microwaveInteger(k, 1, 5, "其他元件类型")
		id := sodiumInteger(d["device_trace"][i], "曲线编号")
		if id < 1 {
			fail("曲线编号需正整数")
		}
		u, current := d["device_v"][i], d["device_ma"][i]
		if u.Abs().GreaterThan(n(5)) || current.Abs().GreaterThan(pos(p["device_current_limit_ma"], "选测额定电流")) {
			fail("其他元件超本次量程")
		}
		key := fmt.Sprintf("%d_%d", kind, id)
		j, ok := index[key]
		if !ok {
			j = len(traces)
			index[key] = j
			traces = append(traces, trace{kind: kind, id: id})
		}
		traces[j].x = append(traces[j].x, u)
		traces[j].y = append(traces[j].y, current)
	}
	for j, t := range traces {
		if len(t.x) < 3 {
			fail("每条元件曲线至少三点")
		}
		prefix := fmt.Sprintf("nl_device_%d", j+1)
		put(f, prefix+"_kind", n(t.kind))
		put(f, prefix+"_id", n(t.id))
		coursePlot(f, prefix+"_points", t.x, t.y)
		for _, target := range []int{1, 76} {
			if t.kind != 1 {
				continue
			}
			slopes := []D{}
			for i := 1; i < len(t.x); i++ {
				a, b := t.y[i-1].Neg(), t.y[i].Neg()
				if t.x[i-1].IsPositive() || t.x[i].IsPositive() || a.IsNegative() || b.IsNegative() || a.Equal(b) {
					continue
				}
				lo, hi := a, b
				if lo.GreaterThan(hi) {
					lo, hi = hi, lo
				}
				if n(target).LessThan(lo) || n(target).GreaterThan(hi) {
					continue
				}
				slopes = append(slopes, div(t.x[i].Sub(t.x[i-1]), t.y[i].Sub(t.y[i-1]).Shift(-3)))
			}
			key := fmt.Sprintf("%s_r_%dma", prefix, target)
			if len(slopes) == 1 {
				put(f, key, slopes[0])
			} else if len(slopes) == 0 {
				f[key] = "实测反向点未包围该电流"
			} else {
				f[key] = "多个相邻区间包围该点，需人工选定局部段"
			}
		}
	}
	put(f, "nl_device_count", n(len(traces)))
	for kind := 1; kind <= 5; kind++ {
		x, y := []D{}, []D{}
		for i, k := range d["application_kind"] {
			id := microwaveInteger(k, 1, 5, "应用电路类型")
			if id == kind {
				x = append(x, nonneg(d["application_time_s"][i], "时刻"))
				y = append(y, d["application_voltage_v"][i])
			}
		}
		if len(x) == 0 {
			continue
		}
		if len(x) < 3 {
			fail("每种应用波形至少三点")
		}
		microwaveIncreasing(x, "实际应用波形时刻")
		prefix := fmt.Sprintf("nl_application_%d", kind)
		coursePlot(f, prefix+"_points", x, y)
		put(f, prefix+"_mean", mean(y))
		lo, hi := y[0], y[0]
		for _, v := range y {
			if v.LessThan(lo) {
				lo = v
			}
			if v.GreaterThan(hi) {
				hi = v
			}
		}
		put(f, prefix+"_peak_to_peak", hi.Sub(lo))
	}
}
