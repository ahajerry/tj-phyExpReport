package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9DynamicsBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["newton_use"][2] = "0" },
		func(p *domain.Payload) { p.Data["newton_cart_kg"][2] = ".26" },
		func(p *domain.Payload) { p.Data["collision_phase"][4] = "1" },
		func(p *domain.Payload) { p.Data["osc_periods"][0] = "1.5" },
		func(p *domain.Payload) { p.Data["static_layout"][0] = "5" },
	} {
		p := chapterPayload(t, "smart-cart-dynamics")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid smart-cart input")
		}
	}
}
func TestChapter9DynamicsCoordinateOrigin(t *testing.T) {
	p := chapterPayload(t, "smart-cart-dynamics")
	for i, v := range p.Data["newton_position_m"] {
		p.Data["newton_position_m"][i] = domain.Scalar(dec(string(v)).Add(n(100)).String())
	}
	for i, v := range p.Data["newton_time_s"] {
		p.Data["newton_time_s"][i] = domain.Scalar(dec(string(v)).Add(n(10)).String())
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if dec(f["cart_force_acceleration_slope"]).Sub(dec(".25")).Abs().GreaterThan(dec(".0001")) {
		t.Fatal("coordinate/time origin changed inferred mass")
	}
	if _, ok := f["cart_collision_energy_change_pct_07"]; ok {
		t.Fatal("zero initial recoil energy got fabricated percent")
	}
}
