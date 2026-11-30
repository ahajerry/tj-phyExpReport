package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9TelescopeBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["image_c_cm"][0] = "49" },
		func(p *domain.Payload) {
			p.Parameters["observation_month"] = "2"
			p.Parameters["observation_day"] = "30"
		},
		func(p *domain.Payload) { p.Data["spot_group_r_mm"][0] = "101" },
		func(p *domain.Payload) { p.Data["spot_largest_area_mm2"][0] = "2" },
	} {
		p := chapterPayload(t, "telescope-sunspots")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid telescope input")
		}
	}
}
func TestChapter9TelescopeLimb(t *testing.T) {
	p := chapterPayload(t, "telescope-sunspots")
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f["scope_group_hemisphere_03"]; ok {
		t.Fatal("limb assigned finite corrected area")
	}
	if f["scope_relative_number"] != "36" {
		t.Fatal("limb group dropped from Wolf count")
	}
}
