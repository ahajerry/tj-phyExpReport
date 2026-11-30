package experiments

import "fmt"

func fuelCell(f map[string]string, d map[string][]D, p map[string]D) {
	courseTemp(p["gas_temperature_c"], n(100))
	pressure := pos(p["ambient_pressure_kpa"].Add(p["gas_head_kpa"]).Sub(p["gas_vapor_kpa"]), "干气绝对压强")
	put(f, "fuel_dry_pressure_kpa", pressure)
	factor := div(p["gas_temperature_c"].Add(dec("273.16")), dec("273.16")).Mul(div(dec("101.325"), pressure)).Mul(div(n(22400), n(193000)))
	charges, volumes := []D{}, []D{}
	for i, current := range d["electro_current_a"] {
		pos(current, "电解电流")
		voltage := pos(d["electro_voltage_v"][i], "电解电压")
		if current.GreaterThan(one) || voltage.GreaterThan(n(6)) {
			fail("电解池输入超过讲义1A/6V上限")
		}
		t := pos(d["electro_time_s"][i], "制氢计时")
		initial := d["electro_initial_ml"][i]
		if initial.IsNegative() {
			fail("氢气初刻度不能为负")
		}
		volume := pos(d["electro_final_ml"][i].Sub(initial), "实际制氢体积增量")
		charge := current.Mul(t)
		theory := charge.Mul(factor)
		charges = append(charges, charge)
		volumes = append(volumes, volume)
		chapterRow(f, "fuel_charge_c", i, charge)
		chapterRow(f, "fuel_h2_measured_ml", i, volume)
		chapterRow(f, "fuel_h2_theory_ml", i, theory)
		chapterRow(f, "fuel_o2_theory_ml", i, div(theory, n(2)))
		chapterRow(f, "fuel_water_ml", i, div(charge, n(193000)).Mul(n(18)))
		chapterRow(f, "fuel_gas_error_pct", i, div(volume.Sub(theory), theory).Mul(n(100)))
		chapterRow(f, "fuel_electro_eta_pct", i, div(dec("1.48"), voltage).Mul(n(100)))
	}
	// At least three distinct charges are needed for a slope diagnostic; a
	// fixed-volume timing experiment can intentionally have identical charges.
	varied := false
	for _, v := range charges[1:] {
		if !v.Equal(charges[0]) {
			varied = true
		}
	}
	coursePlot(f, "fuel_faraday_points", charges, volumes)
	if varied {
		chapterLinear(f, "fuel_faraday", charges, volumes)
		f["fuel_faraday_fit"] = "1"
	} else {
		f["fuel_faraday_fit"] = "0"
	}
	put(f, "fuel_theory_ml_per_c", factor)
	if p["fuel_supply_current_ma"].GreaterThan(n(1000)) {
		fail("供气电解电流超过1A")
	}
	if p["fuel_voc_mv"].GreaterThan(n(25000)) || p["solar_voc_v"].GreaterThan(n(25)) || p["solar_isc_ma"].GreaterThan(n(2000)) {
		fail("开路/短路读数超出讲义电表25V/2A上限")
	}
	for _, key := range []string{"fuel", "solar"} {
		volts, currents := d[key+"_voltage_mv"], d[key+"_current_ma"]
		if key == "solar" {
			volts = d["solar_voltage_v"]
		}
		power := []D{}
		max, index := zero, 0
		for i, v := range volts {
			if v.IsNegative() || currents[i].IsNegative() {
				fail("输出电压及电流幅值不能为负")
			}
			vVolts := v
			if key == "fuel" {
				vVolts = v.Shift(-3)
			}
			if vVolts.GreaterThan(n(25)) || currents[i].GreaterThan(n(2000)) {
				fail("输出读数超过电表25V/2A上限")
			}
			mw := vVolts.Mul(currents[i])
			if mw.GreaterThan(n(1000)) {
				fail("配套可变负载最大1W，输出点超出范围")
			}
			power = append(power, mw)
			chapterRow(f, "fuel_"+key+"_power_mw", i, mw)
			if mw.GreaterThan(max) {
				max = mw
				index = i
			}
			if key == "fuel" {
				utilization := div(currents[i], p["fuel_supply_current_ma"])
				chapterRow(f, "fuel_utilization", i, utilization)
				if utilization.GreaterThan(one) {
					f[fmt.Sprintf("fuel_supply_state_%02d", i+1)] = "供气恒流模型不适用"
				} else {
					f[fmt.Sprintf("fuel_supply_state_%02d", i+1)] = "恒流供气估计"
					chapterRow(f, "fuel_efficiency_pct", i, div(mw, dec("1.48").Mul(p["fuel_supply_current_ma"])).Mul(n(100)))
				}
			}
		}
		pos(max, "测量点中最大输出功率")
		coursePlot(f, "fuel_"+key+"_polarization_points", currents, volts)
		coursePlot(f, "fuel_"+key+"_power_points", volts, power)
		put(f, "fuel_"+key+"_max_mw", max)
		put(f, "fuel_"+key+"_max_voltage", volts[index])
		put(f, "fuel_"+key+"_max_current_ma", currents[index])
		f["fuel_"+key+"_max_row"] = fmt.Sprint(index + 1)
		if key == "solar" {
			put(f, "fuel_solar_ff", div(max, p["solar_voc_v"].Mul(p["solar_isc_ma"])))
		} else if !currents[index].GreaterThan(p["fuel_supply_current_ma"]) {
			put(f, "fuel_at_max_efficiency_pct", div(max, dec("1.48").Mul(p["fuel_supply_current_ma"])).Mul(n(100)))
		}
	}
}
