package experiments

import (
	"fmt"
	"math"
)

// Course formula (3-13), E in keV, result eV per 10^15 atoms/cm².
// Coefficients were checked against the original table, not OCR.
func alphaCrossSection(energy D, element string) D {
	if energy.LessThan(one) || energy.GreaterThan(n(10000)) {
		fail("氦离子阻止截面经验式有效能量为1keV至10MeV")
	}
	coeff := map[string][5]float64{"Al": {2.5, .625, 45.7, .1, 4.359}, "H": {.9661, .4126, 6.92, 8.831, 2.582}, "C": {4.232, .3877, 22.99, 35, 7.993}, "O": {1.776, .5261, 37.11, 15.24, 2.804}}[element]
	e := fl(energy)
	a := coeff[0] * math.Pow(e, coeff[1])
	b := coeff[2] / (e / 1000) * math.Log(1+coeff[3]/(e/1000)+coeff[4]*e/1000)
	return floatD(a * b / (a + b))
}
func alphaStopping(energy D, material string, p map[string]D) D {
	avogadro := dec("6.022e23")
	if material == "al" {
		atoms := div(p["al_density_g_cm3"].Mul(avogadro), p["al_molar_g_mol"])
		return alphaCrossSection(energy, "Al").Mul(atoms).Shift(-15)
	}
	// PET/Mylar C10H8O4, course integer atomic molar masses 12,1,16.
	// User supplies actual bulk density. Do not reuse the source's inconsistent
	// elemental-density figures as though they were the compound density.
	molecules := div(pos(p["mylar_density_g_cm3"], "Mylar采用密度").Mul(avogadro), n(192))
	cross := alphaCrossSection(energy, "C").Mul(n(10)).Add(alphaCrossSection(energy, "H").Mul(n(8))).Add(alphaCrossSection(energy, "O").Mul(n(4)))
	return cross.Mul(molecules).Shift(-15)
}
func alphaIntegralThickness(e0, e1 D, material string, p map[string]D) D {
	result := zero
	// Trapezoidal integration of 1/S, each energy interval <=10keV. Thickness
	// eV/(eV/cm)*1e4 => μm. Reject below-domain energies before entering loop.
	for lo := e1; lo.LessThan(e0); {
		hi := lo.Add(n(10))
		if hi.GreaterThan(e0) {
			hi = e0
		}
		result = result.Add(div(hi.Sub(lo).Mul(n(1000)).Mul(div(one, alphaStopping(lo, material, p)).Add(div(one, alphaStopping(hi, material, p)))), n(2)))
		lo = hi
	}
	return result.Mul(n(10000))
}
func alphaEnergyLoss(f map[string]string, d map[string][]D, p map[string]D) {
	courseUnique(d["cal_peak_channel"], "刻度峰位")
	families := map[string]bool{}
	for i, v := range d["cal_peak_channel"] {
		pos(v, "刻度峰位")
		pos(d["cal_fwhm_channel"][i], "刻度FWHM")
		e := pos(d["cal_energy_kev"][i], "刻度能量")
		found := false
		for family, lines := range map[string][]string{"Pu": {"5105", "5144.3", "5156.59"}, "Am": {"5388", "5442.9", "5485.6"}, "Cm": {"5763", "5805"}} {
			for _, line := range lines {
				if e.Equal(dec(line)) {
					families[family] = true
					found = true
				}
			}
		}
		if !found {
			fail("刻度已知能量须来自讲义Pu/Am/Cm参考谱线")
		}
	}
	if len(families) != 3 {
		fail("刻度须实际包含Pu、Am、Cm三种源")
	}
	fit := chapterLinear(f, "alpha_cal", d["cal_peak_channel"], d["cal_energy_kev"])
	pos(fit.slope, "能量刻度斜率")
	energy := func(channel D) D {
		return pos(fit.slope.Mul(pos(channel, "谱峰峰位")).Add(fit.intercept), "刻度后峰能量")
	}
	width := func(v D) D { return fit.slope.Mul(pos(v, "实际FWHM")) }
	microwaveIncreasing(d["bias_voltage_v"], "偏压")
	selected := false
	resolutions := []D{}
	for i, v := range d["bias_voltage_v"] {
		if v.LessThan(n(10)) || v.GreaterThan(n(120)) {
			fail("偏压采用讲义10至120V范围")
		}
		if v.Equal(p["selected_bias_v"]) {
			selected = true
		}
		resolution := div(width(d["bias_fwhm_channel"][i]), energy(d["bias_peak_channel"][i])).Mul(n(100))
		resolutions = append(resolutions, resolution)
		chapterRow(f, "alpha_bias_resolution_pct", i, resolution)
	}
	if !selected {
		fail("所选偏压须是实际测量点")
	}
	coursePlot(f, "alpha_bias_peak_points", d["bias_voltage_v"], d["bias_peak_channel"])
	coursePlot(f, "alpha_bias_resolution_points", d["bias_voltage_v"], resolutions)
	for i, ch := range d["cal_peak_channel"] {
		chapterRow(f, "alpha_cal_width_kev", i, width(d["cal_fwhm_channel"][i]))
		chapterRow(f, "alpha_cal_energy_fit_kev", i, energy(ch))
	}
	candidates := map[int][]string{1: {"4198", "4151", "4038"}, 2: {"5304"}, 3: {"6076", "6118"}, 4: {"5388", "5442.9", "5485.6"}, 5: {"5105", "5144.3", "5156.59"}, 6: {"5763", "5805"}}
	names := map[int]string{1: "238U", 2: "210Po", 3: "252Cf", 4: "241Am", 5: "239Pu", 6: "244Cm"}
	for i, ch := range d["unknown_peak_channel"] {
		code := microwaveInteger(d["unknown_candidate_code"][i], 1, 6, "未知源候选代码")
		ref := d["unknown_reference_kev"][i]
		valid := false
		for _, line := range candidates[code] {
			if ref.Equal(dec(line)) {
				valid = true
			}
		}
		if !valid {
			fail("候选核素与参考谱线不匹配讲义表6.1")
		}
		e := energy(ch)
		w := width(d["unknown_fwhm_channel"][i])
		chapterRow(f, "alpha_unknown_energy_kev", i, e)
		chapterRow(f, "alpha_unknown_width_kev", i, w)
		chapterRow(f, "alpha_unknown_resolution_pct", i, div(w, e).Mul(n(100)))
		chapterRow(f, "alpha_unknown_error_pct", i, div(e.Sub(ref), ref).Mul(n(100)))
		f[fmt.Sprintf("alpha_unknown_candidate_%02d", i+1)] = names[code]
	}
	for _, material := range []string{"al", "mylar"} {
		layers := d[material+"_layers"]
		if len(layers) == 0 {
			continue
		}
		if len(layers) < 4 || !layers[0].IsZero() {
			fail("薄箔需0片基准及至少3个非零片数")
		}
		microwaveIncreasing(layers, "累计薄箔片数")
		e0 := energy(d[material+"_peak_channel"][0])
		alphaStopping(e0, material, p)
		energies, thickness := []D{}, []D{}
		for i, count := range layers {
			microwaveInteger(count, 0, 100, "薄箔片数")
			e := energy(d[material+"_peak_channel"][i])
			alphaStopping(e, material, p)
			energies = append(energies, e)
			loss := e0.Sub(e)
			if loss.IsNegative() || (i > 0 && !e.LessThan(energies[i-1])) {
				fail("增加薄箔时全能峰能量须低于前一组")
			}
			midpoint := div(e0.Add(e), n(2))
			stopping := alphaStopping(midpoint, material, p)
			xmid := div(loss.Mul(n(1e7)), stopping)
			xin := div(loss.Mul(n(1e7)), alphaStopping(e0, material, p))
			integral := alphaIntegralThickness(e0, e, material, p)
			thickness = append(thickness, integral)
			for key, value := range map[string]D{"energy_kev": e, "loss_kev": loss, "width_kev": width(d[material+"_fwhm_channel"][i]), "mean_energy_kev": midpoint, "stopping_ev_cm": stopping, "thin_um": xin, "mid_um": xmid, "integral_um": integral} {
				chapterRow(f, "alpha_"+material+"_"+key, i, value)
			}
			if material == "al" {
				chapterRow(f, "alpha_al_cross_section", i, alphaCrossSection(midpoint, "Al"))
			}
		}
		coursePlot(f, "alpha_"+material+"_energy_points", layers, energies)
		fit := chapterLinear(f, "alpha_"+material+"_thickness", layers, thickness)
		pos(fit.slope, "单片厚度")
	}
}
