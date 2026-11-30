package experiments

import (
	"fmt"
	"sort"
)

func bridgePositiveID(v D, label string) int {
	k := sodiumInteger(v, label)
	if k == 0 {
		fail(label + "须为正整数")
	}
	return k
}
func bridgeSensor(v D) int {
	k := bridgePositiveID(v, "传感器编号")
	if k > 6 {
		fail("复杂桥传感器编号须1至6")
	}
	return k
}
func bridgeFrequency(v, fs D) {
	if !v.GreaterThan(zero) || v.GreaterThanOrEqual(div(fs, n(2))) {
		fail("模态频率须正且严格低于实际采样率一半，防止奈奎斯特边界混淆")
	}
}
func bridgeStats(a []D) (D, D) {
	m := mean(a)
	ss := zero
	for _, v := range a {
		ss = ss.Add(sq(v.Sub(m)))
	}
	return m, sqrt(div(ss, n(len(a)*(len(a)-1))))
}
func bridgeVibration(f map[string]string, d map[string][]D, p map[string]D) {
	if !p["tension_sign"].Equal(one) && !p["tension_sign"].Equal(n(-1)) {
		fail("受拉符号须填1或−1")
	}
	staticSeen := map[string]bool{}
	structures := map[int]bool{}
	for i, v := range d["static_structure"] {
		structure := bridgePositiveID(v, "基本结构编号")
		if structure > 6 {
			fail("基本结构编号须1至6")
		}
		structures[structure] = true
		member := bridgePositiveID(d["static_member"][i], "杆件编号")
		mass := pos(d["static_mass_kg"][i], "实际挂载质量")
		ran := pos(d["static_range_n"][i], "实际量程")
		key := fmt.Sprintf("%d/%d/%s", structure, member, mass.String())
		if staticSeen[key] {
			fail("同结构杆件与载荷重复，三次读数应填同一行")
		}
		staticSeen[key] = true
		a := []D{d["static_force_1_n"][i], d["static_force_2_n"][i], d["static_force_3_n"][i]}
		for _, force := range a {
			if force.Abs().GreaterThan(ran) {
				fail("静力读数超出该通道实际量程")
			}
		}
		m, u := bridgeStats(a)
		chapterRow(f, "bridge_static_mean_n", i, m)
		chapterRow(f, "bridge_static_u_n", i, u)
		tension := m.Mul(p["tension_sign"])
		state := "均值为零"
		if tension.IsPositive() {
			state = "受拉"
		} else if tension.IsNegative() {
			state = "受压"
		}
		f[fmt.Sprintf("bridge_static_state_%02d", i+1)] = state
	}
	if len(structures) < 2 {
		fail("至少记录两种实际基本桥结构用于受力对比")
	}
	type mode struct {
		condition, id, excitation int
		mass, position            D
		rows                      map[int]int
		values                    []D
	}
	modes := map[string]*mode{}
	conditions := map[int]string{}
	for i, v := range d["free_condition"] {
		condition := bridgePositiveID(v, "工况编号")
		id := bridgePositiveID(d["free_mode"][i], "模态编号")
		sensor := bridgeSensor(d["free_sensor"][i])
		excitation := bridgePositiveID(d["free_excitation"][i], "激励方式")
		if excitation > 3 {
			fail("激励编码须1至3")
		}
		mass, position := d["free_mass_kg"][i], d["free_position_mm"][i]
		if mass.IsNegative() {
			fail("附加质量不能为负")
		}
		metadata := fmt.Sprintf("%d/%s/%s", excitation, mass.String(), position.String())
		if old, ok := conditions[condition]; ok && old != metadata {
			fail("同工况的激励、附加质量及位置须一致")
		}
		conditions[condition] = metadata
		key := fmt.Sprintf("%d/%d", condition, id)
		m := modes[key]
		if m == nil {
			m = &mode{condition: condition, id: id, excitation: excitation, mass: mass, position: position, rows: map[int]int{}}
			modes[key] = m
		}
		if _, ok := m.rows[sensor]; ok {
			fail("同工况模态传感器只能一行，三次敲击分别填列")
		}
		m.rows[sensor] = i
		a := []D{d["free_frequency_1_hz"][i], d["free_frequency_2_hz"][i], d["free_frequency_3_hz"][i]}
		for _, freq := range a {
			bridgeFrequency(freq, p["sample_rate_hz"])
		}
		avg, u := bridgeStats(a)
		m.values = append(m.values, avg)
		chapterRow(f, "bridge_free_mean_hz", i, avg)
		chapterRow(f, "bridge_free_u_hz", i, u)
	}
	reference := bridgePositiveID(p["reference_condition"], "基准工况")
	if _, ok := conditions[reference]; !ok {
		fail("基准工况未出现在实际自由振动记录中")
	}
	keys := []string{}
	for k, m := range modes {
		if len(m.rows) != 6 {
			fail("每个工况和模态须完整记录六个传感器的三次敲击峰位")
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for i, k := range keys {
		m := modes[k]
		avg := mean(m.values)
		lo, hi := m.values[0], m.values[0]
		for _, v := range m.values {
			if v.LessThan(lo) {
				lo = v
			}
			if v.GreaterThan(hi) {
				hi = v
			}
		}
		chapterRow(f, "bridge_mode_condition", i, n(m.condition))
		chapterRow(f, "bridge_mode_id", i, n(m.id))
		chapterRow(f, "bridge_mode_frequency_hz", i, avg)
		chapterRow(f, "bridge_mode_spread_hz", i, hi.Sub(lo))
		chapterRow(f, "bridge_mode_mass_kg", i, m.mass)
		chapterRow(f, "bridge_mode_position_mm", i, m.position)
		chapterRow(f, "bridge_mode_excitation", i, n(m.excitation))
		base := modes[fmt.Sprintf("%d/%d", reference, m.id)]
		if base != nil && base.excitation == m.excitation {
			chapterRow(f, "bridge_mode_change_pct", i, div(avg.Sub(mean(base.values)), mean(base.values)).Mul(n(100)))
		}
	}
	f["bridge_mode_count"] = fmt.Sprint(len(keys))
	forcedSeen := map[string]bool{}
	forcedGroups := map[string][]int{}
	for i, v := range d["forced_condition"] {
		condition, id, sensor := bridgePositiveID(v, "受迫工况"), bridgePositiveID(d["forced_mode"][i], "受迫模态"), bridgeSensor(d["forced_sensor"][i])
		if modes[fmt.Sprintf("%d/%d", condition, id)] == nil {
			fail("受迫记录须引用实际自由振动工况及模态")
		}
		freq := d["forced_frequency_hz"][i]
		bridgeFrequency(freq, p["sample_rate_hz"])
		drive := pos(d["forced_drive_v"][i], "驱动电压幅值")
		response := d["forced_response_n"][i]
		if response.IsNegative() {
			fail("力响应幅值不能为负")
		}
		limit := n(5)
		if sensor == 6 {
			limit = n(100)
		}
		if response.GreaterThan(limit) {
			fail("复杂桥力幅值超过五个5N/一个100N量程")
		}
		group := fmt.Sprintf("%d/%d/%s", condition, id, freq.String())
		key := fmt.Sprintf("%s/%d", group, sensor)
		if forcedSeen[key] {
			fail("受迫工况/模态/频率/传感器重复")
		}
		forcedSeen[key] = true
		if old := forcedGroups[group]; len(old) > 0 && !d["forced_drive_v"][old[0]].Equal(drive) {
			fail("同频率组驱动幅值须一致")
		}
		forcedGroups[group] = append(forcedGroups[group], i)
	}
	for _, rows := range forcedGroups {
		if len(rows) != 6 {
			fail("每个受迫频率须完整记录六传感器力幅值")
		}
		largest := zero
		for _, i := range rows {
			if d["forced_response_n"][i].GreaterThan(largest) {
				largest = d["forced_response_n"][i]
			}
		}
		for _, i := range rows {
			ratio := zero
			if !largest.IsZero() {
				ratio = div(d["forced_response_n"][i], largest)
			}
			chapterRow(f, "bridge_forced_relative", i, ratio)
		}
	}
	type spectrum struct {
		condition, sensor int
		rows              []int
	}
	spectra := map[int]*spectrum{}
	for i, v := range d["fft_scan"] {
		id, condition, sensor := bridgePositiveID(v, "FFT谱编号"), bridgePositiveID(d["fft_condition"][i], "FFT工况"), bridgeSensor(d["fft_sensor"][i])
		if _, ok := conditions[condition]; !ok {
			fail("FFT引用未知工况")
		}
		freq := d["fft_frequency_hz"][i]
		if freq.IsNegative() || freq.GreaterThan(div(p["sample_rate_hz"], n(2))) {
			fail("FFT频点超出0至奈奎斯特频率")
		}
		if d["fft_amplitude"][i].IsNegative() {
			fail("FFT幅值不能为负")
		}
		s := spectra[id]
		if s == nil {
			s = &spectrum{condition: condition, sensor: sensor}
			spectra[id] = s
		}
		if s.condition != condition || s.sensor != sensor {
			fail("同FFT谱须对应同工况和传感器")
		}
		s.rows = append(s.rows, i)
	}
	for id, s := range spectra {
		if len(s.rows) < 3 {
			fail("FFT谱至少三个实际频点")
		}
		x, y := []D{}, []D{}
		for _, i := range s.rows {
			x = append(x, d["fft_frequency_hz"][i])
			y = append(y, d["fft_amplitude"][i])
		}
		courseUnique(x, "FFT频率")
		coursePlot(f, fmt.Sprintf("bridge_fft_%d_points", id), x, y)
	}
	for i, v := range d["node_condition"] {
		condition, id := bridgePositiveID(v, "节点工况"), bridgePositiveID(d["node_mode"][i], "节点模态")
		if modes[fmt.Sprintf("%d/%d", condition, id)] == nil {
			fail("节点记录引用未知工况/模态")
		}
		kind := d["node_kind"][i]
		if !kind.Equal(one) && !kind.Equal(n(2)) {
			fail("节点类型须1节点2腹点")
		}
	}
}
