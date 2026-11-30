package experiments

import (
	"fmt"
	"sort"
)

func doppler(f map[string]string, d map[string][]D, p map[string]D) {
	T := pos(p["temperature_c"].Add(n(273)), "课程温度关联式273+t")
	theory := n(331).Mul(sqrt(div(T, n(273))))
	put(f, "doppler_theory_c", theory)
	f0 := p["source_hz"]
	reflectionModel := microwaveInteger(p["reflection_model"], 1, 2, "反射模型")
	speeds := map[int]D{1: theory}
	for _, kind := range []string{"direct", "reflection"} {
		velocity, freq := d[kind+"_velocity_m_s"], d[kind+"_frequency_hz"]
		courseUnique(velocity, "各次实际光电门速度")
		for i, v := range velocity {
			pos(freq[i], "接收频率")
			if !v.Abs().LessThan(theory) {
				fail("光电门速度必须低于声速")
			}
		}
		fit := chapterLinear(f, "doppler_"+kind, velocity, freq)
		slope := pos(fit.slope, "频率对有符号速度斜率")
		c := div(f0, slope)
		if kind == "reflection" {
			c = c.Mul(n(2))
			z := []D{}
			for _, value := range freq {
				z = append(z, div(value.Sub(f0), value.Add(f0)))
			}
			exact := chapterLinear(f, "doppler_reflection_exact", velocity, z)
			put(f, "doppler_reflection_exact_c", div(one, pos(exact.slope, "精确反射变换斜率")))
			if reflectionModel == 2 {
				c = div(one, exact.slope)
			}
		}
		put(f, "doppler_"+kind+"_c", c)
		chapterError(f, "doppler_"+kind+"_error_pct", c, theory)
		if kind == "direct" {
			speeds[2] = c
		} else {
			speeds[3] = c
		}
	}
	soundMode := microwaveInteger(p["velocity_sound_mode"], 1, 3, "速度换算声速来源")
	sound := speeds[soundMode]
	put(f, "doppler_used_c", sound)
	velocity := func(freq D, reflection bool) D {
		pos(freq, "实际接收频率")
		if reflection {
			if reflectionModel == 2 {
				return sound.Mul(div(freq.Sub(f0), freq.Add(f0)))
			}
			return div(sound.Mul(div(freq, f0).Sub(one)), n(2))
		}
		return sound.Mul(div(freq, f0).Sub(one))
	}
	fitSeries := func(prefix string, time, freq, use []D, reflection bool) chapterFit {
		microwaveIncreasing(time, "同试次采样时刻")
		selectedX, selectedY, allV := []D{}, []D{}, []D{}
		started, ended := false, false
		for i, t := range time {
			nonneg(t, "实际采样时刻")
			v := velocity(freq[i], reflection)
			allV = append(allV, v)
			chapterRow(f, prefix+"_velocity_m_s", i, v)
			flag := microwaveInteger(use[i], 0, 1, "拟合选用")
			if flag == 1 {
				if ended {
					fail("拟合选用须为一个连续实际区间")
				}
				started = true
				selectedX = append(selectedX, t)
				selectedY = append(selectedY, v)
			} else if started {
				ended = true
			}
		}
		coursePlot(f, prefix+"_all_points", time, allV)
		return chapterLinear(f, prefix, selectedX, selectedY)
	}
	fall := fitSeries("doppler_fall", d["fall_time_s"], d["fall_frequency_hz"], d["fall_use"], false)
	pos(fall.slope, "自由落体朝声源方向加速度")
	chapterError(f, "doppler_fall_g_error_pct", fall.slope, p["reference_g"])
	microwaveIncreasing(d["spring_time_s"], "简谐采样时刻")
	springV := []D{}
	for i, t := range d["spring_time_s"] {
		nonneg(t, "简谐实际时刻")
		v := velocity(d["spring_frequency_hz"][i], false)
		springV = append(springV, v)
		chapterRow(f, "doppler_spring_velocity_m_s", i, v)
	}
	coursePlot(f, "doppler_spring_velocity_points", d["spring_time_s"], springV)
	microwaveIncreasing(d["spring_peak_cycle"], "同相位峰累计周期")
	microwaveIncreasing(d["spring_peak_time_s"], "同相位峰时刻")
	for i, cycle := range d["spring_peak_cycle"] {
		microwaveInteger(cycle, 0, 100000, "累计周期号")
		t := d["spring_peak_time_s"][i]
		if t.LessThan(d["spring_time_s"][0]) || t.GreaterThan(d["spring_time_s"][len(springV)-1]) {
			fail("同相位峰须在实际采样范围内")
		}
	}
	last := len(d["spring_peak_cycle"]) - 1
	period := div(d["spring_peak_time_s"][last].Sub(d["spring_peak_time_s"][0]), d["spring_peak_cycle"][last].Sub(d["spring_peak_cycle"][0]))
	put(f, "doppler_spring_period_s", period)
	omega := div(n(2).Mul(pi), period)
	springK := div(p["spring_added_kg"].Mul(p["reference_g"]), p["spring_extension_m"])
	expectedOmega := sqrt(div(springK, p["spring_oscillator_kg"]))
	put(f, "doppler_spring_k", springK)
	put(f, "doppler_spring_omega", omega)
	put(f, "doppler_spring_theory_omega", expectedOmega)
	chapterError(f, "doppler_spring_error_pct", omega, expectedOmega)
	for _, key := range []string{"vertical_friction", "horizontal_friction"} {
		if p[key].IsNegative() || !p[key].LessThan(one) {
			fail("滑轮摩擦系数须0至1开区间内")
		}
	}
	nonneg(p["pulley_equivalent_kg"], "滑轮等效质量")
	angle := p["horizontal_angle_deg"]
	if !angle.Abs().LessThan(n(90)) {
		fail("导轨倾角绝对值须小于90度")
	}
	groups := map[string][]int{}
	keys := []string{}
	for i, trial := range d["newton_trial"] {
		id := microwaveInteger(trial, 1, 100, "牛顿试次编号")
		layout := microwaveInteger(d["newton_layout"][i], 1, 3, "牛顿布局")
		key := fmt.Sprintf("%02d_%03d", layout, id)
		if groups[key] == nil {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], i)
	}
	sort.Strings(keys)
	layouts := map[int][]int{}
	ratios, accelerations := map[int]D{}, map[int]D{}
	for groupIndex, key := range keys {
		rows := groups[key]
		layout := int(d["newton_layout"][rows[0]].IntPart())
		mass := pos(d["newton_mass_kg"][rows[0]], "砝码托与砝码质量")
		time, freq, use := []D{}, []D{}, []D{}
		for _, i := range rows {
			if !d["newton_mass_kg"][i].Equal(mass) {
				fail("同布局同试次的质量m须保持一致")
			}
			time = append(time, d["newton_time_s"][i])
			freq = append(freq, d["newton_frequency_hz"][i])
			use = append(use, d["newton_use"][i])
			chapterRow(f, "doppler_newton_group", i, n(groupIndex+1))
		}
		fit := fitSeries(fmt.Sprintf("doppler_newton_%02d", groupIndex+1), time, freq, use, layout == 3)
		M, C := p["vertical_M_kg"], p["vertical_friction"]
		numerator := one.Sub(C).Mul(M).Sub(mass)
		denominator := one.Sub(C).Mul(M).Add(mass).Add(p["pulley_equivalent_kg"])
		if layout > 1 {
			if layout == 2 {
				M = p["horizontal_direct_M_kg"]
			} else {
				M = p["horizontal_reflect_M_kg"]
			}
			pos(M, "该水平布局实际小车质量")
			C = p["horizontal_friction"]
			numerator = one.Sub(C).Mul(mass).Add(M.Mul(microwaveSin(div(angle.Mul(pi), n(180)))))
			denominator = one.Sub(C).Mul(mass).Add(M).Add(p["pulley_equivalent_kg"])
		}
		ratio := div(pos(numerator, "所选运动方向有效驱动力质量项"), denominator)
		ratios[groupIndex] = ratio
		accelerations[groupIndex] = fit.slope
		for field, value := range map[string]D{"layout": n(layout), "trial": d["newton_trial"][rows[0]], "mass_kg": mass, "ratio": ratio, "acceleration": fit.slope, "acceleration_u": fit.slopeU} {
			chapterRow(f, "doppler_newton_"+field, groupIndex, value)
		}
		layouts[layout] = append(layouts[layout], groupIndex)
	}
	if len(layouts[1]) < 4 {
		fail("竖直牛顿实验须4组不同砝码质量")
	}
	for layout, indices := range layouts {
		if len(indices) < 4 {
			fail("每个已做牛顿布局须4组不同砝码质量")
		}
		x, y, masses := []D{}, []D{}, []D{}
		for _, i := range indices {
			rows := groups[keys[i]]
			masses = append(masses, d["newton_mass_kg"][rows[0]])
			x = append(x, ratios[i])
			y = append(y, accelerations[i])
		}
		courseUnique(masses, "各组不同砝码质量")
		fit := chapterLinear(f, fmt.Sprintf("doppler_newton_layout_%02d", layout), x, y)
		pos(fit.slope, "牛顿关系拟合重力加速度")
		chapterError(f, fmt.Sprintf("doppler_newton_layout_%02d_error_pct", layout), fit.slope, p["reference_g"])
	}
	f["doppler_newton_group_count"] = fmt.Sprint(len(keys))
}
