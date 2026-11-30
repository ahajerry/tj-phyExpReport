package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9FuelBoundaries(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*domain.Payload)
	}{
		{"wrong electro current unit", func(p *domain.Payload) { p.Data["electro_current_a"][0] = "100" }},
		{"electro voltage", func(p *domain.Payload) { p.Data["electro_voltage_v"][0] = "7" }},
		{"reversed gas scale", func(p *domain.Payload) { p.Data["electro_final_ml"][0] = "0" }},
		{"invalid dry pressure", func(p *domain.Payload) { p.Parameters["gas_vapor_kpa"] = "200" }},
		{"load over one watt", func(p *domain.Payload) { p.Data["solar_voltage_v"][0] = "20" }},
		{"zero short current", func(p *domain.Payload) { p.Parameters["solar_isc_ma"] = "0" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := chapterPayload(t, "fuel-cell")
			c.mutate(&p)
			if _, _, e := Calculate(p); e == nil {
				t.Fatal("accepted invalid fuel input")
			}
		})
	}
}
func TestChapter9FuelPhysicalBranches(t *testing.T) {
	p := chapterPayload(t, "fuel-cell")
	base, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	// Doubling absolute dry pressure halves theoretical gas volume, but does
	// not change measured current, electrical power or the solar fill factor.
	p.Parameters["ambient_pressure_kpa"] = "202.65"
	f, _, e := Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if dec(f["fuel_h2_theory_ml_01"]).Sub(dec(base["fuel_h2_theory_ml_01"]).Div(n(2))).Abs().GreaterThan(dec(".00001")) {
		t.Fatal("gas pressure correction")
	}
	if f["fuel_solar_ff"] != base["fuel_solar_ff"] {
		t.Fatal("pressure changed electrical output")
	}
	p.Data["fuel_current_ma"][4] = "350"
	f, _, e = Calculate(p)
	if e != nil {
		t.Fatal(e)
	}
	if f["fuel_supply_state_05"] != "供气恒流模型不适用" {
		t.Fatal("transient current treated as steady supply")
	}
	if _, ok := f["fuel_at_max_efficiency_pct"]; ok {
		t.Fatal("invalid steady efficiency filled")
	}
	fixed := chapterPayload(t, "fuel-cell")
	for _, c := range chapterReferences(t) {
		if c.Name == "fuel-cell-fixed-charge" {
			fixed = clone(c.Payload)
		}
	}
	f, _, e = Calculate(fixed)
	if e != nil {
		t.Fatal(e)
	}
	if f["fuel_faraday_fit"] != "0" {
		t.Fatal("identical charge produced meaningless regression")
	}
}
