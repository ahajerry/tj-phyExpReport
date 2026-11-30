package experiments

import (
	"fmt"
	"sort"
)

func dynamicsGroups(d map[string][]D, kindKey, trialKey string, maxKind int) (map[string][]int, []string) {
	groups := map[string][]int{}
	keys := []string{}
	for i, v := range d[kindKey] {
		kind := microwaveInteger(v, 1, maxKind, "本次实验类型")
		trial := microwaveInteger(d[trialKey][i], 1, 1000, "本次试次编号")
		key := fmt.Sprintf("%02d_%04d", kind, trial)
		if groups[key] == nil {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], i)
	}
	sort.Strings(keys)
	return groups, keys
}
func smartCartDynamics(f map[string]string, d map[string][]D, p map[string]D) {
	microwaveIncreasing(d["pre_time_s"], "预备实际时间")
	for _, t := range d["pre_time_s"] {
		nonneg(t, "实际时刻")
	}
	pre := chapterLinear(f, "cart_pre_position", d["pre_time_s"], d["pre_position_m"])
	put(f, "cart_pre_velocity_mean", mean(d["pre_velocity_m_s"]))
	put(f, "cart_pre_acceleration_mean", mean(d["pre_acceleration_m_s2"]))
	put(f, "cart_pre_velocity_difference", pre.slope.Sub(mean(d["pre_velocity_m_s"])))
	coursePlot(f, "cart_pre_velocity_points", d["pre_time_s"], d["pre_velocity_m_s"])
	coursePlot(f, "cart_pre_acceleration_points", d["pre_time_s"], d["pre_acceleration_m_s2"])
	groups, keys := dynamicsGroups(d, "newton_kind", "newton_trial", 2)
	accelerations, forces, masses := map[int][]D{}, map[int][]D{}, map[int][]D{}
	hangers := map[int][]D{}
	for groupIndex, key := range keys {
		rows := groups[key]
		first := rows[0]
		kind := int(d["newton_kind"][first].IntPart())
		mass := pos(d["newton_cart_kg"][first], "实际车总质量")
		hanger := pos(d["newton_hanger_kg"][first], "实际挂码质量")
		allT, allX, allF, fitT, fitX, fitF := []D{}, []D{}, []D{}, []D{}, []D{}, []D{}
		started, ended := false, false
		for _, i := range rows {
			if !d["newton_cart_kg"][i].Equal(mass) || !d["newton_hanger_kg"][i].Equal(hanger) {
				fail("同一牛顿试次质量设置须一致")
			}
			t := nonneg(d["newton_time_s"][i], "实际采样时刻")
			force := d["newton_force_n"][i].Sub(p["force_zero_n"])
			allT = append(allT, t)
			allX = append(allX, d["newton_position_m"][i])
			allF = append(allF, force)
			use := microwaveInteger(d["newton_use"][i], 0, 1, "选用标记")
			if use == 1 {
				if ended {
					fail("牛顿拟合选用须为一个连续区间")
				}
				started = true
				fitT = append(fitT, t)
				fitX = append(fitX, d["newton_position_m"][i])
				fitF = append(fitF, force)
			} else if started {
				ended = true
			}
			chapterRow(f, "cart_newton_row_group", i, n(groupIndex+1))
		}
		microwaveIncreasing(allT, "同一试次时间")
		prefix := fmt.Sprintf("cart_newton_%02d", groupIndex+1)
		q := courseQuadraticFit(f, prefix, fitT, fitX)
		a := pos(q.c.Mul(n(2)), "沿牵引方向加速度")
		force := pos(mean(fitF), "所选实际平均牵引力")
		coursePlot(f, prefix+"_all_points", allT, allX)
		coursePlot(f, prefix+"_force_points", allT, allF)
		for field, value := range map[string]D{"kind": n(kind), "trial": d["newton_trial"][first], "mass_kg": mass, "hanger_kg": hanger, "acceleration": a, "force_mean_n": force, "force_mean_u_n": sem(fitF), "apparent_mass_kg": div(force, a)} {
			chapterRow(f, "cart_newton_"+field, groupIndex, value)
		}
		accelerations[kind] = append(accelerations[kind], a)
		forces[kind] = append(forces[kind], force)
		masses[kind] = append(masses[kind], mass)
		hangers[kind] = append(hangers[kind], hanger)
	}
	f["cart_newton_count"] = fmt.Sprint(len(keys))
	if len(accelerations[1]) < 3 || len(accelerations[2]) < 3 {
		fail("牛顿两部分均须至少3个实际试次")
	}
	for _, m := range masses[1] {
		if !m.Equal(masses[1][0]) {
			fail("变拉力部分须保持同一车总质量")
		}
	}
	courseUnique(hangers[1], "变拉力部分挂码质量")
	forceFit := chapterLinear(f, "cart_force_acceleration", accelerations[1], forces[1])
	pos(forceFit.slope, "T对a测量质量")
	chapterError(f, "cart_force_mass_error_pct", forceFit.slope, p["reference_cart_kg"])
	courseUnique(masses[2], "变质量部分实际车总质量")
	inverse := []D{}
	for i, m := range masses[2] {
		if !hangers[2][i].Equal(hangers[2][0]) {
			fail("变质量部分须保持同一挂码总质量")
		}
		inverse = append(inverse, div(one, m))
	}
	chapterLinear(f, "cart_inverse_mass", inverse, accelerations[2])
	coursePlot(f, "cart_variable_mass_force_points", masses[2], forces[2])
	collisionGroups, collisionKeys := dynamicsGroups(d, "collision_kind", "collision_trial", 3)
	counts := map[int]int{}
	for groupIndex, key := range collisionKeys {
		rows := collisionGroups[key]
		first := rows[0]
		kind := int(d["collision_kind"][first].IntPart())
		counts[kind]++
		mr, mb := pos(d["collision_red_kg"][first], "红车实际质量"), pos(d["collision_blue_kg"][first], "蓝车实际质量")
		times, red, blue := []D{}, []D{}, []D{}
		rv, bv := map[int][]D{}, map[int][]D{}
		stage := 0
		for _, i := range rows {
			if !d["collision_red_kg"][i].Equal(mr) || !d["collision_blue_kg"][i].Equal(mb) {
				fail("同一碰撞试次两车质量须一致")
			}
			phase := microwaveInteger(d["collision_phase"][i], 0, 2, "碰撞阶段")
			if phase > 0 {
				if phase < stage {
					fail("碰撞前后选区顺序不能倒置")
				}
				stage = phase
				rv[phase] = append(rv[phase], d["collision_red_m_s"][i])
				bv[phase] = append(bv[phase], d["collision_blue_m_s"][i])
			}
			times = append(times, nonneg(d["collision_time_s"][i], "同步碰撞时刻"))
			red = append(red, d["collision_red_m_s"][i])
			blue = append(blue, d["collision_blue_m_s"][i])
			chapterRow(f, "cart_collision_row_group", i, n(groupIndex+1))
		}
		microwaveIncreasing(times, "碰撞同步时刻")
		if len(rv[1]) < 3 || len(rv[2]) < 3 {
			fail("每次碰撞前后各需至少3点实际速度")
		}
		r0, b0, r1, b1 := mean(rv[1]), mean(bv[1]), mean(rv[2]), mean(bv[2])
		p0 := mr.Mul(r0).Add(mb.Mul(b0))
		p1 := mr.Mul(r1).Add(mb.Mul(b1))
		e0 := div(mr.Mul(sq(r0)).Add(mb.Mul(sq(b0))), n(2))
		e1 := div(mr.Mul(sq(r1)).Add(mb.Mul(sq(b1))), n(2))
		for field, value := range map[string]D{"kind": n(kind), "trial": d["collision_trial"][first], "red_kg": mr, "blue_kg": mb, "red_before": r0, "blue_before": b0, "red_after": r1, "blue_after": b1, "momentum_before": p0, "momentum_after": p1, "momentum_change": p1.Sub(p0), "energy_before_j": e0, "energy_after_j": e1, "energy_change_j": e1.Sub(e0), "common_inelastic_velocity": div(p0, mr.Add(mb))} {
			chapterRow(f, "cart_collision_"+field, groupIndex, value)
		}
		if !p0.IsZero() {
			chapterRow(f, "cart_collision_momentum_change_pct", groupIndex, div(p1.Sub(p0), p0.Abs()).Mul(n(100)))
		}
		if !e0.IsZero() {
			chapterRow(f, "cart_collision_energy_change_pct", groupIndex, div(e1.Sub(e0), e0).Mul(n(100)))
		}
		if !r0.Equal(b0) {
			chapterRow(f, "cart_collision_restitution", groupIndex, div(b1.Sub(r1), r0.Sub(b0)))
		}
		prefix := fmt.Sprintf("cart_collision_%02d", groupIndex+1)
		coursePlot(f, prefix+"_red_points", times, red)
		coursePlot(f, prefix+"_blue_points", times, blue)
	}
	for kind := 1; kind <= 3; kind++ {
		if counts[kind] < 3 {
			fail("弹性、粘连和反冲每类须至少3次实际碰撞")
		}
	}
	f["cart_collision_count"] = fmt.Sprint(len(collisionKeys))
	effectiveMass, periodsSquared := []D{}, []D{}
	courseUnique(d["osc_cart_kg"], "振动实际车总质量")
	for i, m := range d["osc_cart_kg"] {
		pos(m, "振动车总质量")
		count := microwaveInteger(d["osc_periods"][i], 1, 10000, "完整振动周期数")
		nonneg(d["osc_first_s"][i], "首峰时刻")
		period := div(pos(d["osc_last_s"][i].Sub(d["osc_first_s"][i]), "同相位跨时"), n(count))
		M := m.Add(p["spring_effective_total_kg"])
		effectiveMass = append(effectiveMass, n(4).Mul(sq(pi)).Mul(M))
		periodsSquared = append(periodsSquared, sq(period))
		chapterRow(f, "cart_osc_period_s", i, period)
		chapterRow(f, "cart_osc_period2_s2", i, sq(period))
		chapterRow(f, "cart_osc_effective_kg", i, M)
	}
	dyn := chapterLinear(f, "cart_dynamic_spring", periodsSquared, effectiveMass)
	pos(dyn.slope, "动态两侧弹簧等效劲度")
	layouts := map[int][]int{}
	for i, v := range d["static_layout"] {
		code := microwaveInteger(v, 1, 4, "静态弹簧布局")
		layouts[code] = append(layouts[code], i)
	}
	ks := map[int]D{}
	for layout := 1; layout <= 4; layout++ {
		rows := layouts[layout]
		if len(rows) < 3 {
			fail("四种静态弹簧布局各需至少3点")
		}
		x, y := []D{}, []D{}
		for _, i := range rows {
			x = append(x, d["static_position_m"][i])
			y = append(y, d["static_force_n"][i].Sub(p["force_zero_n"]))
		}
		courseUnique(x, "同布局静态位移")
		fit := chapterLinear(f, fmt.Sprintf("cart_static_%02d", layout), x, y)
		ks[layout] = pos(fit.slope, "外保持力对同向位移劲度")
	}
	put(f, "cart_single_sum_k", ks[2].Add(ks[3]))
	chapterError(f, "cart_opposed_sum_error_pct", ks[1], ks[2].Add(ks[3]))
	chapterError(f, "cart_parallel_sum_error_pct", ks[4], ks[2].Add(ks[3]))
	chapterError(f, "cart_dynamic_static_error_pct", dyn.slope, ks[1])
	waveGroups := map[string][]int{}
	waveKeys := []string{}
	for i, m := range d["wave_cart_kg"] {
		pos(m, "实际波形车总质量")
		key := m.String()
		if waveGroups[key] == nil {
			waveKeys = append(waveKeys, key)
		}
		waveGroups[key] = append(waveGroups[key], i)
	}
	sort.Strings(waveKeys)
	for j, key := range waveKeys {
		rows := waveGroups[key]
		if len(rows) < 3 {
			fail("每组实际振动波形至少3点")
		}
		x, y := []D{}, []D{}
		for _, i := range rows {
			x = append(x, nonneg(d["wave_time_s"][i], "实际波形时刻"))
			y = append(y, d["wave_position_m"][i])
		}
		microwaveIncreasing(x, "每组实际波形时刻")
		coursePlot(f, fmt.Sprintf("cart_wave_%02d_points", j+1), x, y)
		chapterRow(f, "cart_wave_mass_kg", j, dec(key))
	}
	f["cart_wave_count"] = fmt.Sprint(len(waveKeys))
}
