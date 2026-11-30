package experiments

import "fmt"

func densityDimension(a []D, delta D) (D, D) {
	for _, v := range a {
		pos(v, "实际尺寸")
	}
	return mean(a), hypot(sem(a), div(delta, sqrt(n(3))))
}
func massDensity(f map[string]string, d map[string][]D, p map[string]D) {
	for _, key := range []string{"small_volume_u_ml", "caliper_delta_mm", "temperature_delta_c", "water_density_u_kg_m3", "voltage_delta_mv", "saturation_vapor_pa"} {
		nonneg(p[key], "误差限/标准不确定度/水汽压")
	}
	temp := div(p["gas_start_c"].Add(p["gas_end_c"]), n(2))
	T := pos(temp.Add(dec("273.15")), "气体绝对温度")
	put(f, "density_gas_temperature_c", temp)
	mode := microwaveInteger(p["gas_standard_mode"], 1, 2, "空气标准态模式")
	rh := p["relative_humidity_pct"]
	if rh.IsNegative() || rh.GreaterThan(n(100)) {
		fail("相对湿度须0至100%")
	}
	vapor := div(rh, n(100)).Mul(p["saturation_vapor_pa"])
	if !vapor.LessThan(p["ambient_pa"]) {
		fail("水汽分压须小于当地大气压")
	}
	standardFactor := one.Add(dec(".003674").Mul(temp))
	pos(standardFactor, "标准态温度修正系数")
	if mode == 2 {
		standardFactor = standardFactor.Mul(div(n(101325), p["ambient_pa"])).Mul(one.Add(div(vapor.Mul(n(3)), p["ambient_pa"].Mul(n(8)))))
	}
	dimensions, unc := map[string]D{}, map[string]D{}
	for _, key := range []string{"diameter", "height", "wall", "top", "bottom"} {
		dimensions[key], unc[key] = densityDimension(d["large_"+key+"_mm"], p["caliper_delta_mm"])
		put(f, "density_large_"+key+"_mean_mm", dimensions[key])
		put(f, "density_large_"+key+"_u_mm", unc[key])
	}
	innerD := pos(dimensions["diameter"].Sub(dimensions["wall"].Mul(n(2))), "大瓶内径")
	innerH := pos(dimensions["height"].Sub(dimensions["top"]).Sub(dimensions["bottom"]), "大瓶内高")
	volume := div(pi.Mul(sq(innerD)).Mul(innerH), n(4)).Shift(-9)
	volumeU := volume.Mul(hypot(div(hypot(unc["diameter"], unc["wall"].Mul(n(2))).Mul(n(2)), innerD), div(hypot(unc["height"], unc["top"], unc["bottom"]), innerH)))
	put(f, "density_large_inner_d_mm", innerD)
	put(f, "density_large_inner_h_mm", innerH)
	for _, key := range []string{"large", "small"} {
		v, vu := volume, volumeU
		if key == "small" {
			v = p["small_volume_ml"].Shift(-6)
			vu = p["small_volume_u_ml"].Shift(-6)
		}
		put(f, "density_"+key+"_volume_ml", v.Shift(6))
		put(f, "density_"+key+"_volume_u_ml", vu.Shift(6))
		x, y := []D{}, []D{}
		ambientMass := zero
		found := false
		for i, gauge := range d[key+"_gauge_mpa"] {
			if gauge.IsPositive() {
				fail("真空表压须非正MPa")
			}
			absolute := gauge.Shift(6).Add(p["ambient_pa"])
			pos(absolute, "气瓶绝对压强")
			mass := pos(d[key+"_total_g"][i], "瓶与气体总质量").Shift(-3)
			x = append(x, mass)
			y = append(y, gauge.Shift(6))
			chapterRow(f, "density_"+key+"_absolute_pa", i, absolute)
			if gauge.IsZero() {
				if found {
					fail("每瓶请合并独立重复后保留一组0表压基准")
				}
				ambientMass = mass
				found = true
			}
		}
		if !found {
			fail("每个气瓶须有实际0表压称量")
		}
		courseUnique(x, "气瓶称量总质量")
		fit := chapterLinear(f, "density_"+key+"_gas", x, y)
		k := pos(fit.slope, "表压对总质量斜率")
		m0 := pos(div(fit.intercept.Neg().Sub(p["ambient_pa"]), k), "拟合空瓶质量")
		gasMass := pos(ambientMass.Sub(m0), "环境空气质量")
		rho := div(gasMass, v)
		xm := mean(x)
		sxx := zero
		for _, mass := range x {
			sxx = sxx.Add(sq(mass.Sub(xm)))
		}
		variance := sq(fit.slopeU).Mul(sxx)
		// Cov(k,b)=-xbar*u(k)^2; keep this covariance when propagating m0.
		m0U := div(sqrt(sq(m0.Sub(xm)).Mul(sq(fit.slopeU)).Add(div(variance, n(len(x))))), k)
		rhoU := hypot(div(m0U, v), div(rho.Mul(vu), v))
		R := div(k.Mul(p["air_molar_g_mol"].Shift(-3)).Mul(v), T)
		Ru := R.Mul(hypot(div(fit.slopeU, k), div(vu, v), div(div(p["temperature_delta_c"], sqrt(n(3))), T)))
		for field, value := range map[string]D{"empty_g": m0.Shift(3), "empty_u_g": m0U.Shift(3), "ambient_gas_g": gasMass.Shift(3), "air_kg_m3": rho, "air_u_kg_m3": rhoU, "standard_kg_m3": rho.Mul(standardFactor), "standard_partial_u_kg_m3": rhoU.Mul(standardFactor), "R": R, "R_partial_u": Ru} {
			put(f, "density_"+key+"_"+field, value)
		}
		chapterError(f, "density_"+key+"_R_error_pct", R, dec("8.31"))
		chapterError(f, "density_"+key+"_standard_error_pct", rho.Mul(standardFactor), dec("1.293"))
	}
	forces := []D{}
	for _, mass := range d["cal_mass_g"] {
		forces = append(forces, nonneg(mass, "标准砝码质量").Shift(-3).Mul(p["gravity_m_s2"]))
	}
	courseUnique(d["cal_voltage_mv"], "定标电压")
	cal := chapterLinear(f, "density_sensor", d["cal_voltage_mv"], forces)
	k := pos(cal.slope, "F对U定标斜率")
	put(f, "density_sensitivity_mv_n", div(one, k))
	put(f, "density_sensitivity_u_mv_n", div(cal.slopeU, sq(k)))
	for _, key := range []string{"work_start_v", "work_end_v"} {
		if p[key].LessThan(n(4)) || p[key].GreaterThan(n(6)) {
			fail("本次力敏定标工作电压采用讲义4至6V")
		}
	}
	put(f, "density_work_mean_v", div(p["work_start_v"].Add(p["work_end_v"]), n(2)))
	if !p["water_temperature_c"].GreaterThan(zero) || p["water_temperature_c"].GreaterThan(n(100)) {
		fail("稳定水温须0至100℃内并查实际密度")
	}
	uVoltage := p["voltage_delta_mv"].Mul(sqrt(div(n(2), n(3))))
	reference := map[int]D{1: n(2780), 2: n(8500), 3: n(7930)}
	geometry := map[int][]int{}
	for i, code := range d["geometry_material"] {
		id := microwaveInteger(code, 1, 3, "规则柱几何材质")
		geometry[id] = append(geometry[id], i)
	}
	regularSeen := map[int]bool{}
	for i, code := range d["regular_material"] {
		id := microwaveInteger(code, 1, 3, "规则柱材质")
		if regularSeen[id] {
			fail("三规则柱材质须各一组")
		}
		regularSeen[id] = true
		rows := geometry[id]
		if len(rows) < 3 {
			fail("每个规则柱尺寸须至少3次实际测量")
		}
		diameters, heights := []D{}, []D{}
		for _, j := range rows {
			diameters = append(diameters, d["geometry_diameter_mm"][j])
			heights = append(heights, d["geometry_height_mm"][j])
		}
		diam, du := densityDimension(diameters, p["caliper_delta_mm"])
		height, hu := densityDimension(heights, p["caliper_delta_mm"])
		delta := pos(d["regular_air_mv"][i].Sub(p["air_zero_mv"]), "规则柱净电压")
		force := k.Mul(delta)
		mass := div(force, p["gravity_m_s2"])
		massU := div(hypot(delta.Mul(cal.slopeU), k.Mul(uVoltage)), p["gravity_m_s2"])
		v := div(pi.Mul(sq(diam)).Mul(height), n(4)).Shift(-9)
		rho := div(mass, v)
		rhoU := rho.Mul(hypot(div(massU, mass), div(du.Mul(n(2)), diam), div(hu, height)))
		for field, value := range map[string]D{"diameter_mm": diam, "height_mm": height, "volume_mm3": v.Shift(9), "force_n": force, "mass_g": mass.Shift(3), "mass_u_g": massU.Shift(3), "rho_kg_m3": rho, "rho_u_kg_m3": rhoU} {
			chapterRow(f, "density_regular_"+field, i, value)
		}
		chapterRow(f, "density_regular_error_pct", i, div(rho.Sub(reference[id]).Abs(), reference[id]).Mul(n(100)))
	}
	hydroSeen := map[int]bool{}
	liquidValues := []D{}
	for i, code := range d["hydro_material"] {
		id := microwaveInteger(code, 2, 3, "不规则固体材质")
		hydroSeen[id] = true
		A := pos(d["hydro_air_mv"][i].Sub(p["air_zero_mv"]), "空气净电压")
		W := pos(d["hydro_water_mv"][i].Sub(p["water_zero_mv"]), "浸水净电压")
		L := pos(d["hydro_liquid_mv"][i].Sub(p["liquid_zero_mv"]), "浸液净电压")
		denominator := pos(A.Sub(W), "水浮力对应净电压")
		liquidBuoyancy := pos(A.Sub(L), "待测液浮力对应净电压")
		water := p["water_density_kg_m3"]
		solid := div(water.Mul(A), denominator)
		liquid := div(water.Mul(liquidBuoyancy), denominator)
		liquidValues = append(liquidValues, liquid)
		solidU := hypot(div(water.Mul(uVoltage).Mul(hypot(W, A)), sq(denominator)), div(solid.Mul(p["water_density_u_kg_m3"]), water))
		// A is shared by numerator and denominator: combine its derivative once.
		liquidU := hypot(water.Mul(uVoltage).Mul(hypot(div(L.Sub(W), sq(denominator)), div(one, denominator), div(liquidBuoyancy, sq(denominator)))), div(liquid.Mul(p["water_density_u_kg_m3"]), water))
		for field, value := range map[string]D{"air_force_n": k.Mul(A), "water_force_n": k.Mul(W), "liquid_force_n": k.Mul(L), "solid_kg_m3": solid, "solid_u_kg_m3": solidU, "liquid_kg_m3": liquid, "liquid_u_kg_m3": liquidU} {
			chapterRow(f, "density_hydro_"+field, i, value)
		}
		chapterRow(f, "density_hydro_error_pct", i, div(solid.Sub(reference[id]).Abs(), reference[id]).Mul(n(100)))
	}
	if len(hydroSeen) != 2 {
		fail("不规则固体须包含黄铜和不锈钢")
	}
	put(f, "density_liquid_mean_kg_m3", mean(liquidValues))
	put(f, "density_liquid_repeat_u_kg_m3", sem(liquidValues))
	f["density_hydro_count"] = fmt.Sprint(len(liquidValues))
}
