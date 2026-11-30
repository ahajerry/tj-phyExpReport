package experiments

import (
	"fmt"
	"time"
)

func telescopeSunspots(f map[string]string, d map[string][]D, p map[string]D) {
	for i, a := range d["ruler_a_cm"] {
		u := pos(d["objective_b_cm"][i].Sub(a), "物距b−a")
		v := pos(d["image_c_cm"][i].Sub(d["objective_b_cm"][i]), "实像距c−b")
		eye := pos(d["eyepiece_d_cm"][i].Sub(d["image_c_cm"][i]), "目镜物距d−c")
		calculated := div(v.Mul(u.Add(v).Add(eye)), u.Mul(eye))
		measured := div(pos(d["ruler_span_mm"][i], "毫米尺实际长度"), pos(d["image_divisions"][i], "镜中对应格数")).Mul(p["eyepiece_magnification"])
		for field, value := range map[string]D{"object_cm": u, "image_cm": v, "eye_cm": eye, "calculated": calculated, "measured": measured} {
			chapterRow(f, "scope_"+field, i, value)
		}
		chapterRow(f, "scope_difference_pct", i, div(measured.Sub(calculated).Abs(), calculated).Mul(n(100)))
	}
	year := microwaveInteger(p["observation_year"], 1900, 2200, "UTC年")
	month := microwaveInteger(p["observation_month"], 1, 12, "UTC月")
	day := microwaveInteger(p["observation_day"], 1, 31, "UTC日")
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if date.Day() != day || int(date.Month()) != month {
		fail("UTC观测日期无效")
	}
	hour := p["observation_ut_hour"]
	if hour.IsNegative() || !hour.LessThan(n(24)) {
		fail("UTC小时须0至24内，不含24")
	}
	if p["solar_b0_deg"].Abs().GreaterThan(n(90)) || p["solar_p_deg"].Abs().GreaterThan(n(90)) {
		fail("日轴方位和中心纬度超出输入范围")
	}
	for _, key := range []string{"solar_l0_today_deg", "solar_l0_next_deg"} {
		if p[key].IsNegative() || !p[key].LessThan(n(360)) {
			fail("日面经度须0至360内，不含360")
		}
	}
	delta := p["solar_l0_next_deg"].Sub(p["solar_l0_today_deg"])
	if delta.GreaterThan(n(180)) {
		delta = delta.Sub(n(360))
	}
	if delta.LessThan(n(-180)) {
		delta = delta.Add(n(360))
	}
	longitude := p["solar_l0_today_deg"].Add(div(hour, n(24)).Mul(delta)).Mod(n(360))
	if longitude.IsNegative() {
		longitude = longitude.Add(n(360))
	}
	put(f, "scope_l0_interpolated_deg", longitude)
	f["scope_utc_date"] = date.Format("2006-01-02")
	courseUnique(d["spot_group_id"], "黑子群编号")
	totalCount, totalAreaCourse, totalAreaHem := zero, zero, zero
	classes := []string{"A", "B", "C", "D", "E", "F", "G", "H", "J"}
	for i, id := range d["spot_group_id"] {
		microwaveInteger(id, 1, 10000, "黑子群编号")
		code := microwaveInteger(d["spot_class"][i], 1, 9, "人工黑子分型")
		f[fmt.Sprintf("scope_class_%02d", i+1)] = classes[code-1]
		totalCount = totalCount.Add(n(microwaveInteger(d["spot_count"][i], 1, 10000, "本群本影黑点数")))
		if d["spot_latitude_deg"][i].Abs().GreaterThan(n(90)) || d["spot_cmd_deg"][i].Abs().GreaterThan(n(90)) {
			fail("可见日面纬度/中经距须±90度内")
		}
		lon := longitude.Add(d["spot_cmd_deg"][i]).Mod(n(360))
		if lon.IsNegative() {
			lon = lon.Add(n(360))
		}
		chapterRow(f, "scope_longitude_deg", i, lon)
		if d["spot_largest_area_mm2"][i].GreaterThan(d["spot_group_area_mm2"][i]) {
			fail("最大单黑子面积不能超过全群投影面积")
		}
		for _, kind := range []string{"group", "largest"} {
			r := nonneg(d["spot_"+kind+"_r_mm"][i], "日面重心距")
			if r.GreaterThan(p["solar_radius_mm"]) {
				fail("重心距不能超过照片太阳圆半径")
			}
			area := pos(d["spot_"+kind+"_area_mm2"][i], "实际方格投影面积")
			sd := div(area.Mul(n(1000000)), pi.Mul(sq(p["solar_radius_mm"])))
			ratio := div(r, p["solar_radius_mm"])
			chapterRow(f, "scope_"+kind+"_ratio", i, ratio)
			chapterRow(f, "scope_"+kind+"_sd_disk", i, sd)
			if ratio.Equal(one) {
				f[fmt.Sprintf("scope_%s_state_%02d", kind, i+1)] = "日缘投影修正未确定，不能报有限值"
				continue
			}
			mu := sqrt(one.Sub(sq(ratio)))
			courseArea := div(sd, mu)
			hem := div(courseArea, n(2))
			chapterRow(f, "scope_"+kind+"_course_sp", i, courseArea)
			chapterRow(f, "scope_"+kind+"_hemisphere", i, hem)
			if kind == "group" {
				totalAreaCourse = totalAreaCourse.Add(courseArea)
				totalAreaHem = totalAreaHem.Add(hem)
			}
		}
	}
	put(f, "scope_group_count", n(len(d["spot_group_id"])))
	put(f, "scope_spot_count", totalCount)
	put(f, "scope_relative_number", p["station_k"].Mul(n(10*len(d["spot_group_id"])).Add(totalCount)))
	put(f, "scope_resolved_group_course_area", totalAreaCourse)
	put(f, "scope_resolved_group_hemisphere_area", totalAreaHem)
}
