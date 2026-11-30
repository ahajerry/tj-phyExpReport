package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func TestChapter9HolographyBoundaries(t *testing.T) {
	for _, mutate := range []func(*domain.Payload){
		func(p *domain.Payload) { p.Parameters["object_last_z_cm"] = "0" },
		func(p *domain.Payload) { p.Parameters["median_window"] = "4" },
		func(p *domain.Payload) { p.Parameters["wiener_setting"] = "101" },
		func(p *domain.Payload) { p.Parameters["crop_columns"] = "1200.1" },
		func(p *domain.Payload) { p.Data["object_refractive_index"][0] = "0" },
		func(p *domain.Payload) {
			p.Data["fringe_span_pixels"] = []domain.Scalar{"30"}
			p.Data["fringe_period_count"] = []domain.Scalar{"0"}
		},
	} {
		p := chapterPayload(t, "digital-holography")
		mutate(&p)
		if _, _, err := Calculate(p); err == nil {
			t.Fatal("accepted invalid holography input")
		}
	}
}
func TestChapter9HolographyGeometry(t *testing.T) {
	p := chapterPayload(t, "digital-holography")
	base, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"object_last_x_cm", "object_last_z_cm", "reference_last_x_cm", "reference_last_z_cm"} {
		p.Parameters[key] = domain.Scalar(dec(string(p.Parameters[key])).Mul(n(2)).String())
	}
	f, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["holo_beam_angle_deg"] != base["holo_beam_angle_deg"] || f["holo_fringe_period_um"] != base["holo_fringe_period_um"] {
		t.Fatal("uniform geometry scale changed directions")
	}
	p.Data["object_refractive_index"][0] = "1.5"
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["holo_optical_difference_cm"] != "11" || f["holo_object_length_cm"] != "90" {
		t.Fatal("geometric and optical length mixed")
	}
	p.Parameters["reference_last_x_cm"] = p.Parameters["object_last_x_cm"]
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f["holo_fringe_period_um"]; ok {
		t.Fatal("zero carrier given finite period")
	}
	p.Parameters["object_last_x_cm"] = "5"
	p.Parameters["reference_last_x_cm"] = "-5"
	f, _, err = Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	if f["holo_sampling_state"] != "横向载频超过奈奎斯特，存在混叠风险" {
		t.Fatal("aliased carrier not detected")
	}
}
