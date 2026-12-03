package render

import (
	"encoding/json"
	"fmt"
	"math"
	"phyexp/server/internal/domain"
	"phyexp/server/internal/experiments"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const TypstVersion = "0.15.1"

type templateData struct {
	UltrasoundRecords *domain.UltrasoundRecords  `json:"ultrasoundRecords,omitempty"`
	Title             string                     `json:"title"`
	Fields            map[string]string          `json:"fields"`
	Data              map[string][]domain.Scalar `json:"data"`
	Plots             map[string][][2]string     `json:"plots"`
	Tables            []domain.Table             `json:"tables"`
	Images            []string                   `json:"images"`
}

var pointRE = regexp.MustCompile(`\(\s*([+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)\s*,\s*([+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)\s*\)`)

var plotFields = map[string][]string{
	"vacuum-diode":            {"iv_all_points", "iv_line", "richardson_points", "richardson_line", "magnetic_result_points", "magnetic_result_line", "energy_ratio_points", "energy_difference_points", "heat_550_points", "heat_600_points", "heat_650_points", "heat_700_points", "heat_750_points", "magnetic_2_all_points", "magnetic_2_plateau_line", "magnetic_2_drop_line", "magnetic_3_all_points", "magnetic_3_plateau_line", "magnetic_3_drop_line", "magnetic_4_all_points", "magnetic_4_plateau_line", "magnetic_4_drop_line", "magnetic_5_all_points", "magnetic_5_plateau_line", "magnetic_5_drop_line"},
	"environmental-noise":     {"traffic_points", "traffic_cumulative", "traffic_histogram", "distance_measured_points", "distance_theory_points"},
	"optical-spectrum":        {"mercury_points", "mercury_half_line", "led_points", "led_half_line", "rydberg_points", "rydberg_line", "balmer_lines"},
	"cauchy-dispersion":       {"dispersion_points", "dispersion_curve"},
	"rotating-liquid":         {"rotation_points", "rotation_line", "focus_points", "focus_theory_points"},
	"xray-diffraction":        {"bare_points", "bare_line", "zr_points", "zr_line"},
	"photoelectric-effect":    {"iv_365_points", "iv_404_points", "iv_435_points", "iv_546_points", "iv_577_points", "aperture_points", "aperture_line", "aperture_raw_points", "distance_points", "distance_line", "distance_raw_points", "cutoff_points", "cutoff_line"},
	"string-vibration":        {"mode_points", "mode_line", "length_points", "length_line", "tension_points", "tension_line", "density_points", "density_line"},
	"simple-pendulum":         {"angle_points", "angle_line", "length_points", "length_line"},
	"metal-thermal-expansion": {"expansion_points", "expansion_line"},
	"metal-specific-heat":     {"cooling_points", "before_line", "after_line", "correction_line"},
	"young-modulus":           {"young_graph_points", "young_graph_line", "young_graph_a", "young_graph_b"},
	"millikan":                {"charge_graph_points", "charge_graph_fit_points"},
	"moment-of-inertia":       {"slider_graph_points", "slider_graph_theory_points"},
	"forced-vibration":        {"normalized_amplitude_graph_points", "half_power_line_points", "phase_graph_points"},
}

// Plot coordinates are calculated in Go. Only this rendering adapter parses
// the existing coordinate representation; physical calculations stay in Go.
func parsePoints(raw string) ([][2]string, error) {
	if strings.TrimSpace(pointRE.ReplaceAllString(raw, "")) != "" {
		return nil, fmt.Errorf("作图坐标无效")
	}
	matches := pointRE.FindAllStringSubmatch(raw, -1)
	if len(matches) == 0 || len(matches) > 10000 {
		return nil, fmt.Errorf("作图坐标数量无效")
	}
	points := make([][2]string, 0, len(matches))
	for _, m := range matches {
		for _, v := range m[1:] {
			n, err := strconv.ParseFloat(v, 64)
			if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
				return nil, fmt.Errorf("作图坐标无效")
			}
		}
		points = append(points, [2]string{m[1], m[2]})
	}
	return points, nil
}

func ValidateTables(tables []domain.Table) error {
	if len(tables) > 3 {
		return fmt.Errorf("原始数据表最多三张")
	}
	for _, t := range tables {
		if len(t.Headers) < 2 || len(t.Headers) > 8 || len(t.Rows) > 60 || utf8.RuneCountInString(t.Title) > 200 {
			return fmt.Errorf("原始数据表格式无效")
		}
		for _, row := range append([][]string{t.Headers}, t.Rows...) {
			if len(row) != len(t.Headers) {
				return fmt.Errorf("原始数据表列数不一致")
			}
			for _, cell := range row {
				if utf8.RuneCountInString(cell) > 80 {
					return fmt.Errorf("表格单元格过长")
				}
			}
		}
	}
	return nil
}

func DataJSON(fields map[string]string, p domain.Payload, images []string) ([]byte, error) {
	if err := ValidateTables(p.SourceTables); err != nil {
		return nil, err
	}
	d := templateData{UltrasoundRecords: p.UltrasoundRecords, Title: experiments.Title(p.ExperimentID), Fields: fields, Data: p.Data,
		Plots: map[string][][2]string{}, Tables: []domain.Table{}, Images: append([]string{}, images...)}
	for _, key := range plotFields[p.ExperimentID] {
		points, err := parsePoints(fields[key])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		d.Plots[key] = points
	}
	// These experiments have plots varying with measured groups or optional data.
	// Only Go-generated, namespaced coordinates
	// are adapted here; no calculation or user-supplied markup is evaluated.
	plotPrefix := map[string]string{"pn-junction": "pn_", "thermoelectric-effect": "te_", "thermal-radiation": "ir_", "film-conductivity": "film_", "sensor-characteristics": "sensor_", "ac-resonance": "ac_", "weak-signal": "weak_", "nv-center": "nv_", "sodium-spectrum": "na_", "bridge-vibration": "bridge_", "fuel-cell": "fuel_", "pasco-oscillator": "pasco_", "microwave-spectrometer": "mw_", "alpha-energy-loss": "alpha_", "liquid-crystal": "lc_", "mri": "nmr_", "liquid-ultrasound": "lus_", "wireless-power": "wpt_", "infrared-spectrum": "ftir_", "mass-density": "density_", "doppler": "doppler_", "smart-cart-dynamics": "cart_", "joule-equivalent": "joule_", "air-heat-engine": "engine_", "telescope-sunspots": "scope_", "potentiometer": "pot_", "dc-bridges": "dcb_", "nonlinear-elements": "nl_"}[p.ExperimentID]
	if plotPrefix != "" {
		for key, raw := range fields {
			if strings.HasPrefix(key, plotPrefix) && (strings.HasSuffix(key, "_points") || strings.HasSuffix(key, "_line") || strings.HasSuffix(key, "_curve")) {
				points, err := parsePoints(raw)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", key, err)
				}
				d.Plots[key] = points
			}
		}
	}
	for _, table := range p.SourceTables {
		if p.ExperimentID == "millikan" && len(table.Headers) == 4 {
			empty := true
			for _, row := range table.Rows {
				if strings.TrimSpace(row[3]) != "" {
					empty = false
					break
				}
			}
			if empty {
				table.Headers = table.Headers[:3]
				rows := make([][]string, len(table.Rows))
				for i, row := range table.Rows {
					rows[i] = row[:3]
				}
				table.Rows = rows
			}
		}
		d.Tables = append(d.Tables, table)
	}
	// JSON strings, never source interpolation or eval, are the user-data boundary.
	return json.MarshalIndent(d, "", "  ")
}
