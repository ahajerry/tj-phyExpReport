package experiments

import "math"

func sensorCharacteristics(f map[string]string, d map[string][]D, p map[string]D) {
	mass := d["bridge_mass_g"]
	courseUnique(mass, "砝码质量")
	for _, v := range mass {
		if v.IsNegative() || v.GreaterThan(n(1000)) {
			fail("砝码须在0至1000g，不能超过讲义1kg上限")
		}
	}
	for _, key := range []string{"single", "half", "full"} {
		avg := []D{}
		maxH := zero
		for i, u := range d[key+"_up_v"] {
			v := d[key+"_down_v"][i]
			a := div(u.Add(v), n(2))
			avg = append(avg, a)
			chapterRow(f, "sensor_"+key+"_mean", i, a)
			h := u.Sub(v).Abs()
			if h.GreaterThan(maxH) {
				maxH = h
			}
		}
		fit := chapterLinear(f, "sensor_"+key, mass, avg)
		maxR := zero
		for i, x := range mass {
			r := avg[i].Sub(fit.slope.Mul(x).Add(fit.intercept)).Abs()
			if r.GreaterThan(maxR) {
				maxR = r
			}
		}
		put(f, "sensor_"+key+"_nonlinearity_pct", div(maxR, p[key+"_fullscale_v"]).Mul(n(100)))
		put(f, "sensor_"+key+"_hysteresis_pct", div(maxH, p[key+"_fullscale_v"]).Mul(n(100)))
		coursePlot(f, "sensor_"+key+"_up_points", mass, d[key+"_up_v"])
		coursePlot(f, "sensor_"+key+"_down_points", mass, d[key+"_down_v"])
	}
	for _, key := range []string{"left", "right"} {
		courseUnique(d[key+"_x_mm"], "电容位移")
		chapterLinear(f, "sensor_"+key, d[key+"_x_mm"], d[key+"_u_v"])
	}
	refK := div(one, div(one, dec("298.15")).Add(div(floatD(math.Log(fl(div(p["pile_reference_ohm"], p["pile_r25_ohm"])))), p["pile_beta_k"])))
	pos(refK, "热电堆参考端绝对温度")
	refC := refK.Sub(dec("273.15"))
	put(f, "sensor_pile_reference_c", refC)
	courseTemp(p["couple_reference_c"], n(100))
	for _, key := range []string{"rtd", "ptc", "ntc", "diode", "lm35", "ad590", "couple", "pile"} {
		ts := d[key+"_temperature_c"]
		values := d[key+"_output"]
		courseUnique(ts, "传感器实际温度")
		x, y, sx, sy := []D{}, []D{}, []D{}, []D{}
		for i, t := range ts {
			courseTemp(t, n(100))
			tk := t.Add(dec("273.15"))
			v := values[i]
			xx, yy := t, v
			chapterRow(f, "sensor_"+key+"_k", i, tk)
			switch key {
			case "rtd":
				pos(v, "RTD电阻")
			case "ptc", "ntc":
				yy = floatD(math.Log(fl(pos(v, "热敏电阻"))))
				if key == "ntc" {
					xx = div(one, tk)
				} else {
					xx = tk
				}
				flag := d[key+"_fit"][i]
				if !flag.Equal(zero) && !flag.Equal(one) {
					fail("线性段选择只能为0或1")
				}
				if flag.Equal(one) {
					sx = append(sx, xx)
					sy = append(sy, yy)
				}
				chapterRow(f, "sensor_"+key+"_ln_r", i, yy)
				chapterRow(f, "sensor_"+key+"_fit_x", i, xx)
			case "lm35":
				if !t.GreaterThan(zero) {
					fail("LM35只记录大于0℃的有效数据")
				}
			case "ad590":
				xx = tk
				yy = div(v, p["ad590_resistance_ohm"]).Shift(6)
				chapterRow(f, "sensor_ad590_ua", i, yy)
			case "couple", "pile":
				reference := p["couple_reference_c"]
				if key == "pile" {
					reference = refC
				}
				xx = t.Sub(reference)
				yy = div(v, p[key+"_gain"]).Mul(n(1000))
				chapterRow(f, "sensor_"+key+"_delta_c", i, xx)
				chapterRow(f, "sensor_"+key+"_uv", i, yy)
			}
			x = append(x, xx)
			y = append(y, yy)
		}
		coursePlot(f, "sensor_"+key+"_raw_points", ts, values)
		if key == "ptc" || key == "ntc" {
			coursePlot(f, "sensor_"+key+"_all_points", x, y)
			chapterLinear(f, "sensor_"+key, sx, sy)
		} else {
			fit := chapterLinear(f, "sensor_"+key, x, y)
			switch key {
			case "rtd":
				pos(fit.intercept, "RTD拟合R0")
				put(f, "sensor_rtd_alpha", div(fit.slope, fit.intercept))
				chapterError(f, "sensor_rtd_r0_error_pct", fit.intercept, n(1000))
			case "diode":
				put(f, "sensor_diode_mv_k", fit.slope.Mul(n(1000)))
				put(f, "sensor_diode_error_pct", div(fit.slope.Sub(dec("-0.002")).Abs(), dec("0.002")).Mul(n(100)))
			case "lm35":
				chapterError(f, "sensor_lm35_error_pct", fit.slope, n(10))
			case "ad590":
				chapterError(f, "sensor_ad590_error_pct", fit.slope, one)
			}
		}
	}
}
