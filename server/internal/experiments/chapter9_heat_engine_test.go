package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9EngineBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Data["scan_hot_c"][0] = "20" },
		func(p *domain.Payload) { p.Data["load_torque_raw"][0] = "-1" },
		func(p *domain.Payload) { p.Data["load_heater_a"][0] = "0" },
		func(p *domain.Payload) { p.Parameters["torque_unit"] = "3" },
	} {
		p := chapterPayload(t, "air-heat-engine")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid air-engine input")
		}
	}
}
func TestChapter9EngineTorqueUnits(t *testing.T) {
	p := chapterPayload(t, "air-heat-engine")
	base, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	p.Parameters["torque_unit"] = "1"
	for i, v := range p.Data["load_torque_raw"] {
		p.Data["load_torque_raw"][i] = domain.Scalar(dec(string(v)).Shift(-3).String())
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["engine_load_output_w_01"] != base["engine_load_output_w_01"] {
		t.Fatal("Nm/mNm conversion changed physical power")
	}
	p.Data["load_heater_a"][0] = ".001"
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if !dec(f["engine_load_electric_efficiency_pct_01"]).GreaterThan(n(100)) {
		t.Fatal("invalid efficiency silently clamped")
	}
}
