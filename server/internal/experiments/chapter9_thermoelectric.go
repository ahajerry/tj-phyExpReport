package experiments

func thermoDifference(hot, cold D) D {
	courseTemp(hot, n(110))
	courseTemp(cold, n(110))
	return pos(hot.Sub(cold), "高低温端温差")
}
func thermoelectricEffect(f map[string]string, d map[string][]D, p map[string]D) {
	for _, kind := range []string{"base", "vary"} {
		for _, material := range []string{"constantan", "nichrome", "n", "p"} {
			key := kind + "_" + material
			xs, vs, avg, coeff := []D{}, []D{}, []D{}, []D{}
			for i, h := range d[key+"_hot_c"] {
				cold := d[key+"_cold_c"][i]
				delta := thermoDifference(h, cold)
				voltage := d[key+"_voltage_uv"][i]
				s := div(voltage, delta)
				reference := d[key+"_reference"][i]
				if reference.IsZero() {
					fail("材料参考塞贝克系数不能为零，请填写相应温度和电极极性的真实参考值")
				}
				chapterRow(f, key+"_delta_k", i, delta)
				chapterRow(f, key+"_coefficient", i, s)
				chapterRow(f, key+"_error_percent", i, div(s.Sub(reference), reference.Abs()).Mul(n(100)))
				xs = append(xs, delta)
				vs = append(vs, voltage)
				avg = append(avg, div(h.Add(cold), n(2)))
				coeff = append(coeff, s)
			}
			coursePlot(f, "te_"+key+"_points", xs, vs)
			coursePlot(f, "te_"+key+"_temperature_points", avg, coeff)
			if kind == "base" && len(xs) >= 3 {
				distinct := map[string]bool{}
				for _, v := range xs {
					distinct[v.String()] = true
				}
				if len(distinct) > 1 {
					chapterLinear(f, "te_"+key, xs, vs)
					f["te_"+key+"_fit_available"] = "1"
				}
			}
		}
	}
	for _, law := range []string{"homogeneous", "conductor", "electrode"} {
		key := "law_" + law
		for i, h := range d[key+"_hot_c"] {
			delta := thermoDifference(h, d[key+"_cold_c"][i])
			chapterRow(f, key+"_delta_k", i, delta)
			res := d[key+"_ab_uv"][i].Sub(d[key+"_ac_uv"][i])
			if law == "electrode" {
				res = res.Add(d[key+"_bc_uv"][i])
			}
			chapterRow(f, key+"_residual_uv", i, res)
		}
	}
	for i, t0 := range d["law_temperature_t0_c"] {
		t1, t2 := d["law_temperature_t1_c"][i], d["law_temperature_t2_c"][i]
		thermoDifference(t1, t0)
		thermoDifference(t2, t1)
		chapterRow(f, "law_temperature_residual_uv", i, d["law_temperature_e20_uv"][i].Sub(d["law_temperature_e21_uv"][i]).Sub(d["law_temperature_e10_uv"][i]))
	}
	powers := []D{}
	for i, v := range d["open_heater_v"] {
		pos(v, "加热输入电压")
		if v.GreaterThan(n(30)) {
			fail("TEG加热输入电压超过讲义30V范围")
		}
		power := v.Mul(pos(d["open_heater_a"][i], "加热输入电流"))
		nonneg(d["open_voltage_v"][i], "按正向接线的开路电压")
		powers = append(powers, power)
		chapterRow(f, "open_input_w", i, power)
	}
	chapterLinear(f, "te_open", powers, d["open_voltage_v"])
	if p["load_heater_voltage_v"].GreaterThan(n(30)) {
		fail("负载扫描加热设定电压超过30V")
	}
	minP, maxP := d["load_input_w"][0], d["load_input_w"][0]
	for i, v := range d["load_voltage_v"] {
		pos(v, "输出电压")
		current := pos(d["load_current_a"][i], "输出电流")
		power := pos(d["load_input_w"][i], "加热器输入功率")
		load := pos(d["load_resistance_ohm"][i], "负载电阻")
		output := v.Mul(current)
		if output.GreaterThan(power) {
			fail("电输出功率不能大于所填加热器电输入功率，请检查单位和工况")
		}
		chapterRow(f, "load_output_w", i, output)
		chapterRow(f, "load_electrical_ratio_percent", i, div(output, power).Mul(n(100)))
		chapterRow(f, "load_measured_r_ohm", i, div(v, current))
		chapterRow(f, "load_r_difference_ohm", i, div(v, current).Sub(load))
		if power.LessThan(minP) {
			minP = power
		}
		if power.GreaterThan(maxP) {
			maxP = power
		}
	}
	fit := chapterLinear(f, "te_load", d["load_current_a"], d["load_voltage_v"])
	if !fit.slope.IsNegative() {
		fail("TEG输出U-I斜率须为负，请检查接线与负载扫描工况")
	}
	pos(fit.intercept, "TEG外推开路电压")
	put(f, "te_internal_r_ohm", fit.slope.Neg())
	put(f, "te_internal_r_u_ohm", fit.slopeU)
	put(f, "te_load_input_min_w", minP)
	put(f, "te_load_input_max_w", maxP)
}
