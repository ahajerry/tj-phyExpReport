package experiments

import "fmt"

func solidUltrasound(f map[string]string, d map[string][]D, p map[string]D) {
	speeds, delays := []D{}, []D{}
	for i, thickness := range d["steel_thickness_mm"] {
		pos(thickness, "钢试块厚度")
		interval := pos(d["steel_interval_us"][i], "底面回波间隔")
		speed := div(n(2000).Mul(thickness), interval)
		delay := nonneg(d["steel_first_us"][i].Sub(interval), "钢标定系统延时")
		speeds = append(speeds, speed)
		delays = append(delays, delay)
		chapterRow(f, "steel_speed", i, speed)
		chapterRow(f, "steel_delay", i, delay)
	}
	speed, delay := mean(speeds), mean(delays)
	pair(f, "steel_speed_mean", "steel_speed_sem", speed, sem(speeds))
	pair(f, "steel_delay_mean", "steel_delay_sem", delay, sem(delays))
	chapterError(f, "steel_error_percent", speed, p["steel_reference_ms"])
	organic := []D{}
	for i, d1 := range d["organic_thickness_1_mm"] {
		pos(d1, "有机玻璃厚度 d₁")
		d2 := pos(d["organic_thickness_2_mm"][i], "有机玻璃厚度 d₂")
		t1 := pos(d["organic_first_1_us"][i], "有机玻璃回波 t₁")
		t2 := pos(d["organic_first_2_us"][i], "有机玻璃回波 t₂")
		if d1.Equal(d2) || t1.Equal(t2) {
			fail("两厚度法要求厚度及回波时刻均不同")
		}
		c := pos(div(n(2000).Mul(d1.Sub(d2)), t1.Sub(t2)), "有机玻璃声速（厚度差与时间差须同号）")
		tau := nonneg(t1.Sub(div(n(2000).Mul(d1), c)), "有机玻璃系统延时")
		organic = append(organic, c)
		chapterRow(f, "organic_speed", i, c)
		chapterRow(f, "organic_delay", i, tau)
	}
	pair(f, "organic_speed_mean", "organic_speed_sem", mean(organic), sem(organic))
	chapterError(f, "organic_error_percent", mean(organic), p["organic_reference_ms"])
	for i, echo := range d["defect_echo_us"] {
		bottom := d["bottom_echo_us"][i]
		thickness := pos(d["defect_thickness_mm"][i], "含孔试块厚度")
		if !echo.GreaterThan(delay) || !bottom.GreaterThan(echo) {
			fail("缺陷回波须晚于系统延时且早于底面回波")
		}
		depth := div(echo.Sub(delay).Mul(speed), n(2000))
		if !depth.LessThan(thickness) {
			fail("缺陷深度须小于试块厚度，请核对声时与系统延时")
		}
		measuredThickness := div(bottom.Sub(delay).Mul(speed), n(2000))
		chapterRow(f, "defect_depth_mm", i, depth)
		chapterRow(f, "bottom_thickness_mm", i, measuredThickness)
		chapterError(f, fmt.Sprintf("bottom_error_percent_%02d", i+1), measuredThickness, thickness)
	}
}
