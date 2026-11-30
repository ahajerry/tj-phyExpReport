package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9DensityBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["large_gauge_mpa"][0] = "-.2" },
		func(p *domain.Payload) { p.Data["small_gauge_mpa"][5] = "-.001" },
		func(p *domain.Payload) { p.Data["large_wall_mm"][0] = "200" },
		func(p *domain.Payload) { p.Data["hydro_water_mv"][0] = "200" },
		func(p *domain.Payload) { p.Data["hydro_material"][1] = "2" },
		func(p *domain.Payload) { p.Parameters["relative_humidity_pct"] = "101" },
	} {
		p := chapterPayload(t, "mass-density")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid density input")
		}
	}
}
func TestChapter9DensityCommonScale(t *testing.T) {
	p := chapterPayload(t, "mass-density")
	base, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"cal_voltage_mv", "regular_air_mv", "hydro_air_mv", "hydro_water_mv", "hydro_liquid_mv"} {
		for i, v := range p.Data[key] {
			p.Data[key][i] = domain.Scalar(dec(string(v)).Mul(n(2)).String())
		}
	}
	for _, key := range []string{"air_zero_mv", "water_zero_mv", "liquid_zero_mv", "voltage_delta_mv"} {
		p.Parameters[key] = domain.Scalar(dec(string(p.Parameters[key])).Mul(n(2)).String())
	}
	for _, key := range []string{"large_total_g", "small_total_g"} {
		for i, v := range p.Data[key] {
			p.Data[key][i] = domain.Scalar(dec(string(v)).Add(n(50)).String())
		}
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"density_large_air_kg_m3", "density_regular_rho_kg_m3_01", "density_hydro_solid_kg_m3_01", "density_hydro_solid_u_kg_m3_01", "density_liquid_mean_kg_m3"} {
		if f[key] != base[key] {
			t.Fatal("common scale/zero changed physical density", key)
		}
	}
}
