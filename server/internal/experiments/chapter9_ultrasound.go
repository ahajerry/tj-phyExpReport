package experiments

import (
	"fmt"
	"phyexp/server/internal/domain"
	"strings"
)

func ultrasoundStatistic(f map[string]string, key string, values []D) D {
	average := mean(values)
	if len(values) > 1 {
		pair(f, key+"_mean", key+"_sem", average, sem(values))
	} else {
		put(f, key+"_mean", average)
	}
	return average
}

func solidUltrasound(f map[string]string, d map[string][]D, p map[string]D, bottomTimes []domain.Scalar) {
	var steelSpeed, steelDelay D
	for _, material := range []string{"steel", "aluminum", "organic"} {
		speeds, delays := []D{}, []D{}
		record := func(i int, speed, delay D) {
			speeds = append(speeds, speed)
			delays = append(delays, nonneg(delay, "系统延时"))
			chapterRow(f, material+"_speed", i, speed)
			chapterRow(f, material+"_delay", i, delay)
		}
		if material == "organic" {
			for i, first := range d["organic_thickness_1_mm"] {
				d1 := pos(first, "有机玻璃厚度 d₁")
				d2 := pos(d["organic_thickness_2_mm"][i], "有机玻璃厚度 d₂")
				t1 := pos(d["organic_first_bottom_1_us"][i], "厚度 d₁ 首回波声时")
				t2 := pos(d["organic_first_bottom_2_us"][i], "厚度 d₂ 首回波声时")
				if d1.Equal(d2) || t1.Equal(t2) {
					fail("两厚度法要求厚度及回波时刻均不同")
				}
				speed := pos(div(n(2000).Mul(d1.Sub(d2)), t1.Sub(t2)), "有机玻璃声速（厚度差与声时差须同号）")
				// This form cancels exactly before division, including when the true delay is zero.
				delay := div(d1.Mul(t2).Sub(d2.Mul(t1)), d1.Sub(d2))
				record(i, speed, delay)
			}
		} else {
			for i, thickness := range d[material+"_thickness_mm"] {
				interval := pos(d[material+"_bottom_interval_us"][i], "相邻底面回波间隔")
				record(i, div(n(2000).Mul(pos(thickness, "试样厚度")), interval), d[material+"_first_bottom_us"][i].Sub(interval))
			}
		}
		speed := ultrasoundStatistic(f, material+"_speed", speeds)
		delay := ultrasoundStatistic(f, material+"_delay", delays)
		chapterError(f, material+"_error_percent", speed, p[material+"_reference_speed_m_s"])
		if material == "steel" {
			steelSpeed, steelDelay = speed, delay
		}
	}
	for i, echo := range d["defect_echo_us"] {
		thickness := pos(d["defect_thickness_mm"][i], "含孔钢块实测厚度")
		depth := div(pos(echo.Sub(steelDelay), "缺陷回波扣除钢标定延时后的声时").Mul(steelSpeed), n(2000))
		if !depth.IsPositive() || !depth.LessThan(thickness) {
			fail("孔深须在入射面与底面之间")
		}
		chapterRow(f, "defect_depth_mm", i, depth)
		if strings.TrimSpace(string(bottomTimes[i])) == "" {
			continue
		}
		bottom := number(bottomTimes[i])
		if !bottom.GreaterThan(echo) {
			fail("底面回波必须晚于缺陷回波")
		}
		derived := div(bottom.Sub(steelDelay).Mul(steelSpeed), n(2000))
		chapterRow(f, "bottom_thickness_mm", i, derived)
		chapterError(f, fmt.Sprintf("bottom_error_percent_%02d", i+1), derived, thickness)
	}
}

func validateUltrasoundRecords(p domain.Payload) {
	r := p.UltrasoundRecords
	if r == nil {
		return
	}
	if p.ExperimentID != domain.UltrasoundID {
		fail("仅固体声速测量及内部缺陷检测接受超声采集记录")
	}
	for group, setting := range r.Settings {
		if group != "steel" && group != "aluminum" && group != "organic" {
			fail("采集设置材料无效")
		}
		for _, v := range []domain.Scalar{setting.ComparisonLevelV, setting.TimeGateUs, setting.AmplitudeGateUs} {
			if v != "" {
				number(v)
			}
		}
	}
	lengths := map[string]int{"steel": len(p.Data["steel_thickness_mm"]), "aluminum": len(p.Data["aluminum_thickness_mm"]), "organic": len(p.Data["organic_thickness_1_mm"]), "defect": len(p.Data["defect_echo_us"])}
	for _, echo := range r.Echoes {
		if echo.Row < 1 || echo.Row > lengths[echo.Group] {
			fail("回波记录的测量组或测点不存在")
		}
		validKind := false
		switch echo.Group {
		case "steel", "aluminum":
			validKind = echo.Kind == "firstBottom" || echo.Kind == "secondBottom"
		case "organic":
			validKind = echo.Kind == "bottomD1" || echo.Kind == "bottomD2"
		case "defect":
			validKind = echo.Kind == "defect" || echo.Kind == "bottom"
			if echo.Kind == "bottom" && (len(p.Data["defect_bottom_echo_us"]) < echo.Row || strings.TrimSpace(string(p.Data["defect_bottom_echo_us"][echo.Row-1])) == "") {
				fail("未辨认的底面回波不能填写底波记录")
			}
		}
		if !validKind {
			fail("回波类型与所选测量组不符")
		}
		if echo.AmplitudeV != "" {
			number(echo.AmplitudeV)
		}
		if echo.AmplitudeV == "" && echo.Attachment == nil {
			fail("回波记录须包含实测幅度或波形附件")
		}
		if echo.Attachment != nil && (*echo.Attachment < 1 || *echo.Attachment > 5) {
			fail("回波记录的附件编号无效")
		}
	}
}
