package experiments

import (
	"fmt"
	"sort"
)

func heatEngineTemperatures(hot, cold D) (D, D, D) {
	H := pos(hot.Add(dec("273.15")), "热端绝对温度")
	C := pos(cold.Add(dec("273.15")), "冷端绝对温度")
	delta := pos(H.Sub(C), "冷热端正温差")
	return H, delta, div(delta, H)
}
func airHeatEngine(f map[string]string, d map[string][]D, p map[string]D) {
	x, y := []D{}, []D{}
	for i, hot := range d["scan_hot_c"] {
		H, delta, ratio := heatEngineTemperatures(hot, d["scan_cold_c"][i])
		pos(d["scan_heater_v"][i], "加热电压")
		speed := div(pos(d["scan_rpm"][i], "实际rpm"), n(60))
		work := pos(d["scan_area_v2"][i], "完整循环面积").Mul(p["cycle_area_j_v2"])
		proxy := div(speed.Mul(work), delta)
		x = append(x, ratio)
		y = append(y, proxy)
		for field, value := range map[string]D{"hot_k": H, "delta_k": delta, "carnot_ratio": ratio, "speed_r_s": speed, "work_j": work, "indicated_w": speed.Mul(work), "proxy_w_k": proxy} {
			chapterRow(f, "engine_scan_"+field, i, value)
		}
	}
	chapterLinear(f, "engine_carnot_proxy", x, y)
	unit := microwaveInteger(p["torque_unit"], 1, 2, "力矩单位")
	speeds, powers, etas, torques, inputs := []D{}, []D{}, []D{}, []D{}, []D{}
	for i, rpm := range d["load_rpm"] {
		_, delta, ratio := heatEngineTemperatures(d["load_hot_c"][i], d["load_cold_c"][i])
		nonneg(rpm, "负载rpm")
		speed := div(rpm, n(60))
		torque := nonneg(d["load_torque_raw"][i], "负载力矩")
		if unit == 2 {
			torque = torque.Shift(-3)
		}
		input := pos(d["load_heater_v"][i], "实际加热电压").Mul(pos(d["load_heater_a"][i], "实际加热电流"))
		power := n(2).Mul(pi).Mul(speed).Mul(torque)
		eta := div(power, input).Mul(n(100))
		speeds = append(speeds, rpm)
		powers = append(powers, power)
		etas = append(etas, eta)
		torques = append(torques, torque)
		inputs = append(inputs, input)
		for field, value := range map[string]D{"delta_k": delta, "carnot_pct": ratio.Mul(n(100)), "speed_r_s": speed, "torque_nm": torque, "input_w": input, "output_w": power, "electric_efficiency_pct": eta} {
			chapterRow(f, "engine_load_"+field, i, value)
		}
		state := "电输入到轴输出效率；热端实际吸热未独立测量"
		if eta.GreaterThan(ratio.Mul(n(100))) {
			state = "电到轴效率超过按本次温度计算的卡诺比，需核对单位、稳态及读数；未截断"
		}
		f[fmt.Sprintf("engine_load_state_%02d", i+1)] = state
	}
	coursePlot(f, "engine_output_speed_points", speeds, powers)
	coursePlot(f, "engine_efficiency_speed_points", speeds, etas)
	coursePlot(f, "engine_output_torque_points", torques, powers)
	best := 0
	minInput, maxInput := inputs[0], inputs[0]
	for i, v := range powers {
		if v.GreaterThan(powers[best]) {
			best = i
		}
		if inputs[i].LessThan(minInput) {
			minInput = inputs[i]
		}
		if inputs[i].GreaterThan(maxInput) {
			maxInput = inputs[i]
		}
	}
	put(f, "engine_max_measured_w", powers[best])
	put(f, "engine_max_measured_rpm", speeds[best])
	put(f, "engine_load_input_min_w", minInput)
	put(f, "engine_load_input_max_w", maxInput)
	groups := map[int][]int{}
	keys := []int{}
	for i, v := range d["pv_scan_index"] {
		index := microwaveInteger(v, 1, len(x), "XY对应空载组行号")
		if groups[index] == nil {
			keys = append(keys, index)
		}
		groups[index] = append(groups[index], i)
	}
	sort.Ints(keys)
	for groupIndex, id := range keys {
		rows := groups[id]
		if len(rows) < 5 {
			fail("完整XY循环至少5点，不将单线段当整圈")
		}
		xs, ys := []D{}, []D{}
		for _, i := range rows {
			xs = append(xs, d["pv_x_v"][i])
			ys = append(ys, d["pv_y_v"][i])
		}
		area := zero
		for i := range xs {
			j := (i + 1) % len(xs)
			area = area.Add(div(ys[i].Add(ys[j]).Mul(xs[j].Sub(xs[i])), n(2)))
		}
		pos(area.Abs(), "非退化循环面积")
		chapterRow(f, "engine_pv_scan", groupIndex, n(id))
		chapterRow(f, "engine_pv_signed_v2", groupIndex, area)
		chapterRow(f, "engine_pv_work_j", groupIndex, area.Abs().Mul(p["cycle_area_j_v2"]))
		chapterRow(f, "engine_pv_gap_v", groupIndex, hypot(xs[len(xs)-1].Sub(xs[0]), ys[len(ys)-1].Sub(ys[0])))
		chapterRow(f, "engine_pv_area_difference_pct", groupIndex, div(area.Abs().Sub(d["scan_area_v2"][id-1]), d["scan_area_v2"][id-1]).Mul(n(100)))
		xs = append(xs, xs[0])
		ys = append(ys, ys[0])
		coursePlot(f, fmt.Sprintf("engine_pv_%02d_points", groupIndex+1), xs, ys)
	}
	f["engine_pv_count"] = fmt.Sprint(len(keys))
}
