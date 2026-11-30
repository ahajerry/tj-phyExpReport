package experiments

func jouleEquivalent(f map[string]string, d map[string][]D, p map[string]D) {
	microwaveIncreasing(d["time_s"], "实际加热记录时刻")
	times := d["time_s"]
	step := times[1].Sub(times[0])
	temperatures := []D{}
	A, B := dec(".0039083"), dec("-.0000005775")
	pos(p["ambient_c"].Add(dec("273.15")), "环境绝对温度")
	for i, t := range times {
		nonneg(t, "实际记录时刻")
		if i > 0 && !t.Sub(times[i-1]).Equal(step) {
			fail("本课程一元散热修正需等时间间隔实际记录")
		}
		voltage := pos(d["pt_voltage_v"][i], "PT1000实测电压")
		if voltage.GreaterThan(dec("1.9999")) {
			fail("PT测量电压超过讲义1.9999V电压表上限")
		}
		resistance := div(voltage, p["pt_current_ma"].Shift(-3))
		delta := div(resistance, p["pt_r0_ohm"]).Sub(one)
		root := sqrt(sq(A).Add(n(4).Mul(B).Mul(delta)))
		temperature := div(delta.Mul(n(2)), A.Add(root))
		if temperature.IsNegative() || temperature.GreaterThan(n(650)) {
			fail("课程PT1000分度式仅采用0至650℃")
		}
		temperatures = append(temperatures, temperature)
		chapterRow(f, "joule_resistance_ohm", i, resistance)
		chapterRow(f, "joule_temperature_c", i, temperature)
	}
	startP := p["heater_start_v"].Mul(p["heater_start_a"])
	endP := p["heater_end_v"].Mul(p["heater_end_a"])
	voltage := div(p["heater_start_v"].Add(p["heater_end_v"]), n(2))
	current := div(p["heater_start_a"].Add(p["heater_end_a"]), n(2))
	power := voltage.Mul(current)
	for _, key := range []string{"heater_start_a", "heater_end_a"} {
		if p[key].GreaterThan(dec(".5")) {
			fail("加热电流超过讲义0.500A量程")
		}
	}
	capacity := p["water_mass_g"].Mul(p["water_c_j_g_k"]).Add(p["cup_mass_g"].Mul(p["cup_c_j_g_k"])).Add(p["heater_capacity_j_k"])
	x, y, midTimes := []D{}, []D{}, []D{}
	for i := 1; i < len(times); i++ {
		mid := div(temperatures[i].Add(temperatures[i-1]), n(2))
		delta := mid.Sub(p["ambient_c"])
		rate := div(temperatures[i].Sub(temperatures[i-1]), step)
		x = append(x, delta)
		y = append(y, rate)
		midTimes = append(midTimes, div(times[i].Add(times[i-1]), n(2)))
		chapterRow(f, "joule_mid_time_s", i-1, midTimes[i-1])
		chapterRow(f, "joule_mid_temperature_c", i-1, mid)
		chapterRow(f, "joule_excess_k", i-1, delta)
		chapterRow(f, "joule_rate_k_s", i-1, rate)
	}
	fit := chapterLinear(f, "joule_cooling", x, y)
	pos(fit.intercept, "零温差加热率截距")
	if fit.slope.IsPositive() {
		fail("拟合散热斜率为正，当前牛顿冷却修正模型不适用，请核对环境/电功率和数据")
	}
	corrected := div(power, capacity.Mul(fit.intercept))
	uncorrected := div(power.Mul(times[len(times)-1].Sub(times[0])), capacity.Mul(pos(temperatures[len(times)-1].Sub(temperatures[0]), "记录区间实际温升")))
	for field, value := range map[string]D{"capacity_j_k": capacity, "mean_voltage_v": voltage, "mean_current_a": current, "power_w": power, "start_power_w": startP, "end_power_w": endP, "cooling_per_s": fit.slope.Neg(), "corrected_si": corrected, "corrected_stat_u": div(corrected.Mul(fit.interceptU), fit.intercept), "uncorrected_si": uncorrected, "corrected_j_cal": corrected.Mul(dec("4.1868")), "uncorrected_j_cal": uncorrected.Mul(dec("4.1868"))} {
		put(f, "joule_"+field, value)
	}
	chapterError(f, "joule_corrected_error_pct", corrected, one)
	chapterError(f, "joule_uncorrected_error_pct", uncorrected, one)
	coursePlot(f, "joule_temperature_points", times, temperatures)
}
