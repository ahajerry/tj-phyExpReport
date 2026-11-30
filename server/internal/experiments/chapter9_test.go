package experiments

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"phyexp/server/internal/domain"
	"reflect"
	"testing"
)

type chapterReference struct {
	Name     string
	Payload  domain.Payload
	Expected map[string]struct{ Value, Tolerance string }
}

func chapterReferences(t *testing.T) []chapterReference {
	t.Helper()
	b, err := os.ReadFile("../../testdata/chapter9-reference.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []chapterReference
	if err = json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}
func TestChapter9References(t *testing.T) {
	for _, c := range chapterReferences(t) {
		t.Run(c.Name, func(t *testing.T) {
			original := clone(c.Payload)
			before, _ := json.Marshal(c.Payload)
			f, normalized, err := Calculate(c.Payload)
			if err != nil {
				t.Fatal(err)
			}
			after, _ := json.Marshal(c.Payload)
			if !bytes.Equal(before, after) || !reflect.DeepEqual(original.Data, normalized.Data) {
				t.Fatal("raw input mutated")
			}
			for key, want := range c.Expected {
				value, ok := f[key]
				if !ok {
					t.Fatalf("missing %s", key)
				}
				if dec(value).Sub(dec(want.Value)).Abs().GreaterThan(dec(want.Tolerance)) {
					t.Errorf("%s: got %s want %s ± %s", key, value, want.Value, want.Tolerance)
				}
			}
			for key, readings := range c.Payload.Data {
				for i, x := range readings {
					if f[fmt.Sprintf("%s_%02d", key, i+1)] != string(x) {
						t.Fatal("raw reading text changed", key, i)
					}
				}
			}
		})
	}
}
func TestChapter9RejectsInvalidInput(t *testing.T) {
	cases := chapterReferences(t)
	mutations := []struct {
		name   string
		index  int
		mutate func(*domain.Payload)
	}{
		{"unknown field", 0, func(p *domain.Payload) { p.Data["unexpected"] = []domain.Scalar{"1"} }},
		{"missing parameter", 0, func(p *domain.Payload) { delete(p.Parameters, "ball_radius_m") }},
		{"unequal columns", 0, func(p *domain.Payload) { p.Data["angle_time_1"] = p.Data["angle_time_1"][:3] }},
		{"blank reading", 0, func(p *domain.Payload) { p.Data["angle_time_1"][0] = "" }},
		{"small angle boundary", 0, func(p *domain.Payload) { p.Parameters["small_angle_deg"] = "3" }},
		{"negative period", 0, func(p *domain.Payload) { p.Data["length_time_1"][0] = "-1" }},
		{"duplicate angle", 0, func(p *domain.Payload) { p.Data["angle_deg"][1] = p.Data["angle_deg"][0] }},
		{"no mixture mass", 1, func(p *domain.Payload) { p.Parameters["total_mass_g"] = "120" }},
		{"non sample mixing boundary", 1, func(p *domain.Payload) { p.Parameters["mix_start_s"] = "2.5" }},
		{"too few cooling points", 1, func(p *domain.Payload) { p.Parameters["mix_start_s"] = "1" }},
		{"reversed mixing", 1, func(p *domain.Payload) { p.Parameters["mix_start_s"] = "7" }},
		{"non increasing time", 1, func(p *domain.Payload) { p.Data["time_s"][1] = "0" }},
		{"invalid corrected temperature", 1, func(p *domain.Payload) { p.Parameters["metal_initial_c"] = "45" }},
		{"outside compensation area", 1, func(p *domain.Payload) { p.Data["temperature_c"][3] = "200" }},
		{"rising cooling segment", 1, func(p *domain.Payload) { p.Data["temperature_c"][0] = "40" }},
		{"over temperature limit", 2, func(p *domain.Payload) { p.Data["set_temperature_c"][7] = "61" }},
		{"absolute zero", 2, func(p *domain.Payload) { p.Data["temperature_c"][0] = "-273.15" }},
		{"non increasing temperature", 2, func(p *domain.Payload) { p.Data["temperature_c"][1] = "20" }},
		{"zero length", 2, func(p *domain.Payload) { p.Parameters["initial_length_mm"] = "0" }},
		{"fractional mode", 3, func(p *domain.Payload) { p.Data["mode_number"][0] = "1.5" }},
		{"common tension above limit", 3, func(p *domain.Payload) { p.Parameters["common_tension_kgf"] = "4" }},
		{"variable tension above limit", 3, func(p *domain.Payload) { p.Data["tension_kgf"][2] = "4" }},
		{"density wire tension above limit", 3, func(p *domain.Payload) { p.Data["density_max_kgf"][0] = "0.5" }},
		{"negative steel delay", 4, func(p *domain.Payload) { p.Data["steel_first_us"][0] = "10" }},
		{"same organic thickness", 4, func(p *domain.Payload) { p.Data["organic_thickness_2_mm"][0] = "30" }},
		{"inconsistent organic time order", 4, func(p *domain.Payload) { p.Data["organic_first_2_us"][0] = "40" }},
		{"defect after bottom", 4, func(p *domain.Payload) { p.Data["defect_echo_us"][0] = "30" }},
		{"defect at delay", 4, func(p *domain.Payload) { p.Data["defect_echo_us"][0] = "2" }},
		{"defect outside thickness", 4, func(p *domain.Payload) { p.Data["defect_thickness_mm"][0] = "19" }},
	}
	for _, test := range mutations {
		t.Run(test.name, func(t *testing.T) {
			p := clone(cases[test.index].Payload)
			test.mutate(&p)
			if _, _, err := Calculate(p); err == nil {
				t.Fatal("invalid input accepted")
			}
		})
	}
}
func TestChapter9OffsetAndTimeUnits(t *testing.T) {
	cases := chapterReferences(t)
	p := clone(cases[2].Payload)
	for i, v := range p.Data["indicator_mm"] {
		p.Data["indicator_mm"][i] = scalar(number(v).Add(n(100)))
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["alpha"] != "1.66e-5" {
		t.Fatalf("indicator offset affected slope: %s", f["alpha"])
	}
	p = clone(cases[1].Payload)
	for i, v := range p.Data["time_s"] {
		p.Data["time_s"][i] = scalar(number(v).Mul(n(60)).Add(n(1000)))
	}
	p.Parameters["mix_start_s"] = "1120"
	p.Parameters["mix_end_s"] = "1360"
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["specific_heat_j_gk"] != "1.11102" || f["correction_time_s"] != "1240" {
		t.Fatal("time shift/scale changed heat result", f)
	}
}

func TestChapter9UnequalCoolingSlopes(t *testing.T) {
	p := clone(chapterReferences(t)[1].Payload)
	// B=50-0.1t, A=44-0.2t. Trapezoid area on [2,6] is
	// 185.4, equal to integral B on [2,4] plus integral A on [4,6].
	p.Data["temperature_c"] = []domain.Scalar{"50", "49.9", "49.8", "48.05", "46.5", "44.55", "42.8", "42.6", "42.4"}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"correction_time_s": "4", "corrected_before_c": "49.6", "corrected_after_c": "43.2", "specific_heat_j_gk": "1.20552"} {
		if f[key] != want {
			t.Errorf("%s: got %s want %s", key, f[key], want)
		}
	}
}

func TestChapter9UltrasoundThicknessSwap(t *testing.T) {
	p := clone(chapterReferences(t)[4].Payload)
	p.Data["organic_thickness_1_mm"], p.Data["organic_thickness_2_mm"] = p.Data["organic_thickness_2_mm"], p.Data["organic_thickness_1_mm"]
	p.Data["organic_first_1_us"], p.Data["organic_first_2_us"] = p.Data["organic_first_2_us"], p.Data["organic_first_1_us"]
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["organic_speed_mean"] != "2000" || f["organic_delay_01"] != "2" {
		t.Fatal("paired thickness swap changed speed or delay")
	}
}

func TestChapter9StringSignedError(t *testing.T) {
	for _, sample := range []struct{ reading, want string }{{"24.5", "-2"}, {"25.5", "2"}} {
		p := clone(chapterReferences(t)[3].Payload)
		p.Data["mode_frequency_hz"][0] = domain.Scalar(sample.reading)
		f, _, err := Calculate(p)
		if err != nil {
			t.Fatal(err)
		}
		if f["mode_error_percent_01"] != sample.want {
			t.Errorf("got %s want %s", f["mode_error_percent_01"], sample.want)
		}
	}
}
