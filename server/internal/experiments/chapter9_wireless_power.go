package experiments

import (
	"fmt"
	"sort"
)

type wirelessGroup struct {
	distance D
	rows     []int
}

func wirelessPower(f map[string]string, d map[string][]D, p map[string]D) {
	groups := map[string]*wirelessGroup{}
	keys := []string{}
	for i, distance := range d["scan_distance_cm"] {
		pos(distance, "线圈间距")
		key := distance.String()
		if groups[key] == nil {
			groups[key] = &wirelessGroup{distance: distance}
			keys = append(keys, key)
		}
		groups[key].rows = append(groups[key].rows, i)
		pos(d["scan_frequency_mhz"][i], "扫描频率")
	}
	if len(groups) < 2 {
		fail("基础须至少两个实际距离的频率扫描")
	}
	sort.Slice(keys, func(i, j int) bool { return groups[keys[i]].distance.LessThan(groups[keys[j]].distance) })
	for _, key := range keys {
		rows := groups[key].rows
		if len(rows) < 5 {
			fail("每个距离至少5个实测频率点")
		}
		freq := []D{}
		for _, i := range rows {
			freq = append(freq, d["scan_frequency_mhz"][i])
		}
		microwaveIncreasing(freq, "每个距离扫描频率")
	}
	for i, distance := range d["marker_distance_cm"] {
		g := groups[distance.String()]
		if g == nil {
			fail("谐振标记须有同距离实际扫描")
		}
		freq := d["marker_frequency_mhz"][i]
		if freq.LessThan(d["scan_frequency_mhz"][g.rows[0]]) || freq.GreaterThan(d["scan_frequency_mhz"][g.rows[len(g.rows)-1]]) {
			fail("谐振标记须在对应扫频范围内")
		}
	}
	f0 := pos(mean(d["marker_frequency_mhz"]), "标记平均谐振频率")
	put(f, "wpt_resonance_mhz", f0)
	power := func(prefix string, i int, resistance D) (D, D, D, bool) {
		uv := pos(d[prefix+"input_v"][i], "输入有效值")
		ui := pos(d[prefix+"sense_mv"][i], "电流采样有效值")
		phase := d[prefix+"phase_rad"][i]
		if phase.IsNegative() || phase.GreaterThan(pi) {
			fail("相位绝对值须0至π rad，请勿填角度")
		}
		ul := nonneg(d[prefix+"load_v"][i], "负载有效值")
		monitor := pos(d[prefix+"monitor_v"][i], "信号源有效值监测")
		pin := div(uv.Mul(ui).Mul(microwaveCos(phase)), p["sense_resistance_ohm"])
		actual := div(sq(ul).Mul(n(1000)), resistance)
		normalized := actual.Mul(sq(div(n(5), monitor)))
		chapterRow(f, "wpt_"+prefix+"input_mw", i, pin)
		chapterRow(f, "wpt_"+prefix+"actual_mw", i, actual)
		chapterRow(f, "wpt_"+prefix+"normalized_mw", i, normalized)
		eta := zero
		valid := pin.IsPositive()
		state := "输入有功非正，传输效率未确定"
		if valid {
			eta = div(actual, pin).Mul(n(100))
			chapterRow(f, "wpt_"+prefix+"efficiency_pct", i, eta)
			state = "按实际电气有功计算"
			if eta.GreaterThan(n(100)) {
				state = "效率超过100%，需复查相位、有效值和阻值；未截断"
			}
		}
		f[fmt.Sprintf("wpt_%sstate_%02d", prefix, i+1)] = state
		return normalized, eta, actual, valid
	}
	powers, etas := map[int]D{}, map[int]D{}
	etaValid := map[int]bool{}
	for i := range d["scan_distance_cm"] {
		pl, eta, _, valid := power("scan_", i, p["matched_load_ohm"])
		powers[i] = pl
		etas[i] = eta
		etaValid[i] = valid
	}
	distances, maxima, resP := []D{}, []D{}, []D{}
	resX := []D{}
	resEtaX, resEta := []D{}, []D{}
	for groupIndex, key := range keys {
		g := groups[key]
		id := groupIndex + 1
		chapterRow(f, "wpt_group_distance_cm", groupIndex, g.distance)
		freq, pl, efx, ef := []D{}, []D{}, []D{}, []D{}
		maxIndex := g.rows[0]
		for _, i := range g.rows {
			chapterRow(f, "wpt_scan_group", i, n(id))
			freq = append(freq, d["scan_frequency_mhz"][i])
			pl = append(pl, powers[i])
			if etaValid[i] {
				efx = append(efx, d["scan_frequency_mhz"][i])
				ef = append(ef, etas[i])
			}
			if powers[i].GreaterThan(powers[maxIndex]) {
				maxIndex = i
			}
		}
		coursePlot(f, fmt.Sprintf("wpt_freq_%02d_points", id), freq, pl)
		if len(ef) > 0 {
			coursePlot(f, fmt.Sprintf("wpt_eta_%02d_points", id), efx, ef)
		}
		chapterRow(f, "wpt_group_max_mw", groupIndex, powers[maxIndex])
		chapterRow(f, "wpt_group_max_frequency_mhz", groupIndex, d["scan_frequency_mhz"][maxIndex])
		distances = append(distances, g.distance)
		maxima = append(maxima, powers[maxIndex])
		state := "f0不在本组实际扫描范围，未外插"
		for j, index := range g.rows {
			freq := d["scan_frequency_mhz"][index]
			value, eta, valid, found := zero, zero, false, false
			if freq.Equal(f0) {
				value = powers[index]
				eta = etas[index]
				valid = etaValid[index]
				found = true
				state = "实际f0测点"
			} else if j > 0 && freq.GreaterThan(f0) && d["scan_frequency_mhz"][g.rows[j-1]].LessThan(f0) {
				previous := g.rows[j-1]
				ratio := div(f0.Sub(d["scan_frequency_mhz"][previous]), freq.Sub(d["scan_frequency_mhz"][previous]))
				value = powers[previous].Add(ratio.Mul(powers[index].Sub(powers[previous])))
				eta = etas[previous].Add(ratio.Mul(etas[index].Sub(etas[previous])))
				valid = etaValid[previous] && etaValid[index]
				found = true
				state = "相邻已测功率/效率线性插值"
			}
			if found {
				chapterRow(f, "wpt_group_resonance_mw", groupIndex, value)
				resX = append(resX, g.distance)
				resP = append(resP, value)
				if valid {
					chapterRow(f, "wpt_group_resonance_efficiency_pct", groupIndex, eta)
					resEtaX = append(resEtaX, g.distance)
					resEta = append(resEta, eta)
				}
				break
			}
		}
		f[fmt.Sprintf("wpt_group_resonance_state_%02d", id)] = state
	}
	f["wpt_group_count"] = fmt.Sprint(len(keys))
	coursePlot(f, "wpt_max_distance_points", distances, maxima)
	if len(resP) > 0 {
		coursePlot(f, "wpt_resonance_distance_points", resX, resP)
		best := 0
		for i, v := range resP {
			if v.GreaterThan(resP[best]) {
				best = i
			}
		}
		put(f, "wpt_best_measured_distance_cm", resX[best])
	}
	if len(resEta) > 0 {
		coursePlot(f, "wpt_resonance_eta_points", resEtaX, resEta)
	}
	splitD, splitK := []D{}, []D{}
	courseUnique(d["split_distance_cm"], "分裂双峰距离")
	for i, distance := range d["split_distance_cm"] {
		g := groups[distance.String()]
		if g == nil {
			fail("分裂峰须有同距离实际扫频")
		}
		low, high := d["split_low_mhz"][i], d["split_high_mhz"][i]
		if !high.GreaterThan(low) || !low.LessThan(f0) || !high.GreaterThan(f0) || low.LessThan(d["scan_frequency_mhz"][g.rows[0]]) || high.GreaterThan(d["scan_frequency_mhz"][g.rows[len(g.rows)-1]]) {
			fail("实际双峰频率须有序且在对应扫描范围内")
		}
		delta := high.Sub(low)
		ratio := div(delta, f0)
		k := sqrt(sq(ratio).Add(div(one, n(2).Mul(sq(p["q1"])))).Add(div(one, n(2).Mul(sq(p["q2"])))))
		if !k.LessThan(one) {
			fail("耦合系数≥1，当前近谐振耦合模型不适用")
		}
		chapterRow(f, "wpt_split_delta_mhz", i, delta)
		chapterRow(f, "wpt_split_k", i, k)
		chapterRow(f, "wpt_split_highq_k", i, ratio)
		splitD = append(splitD, distance)
		splitK = append(splitK, k)
	}
	if len(splitD) > 0 {
		coursePlot(f, "wpt_split_distance_points", splitD, splitK)
	}
	loadGroups := map[string][]int{}
	for i, distance := range d["load_distance_cm"] {
		pos(distance, "负载扫描距离")
		if !d["load_frequency_mhz"][i].Equal(f0) {
			fail("负载扫描实际频率须等于本次f0")
		}
		r := d["load_resistance_ohm"][i]
		if r.LessThan(n(20)) || r.GreaterThan(n(300)) {
			fail("变阻负载按讲义20至300Ω范围")
		}
		loadGroups[distance.String()] = append(loadGroups[distance.String()], i)
	}
	loadKeys := []string{}
	for key := range loadGroups {
		loadKeys = append(loadKeys, key)
	}
	sort.Slice(loadKeys, func(i, j int) bool { return dec(loadKeys[i]).LessThan(dec(loadKeys[j])) })
	for groupIndex, key := range loadKeys {
		indices := loadGroups[key]
		if len(indices) < 3 {
			fail("各变阻距离至少3个负载点")
		}
		rs, ps, ex, es := []D{}, []D{}, []D{}, []D{}
		for _, i := range indices {
			r := d["load_resistance_ohm"][i]
			pl, eta, _, valid := power("load_", i, r)
			rs = append(rs, r)
			ps = append(ps, pl)
			if valid {
				ex = append(ex, r)
				es = append(es, eta)
			}
		}
		microwaveIncreasing(rs, "同距离实际负载")
		coursePlot(f, fmt.Sprintf("wpt_load_%02d_points", groupIndex+1), rs, ps)
		if len(es) > 0 {
			coursePlot(f, fmt.Sprintf("wpt_load_eta_%02d_points", groupIndex+1), ex, es)
		}
		chapterRow(f, "wpt_load_group_distance_cm", groupIndex, dec(key))
	}
	f["wpt_load_group_count"] = fmt.Sprint(len(loadKeys))
}
