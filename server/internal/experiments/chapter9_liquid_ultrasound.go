package experiments

import "math"

func liquidLog(v D) D { return floatD(math.Log(fl(pos(v, "取对数的幅值或比值")))) }

func liquidUltrasound(f map[string]string, d map[string][]D, p map[string]D) {
	fitEnabled := microwaveInteger(p["fit_enabled"], 0, 1, "拟合法开关")
	for _, key := range []string{"water", "glycerol50", "glycerol75", "custom"} {
		positions := d[key+"_position_mm"]
		if len(positions) == 0 {
			continue
		}
		if len(positions) < 6 || len(positions)%2 != 0 {
			fail("每种液体逐差需偶数个实际位置且不少于6")
		}
		microwaveIncreasing(positions, "沿传播距离增大的位置")
		microwaveIncreasing(d[key+"_arrival_us"], "同一反射回波时刻")
		for _, temp := range []string{"start", "end"} {
			v := p[key+"_"+temp+"_c"]
			if v.IsNegative() || v.GreaterThan(n(100)) {
				fail("本液体声速关联式输入限定0至100℃，其他温区须另核对参考")
			}
		}
		temp := div(p[key+"_start_c"].Add(p[key+"_end_c"]), n(2))
		put(f, "lus_"+key+"_temperature_c", temp)
		reference := zero
		switch key {
		case "water":
			reference = dec("1402.385").Add(dec("5.038813").Mul(temp)).Sub(dec(".05799136").Mul(temp.Pow(n(2)))).Add(dec(".0003287156").Mul(temp.Pow(n(3)))).Sub(dec(".000001398845").Mul(temp.Pow(n(4)))).Add(dec(".000000002787860").Mul(temp.Pow(n(5))))
		case "glycerol50":
			reference = dec("1724.362").Add(dec(".576289").Mul(temp)).Sub(dec(".01436477").Mul(sq(temp)))
		case "glycerol75":
			reference = dec("1881.335").Add(dec("1.228554").Mul(temp)).Sub(dec(".005159514").Mul(sq(temp)))
		case "custom":
			reference = pos(p["custom_reference_m_s"], "自选液体独立参考声速")
		}
		put(f, "lus_"+key+"_reference_m_s", reference)
		m := len(positions) / 2
		distances, times, logs := []D{}, []D{}, []D{}
		travel, amplitudeLog := []D{}, []D{}
		for i, posn := range positions {
			pos(d[key+"_arrival_us"][i], "实际反射时刻")
			amp := pos(d[key+"_amplitude_mv"][i], "回波峰峰值")
			travel = append(travel, posn.Mul(n(2)))
			amplitudeLog = append(amplitudeLog, liquidLog(amp))
			if i < m {
				distance := positions[i+m].Sub(posn).Mul(n(2))
				time := pos(d[key+"_arrival_us"][i+m].Sub(d[key+"_arrival_us"][i]), "逐差声时")
				v := liquidLog(div(amp, pos(d[key+"_amplitude_mv"][i+m], "配对回波幅值")))
				distances = append(distances, distance)
				times = append(times, time)
				logs = append(logs, v)
				chapterRow(f, "lus_"+key+"_distance_mm", i, distance)
				chapterRow(f, "lus_"+key+"_time_us", i, time)
				chapterRow(f, "lus_"+key+"_log_ratio", i, v)
				chapterRow(f, "lus_"+key+"_speed_m_s", i, div(distance.Mul(n(1000)), time))
				chapterRow(f, "lus_"+key+"_alpha_np_cm", i, div(v, distance.Shift(-1)))
			}
		}
		md, mt, mv := mean(distances), mean(times), mean(logs)
		speed := div(md.Mul(n(1000)), mt)
		alpha := div(mv, md.Shift(-1))
		uD := div(p["instrument_delta_mm"].Mul(n(2)), sqrt(div(n(3*m), n(2))))
		uc := speed.Mul(sqrt(sq(div(sem(times), mt)).Add(sq(div(uD, md)))))
		// Absolute derivatives remain finite for zero mean log ratio/attenuation.
		ua := sqrt(sq(div(sem(logs), md.Shift(-1))).Add(sq(div(mv.Mul(sem(distances).Shift(-1)), sq(md.Shift(-1))))).Add(sq(div(mv.Mul(uD.Shift(-1)), sq(md.Shift(-1))))))
		for field, value := range map[string]D{"speed_m_s": speed, "speed_u_m_s": uc, "alpha_np_cm": alpha, "alpha_u_np_cm": ua, "alpha_db_cm": alpha.Mul(dec("8.686")), "alpha_u_db_cm": ua.Mul(dec("8.686")), "mean_distance_mm": md, "mean_time_us": mt, "mean_log_ratio": mv, "distance_b_mm": uD} {
			put(f, "lus_"+key+"_"+field, value)
		}
		chapterError(f, "lus_"+key+"_speed_error_pct", speed, reference)
		if alpha.IsNegative() {
			f["lus_"+key+"_state"] = "表观衰减为负，需核对增益、几何与噪声，不能解释为被动液体吸收增益"
		} else {
			f["lus_"+key+"_state"] = "按本次声压幅比得到表观衰减，未自动扣除几何扩散"
		}
		coursePlot(f, "lus_"+key+"_time_points", travel, d[key+"_arrival_us"])
		coursePlot(f, "lus_"+key+"_log_points", travel, amplitudeLog)
		if fitEnabled == 1 {
			tf := chapterLinear(f, "lus_"+key+"_time", travel, d[key+"_arrival_us"])
			pos(tf.slope, "声时拟合斜率")
			put(f, "lus_"+key+"_fit_speed_m_s", div(n(1000), tf.slope))
			put(f, "lus_"+key+"_fit_speed_u_m_s", div(n(1000).Mul(tf.slopeU), sq(tf.slope)))
			af := chapterLinear(f, "lus_"+key+"_log", travel, amplitudeLog)
			put(f, "lus_"+key+"_fit_alpha_np_cm", af.slope.Neg().Mul(n(10)))
			put(f, "lus_"+key+"_fit_alpha_u_np_cm", af.slopeU.Mul(n(10)))
		}
	}
}
