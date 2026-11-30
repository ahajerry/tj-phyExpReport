package experiments

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Energy averaging is carried out relative to the largest dB reading. Only
// transcendental evaluation uses float64, as with existing log/trig paths.
func noiseLevel(x D) D {
	if x.LessThan(n(-200)) || x.GreaterThan(n(200)) {
		fail("声级须在 -200 至 200 dB 内，请检查单位")
	}
	return x
}
func noiseLeq(values []D) D {
	hi := values[0]
	for _, v := range values {
		noiseLevel(v)
		if v.GreaterThan(hi) {
			hi = v
		}
	}
	energy := zero
	for _, v := range values {
		energy = energy.Add(floatD(math.Pow(10, fl(v.Sub(hi))/10)))
	}
	return hi.Add(floatD(10 * math.Log10(fl(div(energy, n(len(values)))))))
}
func environmentalNoise(f map[string]string, d map[string][]D, p map[string]D) {
	for _, key := range []string{"traffic", "grid"} {
		before, after := noiseLevel(p["calibration_"+key+"_before_db"]), noiseLevel(p["calibration_"+key+"_after_db"])
		delta := after.Sub(before).Abs()
		if !delta.LessThan(dec("0.5")) {
			fail("前后声校准差须小于 0.5 dB，请重新测量")
		}
		put(f, key+"_calibration_difference", delta)
	}
	count := p["vehicle_count"]
	if !count.Equal(count.Truncate(0)) {
		fail("车流总数须为非负整数")
	}
	if p["distance_duration_s"].LessThan(n(600)) {
		fail("距离衰减各点须测量至少 10 min（讲义课时简化下限）")
	}
	levels := d["traffic_level_db"]
	ordered := append([]D(nil), levels...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].GreaterThan(ordered[j]) })
	leq, m := noiseLeq(levels), mean(levels)
	sse := zero
	series, cumulative, histogram := []string{}, []string{}, []string{}
	lo, hi := ordered[len(ordered)-1], ordered[0]
	width := div(hi.Sub(lo), n(10))
	if width.IsZero() {
		width = one
	}
	bins := make([]int, 10)
	for i, v := range levels {
		sse = sse.Add(sq(v.Sub(m)))
		series = append(series, point(n(i*5), v))
		bin := int(div(v.Sub(lo), width).IntPart())
		if bin > 9 {
			bin = 9
		}
		bins[bin]++
		chapterRow(f, "traffic_sorted", i, ordered[i])
		cumulative = append(cumulative, point(ordered[i], div(n(i+1).Mul(n(100)), n(300))))
	}
	for i, v := range bins {
		center := lo.Add(width.Mul(dec("0.5").Add(n(i))))
		// Vertical count sticks, without a fitted Gaussian distribution.
		histogram = append(histogram, point(center, zero), point(center, n(v)), point(center, zero))
	}
	sigma := sqrt(div(sse, n(299)))
	l10, l50, l90 := ordered[29], ordered[149], ordered[269]
	spread := l10.Sub(l90)
	flow := div(count.Mul(n(3600)), n(1500))
	attenuation := n(10)
	if flow.LessThan(n(300)) {
		attenuation = n(15)
	}
	for key, v := range map[string]D{"traffic_leq": leq, "traffic_arithmetic_mean": m, "traffic_sigma": sigma, "traffic_l10": l10, "traffic_l50": l50, "traffic_l90": l90, "traffic_min": lo, "traffic_max": hi, "traffic_tni": l90.Add(n(4).Mul(spread)).Sub(n(30)), "traffic_npl": leq.Add(dec("2.56").Mul(sigma)), "traffic_normal_leq": l50.Add(div(sq(spread), n(60))), "traffic_normal_npl": l50.Add(spread).Add(div(sq(spread), n(60))), "traffic_flow_hour": flow, "distance_log_coefficient": attenuation} {
		put(f, key, v)
	}
	f["traffic_points"] = strings.Join(series, " ")
	f["traffic_cumulative"] = strings.Join(cumulative, " ")
	f["traffic_histogram"] = strings.Join(histogram, " ")
	ra := p["traffic_edge_m"].Add(p["lane_center_offset_m"])
	distanceMeasured, distanceTheory := []string{}, []string{}
	for i, rEdge := range d["distance_edge_m"] {
		nonneg(rEdge, "距道路边界距离")
		if i > 0 && !rEdge.GreaterThan(d["distance_edge_m"][i-1]) {
			fail("距离测点须按道路边界距离严格递增")
		}
		r := rEdge.Add(p["lane_center_offset_m"])
		measured := noiseLevel(d["distance_leq_db"][i])
		delta := attenuation.Mul(floatD(math.Log10(fl(div(ra, r)))))
		theoretical := leq.Add(delta)
		chapterRow(f, "distance_center_m", i, r)
		chapterRow(f, "distance_theory_db", i, theoretical)
		chapterRow(f, "distance_residual_db", i, measured.Sub(theoretical))
		distanceMeasured = append(distanceMeasured, point(r, measured))
		distanceTheory = append(distanceTheory, point(r, theoretical))
	}
	f["distance_measured_points"] = strings.Join(distanceMeasured, " ")
	f["distance_theory_points"] = strings.Join(distanceTheory, " ")
	gridLevels := d["grid_leq_db"]
	pass := 0
	passPoints, failPoints := []string{}, []string{}
	limit := noiseLevel(p["grid_limit_db"])
	for i, v := range gridLevels {
		noiseLevel(v)
		if d["grid_duration_s"][i].LessThan(n(300)) {
			fail("区域普查每点须测量至少 5 min（讲义课时简化下限）")
		}
		for j := 0; j < i; j++ {
			if d["grid_x_m"][j].Equal(d["grid_x_m"][i]) && d["grid_y_m"][j].Equal(d["grid_y_m"][i]) {
				fail("区域普查坐标不能重复")
			}
		}
		chapterRow(f, "grid_difference_db", i, v.Sub(limit))
		if v.LessThanOrEqual(limit) {
			pass++
			passPoints = append(passPoints, point(d["grid_x_m"][i], d["grid_y_m"][i]))
			f[fmt.Sprintf("grid_comparison_%02d", i+1)] = "不高于指定限值"
		} else {
			failPoints = append(failPoints, point(d["grid_x_m"][i], d["grid_y_m"][i]))
			f[fmt.Sprintf("grid_comparison_%02d", i+1)] = "高于指定限值"
		}
	}
	put(f, "grid_mean", mean(gridLevels))
	put(f, "grid_pass_count", n(pass))
	put(f, "grid_pass_percent", div(n(pass).Mul(n(100)), n(len(gridLevels))))
	// Empty plot groups are represented in template by data-driven series, so
	// no artificial coordinates need to be passed through the plot adapter.
	f["grid_pass_points"] = strings.Join(passPoints, " ")
	f["grid_fail_points"] = strings.Join(failPoints, " ")
}
