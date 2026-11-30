package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func chapterPayload(t *testing.T, id string) domain.Payload {
	t.Helper()
	for _, c := range chapterReferences(t) {
		if c.Payload.ExperimentID == id {
			return clone(c.Payload)
		}
	}
	t.Fatalf("missing %s", id)
	return domain.Payload{}
}
func TestChapter9ExtensionBoundaries(t *testing.T) {
	tests := []struct {
		name, id string
		change   func(*domain.Payload)
	}{
		{"rotation above hardware limit", "rotating-liquid", func(p *domain.Payload) { p.Data["height_rpm"][0] = "151" }},
		{"screen below liquid", "rotating-liquid", func(p *domain.Payload) { p.Parameters["screen_height_mm"] = "40" }},
		{"suspended cylinder touches bucket", "rotating-liquid", func(p *domain.Payload) { p.Data["cylinder_radius_mm"][0] = "30" }},
		{"missing bottom correction gap", "rotating-liquid", func(p *domain.Payload) { p.Data["bottom_gap_mm"][0] = "0" }},
		{"water temperature out of formula", "surface-tension", func(p *domain.Payload) { p.Parameters["water_temperature_c"] = "61" }},
		{"ring inner larger", "surface-tension", func(p *domain.Payload) { p.Data["ring_inner_mm"][0] = "40" }},
		{"pull not above weight", "surface-tension", func(p *domain.Payload) { p.Data["ring_pull_reading"][0] = "100" }},
		{"rotor too short", "surface-tension", func(p *domain.Payload) { p.Data["rotor_length_px"][0] = "160" }},
		{"optional missing replaced unknown", "surface-tension", func(p *domain.Payload) { delete(p.Data, "plate_force_mn"); p.Data["unexpected"] = []domain.Scalar{} }},
		{"invalid contact angle", "surface-tension", func(p *domain.Payload) {
			p.Data["sessile_sigma_mn_m"] = []domain.Scalar{"72"}
			p.Data["sessile_angle_deg"] = []domain.Scalar{"181"}
		}},
		{"zero bragg angle", "xray-diffraction", func(p *domain.Payload) { p.Data["nacl_alpha_deg"][0] = "0" }},
		{"fractional order", "xray-diffraction", func(p *domain.Payload) { p.Data["lif_order"][0] = "1.5" }},
		{"missing zero thickness baseline", "xray-diffraction", func(p *domain.Payload) { p.Data["bare_thickness_mm"][0] = "0.1" }},
		{"zero photon rate", "xray-diffraction", func(p *domain.Payload) { p.Data["zr_rate_s"][0] = "0" }},
		{"scan out of range", "photoelectric-effect", func(p *domain.Payload) { p.Data["iv_voltage_v"][5] = "51" }},
		{"duplicate cutoff wavelength", "photoelectric-effect", func(p *domain.Payload) { p.Data["cutoff_wavelength_nm"][1] = "365" }},
		{"negative aperture", "photoelectric-effect", func(p *domain.Payload) { p.Data["aperture_mm"][0] = "-2" }},
		{"missing half height crossing", "optical-spectrum", func(p *domain.Payload) { p.Data["mercury_intensity"][0] = "6"; p.Data["mercury_intensity"][1] = "6" }},
		{"peak on boundary", "optical-spectrum", func(p *domain.Payload) { p.Data["mercury_intensity"][0] = "20" }},
		{"invalid balmer level", "optical-spectrum", func(p *domain.Payload) { p.Data["balmer_n"][0] = "2" }},
		{"two cylinders total mass zero", "trifilar-pendulum", func(p *domain.Payload) { p.Parameters["mass_pair_g"] = "0" }},
		{"fractional cycle count", "trifilar-pendulum", func(p *domain.Payload) { p.Parameters["cycles_empty"] = "10.5" }},
		{"groove not larger than cylinder", "trifilar-pendulum", func(p *domain.Payload) {
			for i := range p.Data["groove_diameter_cm"] {
				p.Data["groove_diameter_cm"][i] = "2"
			}
		}},
		{"cauchy duplicate wavelength", "cauchy-dispersion", func(p *domain.Payload) { p.Data["wavelength_nm"][1] = p.Data["wavelength_nm"][0] }},
		{"cauchy invalid angular reading", "cauchy-dispersion", func(p *domain.Payload) { p.Data["apex_1_deg"][0] = "361" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := chapterPayload(t, test.id)
			test.change(&p)
			if _, _, err := Calculate(p); err == nil {
				t.Fatal("invalid data accepted")
			}
		})
	}
}
func TestChapter9SurfaceOptionalMethods(t *testing.T) {
	p := chapterPayload(t, "surface-tension")
	p.Data["plate_force_mn"] = []domain.Scalar{"1.456"}
	p.Data["plate_perimeter_mm"] = []domain.Scalar{"20"}
	p.Data["drop_pressure_pa"] = []domain.Scalar{"291.2"}
	p.Data["drop_radius_mm"] = []domain.Scalar{"0.5"}
	p.Data["sessile_sigma_mn_m"] = []domain.Scalar{"72.80"}
	p.Data["sessile_angle_deg"] = []domain.Scalar{"60.0"}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"plate_sigma_01", "drop_sigma_01", "sessile_mean"} {
		if !dec(f[key]).Equal(dec("72.8")) {
			t.Fatal(key, f[key])
		}
	}
	// The single calibration/weight readings use u=0.5, not 0.5/sqrt(3).
	// u_F^2=(0.1*0.5/sqrt(3))^2+(0.1*0.5)^2+(16/500*0.5)^2 mN².
	if dec(f["ring_net_u_mn"]).Sub(sqrt(dec("0.0008333333333333333333333333333333333").Add(dec("0.0025")).Add(dec("0.000256")))).Abs().GreaterThan(dec("1e-7")) {
		t.Fatal("calibration correlation/uncertainty", f["ring_net_u_mn"])
	}
}
func TestChapter9PhysicalInvariants(t *testing.T) {
	p := chapterPayload(t, "photoelectric-effect")
	for i, v := range p.Data["cutoff_voltage_v"] {
		p.Data["cutoff_voltage_v"][i] = scalar(number(v).Neg())
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if dec(f["planck_h"]).Sub(dec("6.408e-34")).Abs().GreaterThan(dec("1e-45")) {
		t.Fatal("voltage sign changed h")
	}
	p = chapterPayload(t, "optical-spectrum")
	p.Data["isotope_h_nm"] = []domain.Scalar{"656.328"}
	p.Data["isotope_d_nm"] = []domain.Scalar{"656.164"}
	p.Data["nuclear_mass_ratio"] = []domain.Scalar{"2"}
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["proton_electron_ratio_01"] != "2000" {
		t.Fatal(f["proton_electron_ratio_01"])
	}
	p = chapterPayload(t, "trifilar-pendulum")
	for _, key := range []string{"empty", "ring", "pair", "disk"} {
		p.Parameters["cycles_"+key] = "20"
		for i, v := range p.Data["time_"+key] {
			p.Data["time_"+key][i] = scalar(number(v).Mul(n(2)))
		}
	}
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["inertia_pair"] != "0.00051" {
		t.Fatal("cycle count conversion", f["inertia_pair"])
	}
	p = chapterPayload(t, "cauchy-dispersion")
	for _, keys := range [][]string{{"apex_1_deg", "apex_2_deg"}, {"apex_1p_deg", "apex_2p_deg"}, {"initial_1_deg", "line_1_deg"}, {"initial_2_deg", "line_2_deg"}} {
		p.Data[keys[0]], p.Data[keys[1]] = p.Data[keys[1]], p.Data[keys[0]]
	}
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["cauchy_a"] != "1.5" || f["cauchy_b"] != "0.004" {
		t.Fatal("vernier direction/zero crossing", f["cauchy_a"], f["cauchy_b"])
	}
}

func TestChapter9NoiseBoundaries(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"299 readings", func(p *domain.Payload) { p.Data["traffic_level_db"] = p.Data["traffic_level_db"][:299] }},
		{"calibration difference exactly limit", func(p *domain.Payload) { p.Parameters["calibration_grid_after_db"] = "94.5" }},
		{"negative count", func(p *domain.Payload) { p.Parameters["vehicle_count"] = "-1" }},
		{"fractional count", func(p *domain.Payload) { p.Parameters["vehicle_count"] = "1.5" }},
		{"short distance window", func(p *domain.Payload) { p.Parameters["distance_duration_s"] = "599" }},
		{"short grid window", func(p *domain.Payload) { p.Data["grid_duration_s"][0] = "299" }},
		{"duplicate grid", func(p *domain.Payload) {
			p.Data["grid_x_m"][1] = p.Data["grid_x_m"][0]
			p.Data["grid_y_m"][1] = p.Data["grid_y_m"][0]
		}},
		{"repeated distance", func(p *domain.Payload) { p.Data["distance_edge_m"][1] = p.Data["distance_edge_m"][0] }},
		{"invalid sound level", func(p *domain.Payload) { p.Data["traffic_level_db"][0] = "201" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := chapterPayload(t, "environmental-noise")
			test.mutate(&p)
			if _, _, err := Calculate(p); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
	p := chapterPayload(t, "environmental-noise")
	for i := range p.Data["traffic_level_db"] {
		p.Data["traffic_level_db"][i] = "55.00"
	}
	p.Parameters["vehicle_count"] = "124"
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"traffic_leq", "traffic_l10", "traffic_l50", "traffic_l90", "traffic_npl", "traffic_normal_leq", "traffic_normal_npl"} {
		if f[key] != "55" {
			t.Fatal(key, f[key])
		}
	}
	if f["traffic_sigma"] != "0" || f["distance_log_coefficient"] != "15" {
		t.Fatal("constant readings / flow threshold", f)
	}
	// Preserve a clear distinction between dB arithmetic mean and energy mean;
	// a global dB offset changes both by the same amount and leaves sigma/TNI spread unchanged.
	p = chapterPayload(t, "environmental-noise")
	baseline, _, _ := Calculate(p)
	for i, v := range p.Data["traffic_level_db"] {
		p.Data["traffic_level_db"][i] = scalar(number(v).Add(n(10)))
	}
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if dec(f["traffic_leq"]).Sub(dec(baseline["traffic_leq"])).Sub(n(10)).Abs().GreaterThan(dec("0.0001")) || f["traffic_sigma"] != baseline["traffic_sigma"] {
		t.Fatal("dB offset invariance")
	}
}
