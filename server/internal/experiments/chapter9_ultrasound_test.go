package experiments

import (
	"phyexp/server/internal/domain"
	"testing"
)

func ultrasoundSample(t *testing.T) domain.Payload {
	t.Helper()
	for _, sample := range chapterReferences(t) {
		if sample.Payload.ExperimentID == domain.UltrasoundID {
			return sample.Payload
		}
	}
	t.Fatal("missing ultrasound fixture")
	return domain.Payload{}
}

func TestUltrasoundIndependentCalibration(t *testing.T) {
	p := ultrasoundSample(t)
	p.Data["organic_thickness_1_mm"], p.Data["organic_thickness_2_mm"] = p.Data["organic_thickness_2_mm"], p.Data["organic_thickness_1_mm"]
	p.Data["organic_first_bottom_1_us"], p.Data["organic_first_bottom_2_us"] = p.Data["organic_first_bottom_2_us"], p.Data["organic_first_bottom_1_us"]
	p.Data["aluminum_thickness_mm"] = []domain.Scalar{"30.00", "26.00"}
	p.Data["aluminum_first_bottom_us"] = []domain.Scalar{"22.00", "16.00"}
	p.Data["aluminum_bottom_interval_us"] = []domain.Scalar{"10.00", "10.00"}
	p.Data["defect_bottom_echo_us"][0] = ""
	fields, _, err := Calculate(p)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"organic_speed_mean": "2700", "organic_delay_mean": "1.5", "defect_depth_mm_01": "11.8", "aluminum_speed_sem": "400", "aluminum_delay_sem": "3"} {
		if !dec(fields[key]).Equal(dec(want)) {
			t.Fatalf("%s = %s, expected %s", key, fields[key], want)
		}
	}
	for _, key := range []string{"bottom_error_percent_01", "bottom_thickness_mm_01", "steel_speed_sem", "steel_delay_sem"} {
		if _, ok := fields[key]; ok {
			t.Fatalf("unexpected %s", key)
		}
	}
}

func TestUltrasoundPhysicalBounds(t *testing.T) {
	base := ultrasoundSample(t)
	for _, c := range []struct{ key, value string }{
		{"steel_thickness_mm", "0"}, {"steel_first_bottom_us", "9"}, {"aluminum_bottom_interval_us", "0"},
		{"organic_thickness_2_mm", "27.00"}, {"organic_first_bottom_2_us", "21.50"}, {"organic_first_bottom_2_us", "22"}, {"organic_first_bottom_2_us", "5"},
		{"defect_echo_us", "1"}, {"defect_echo_us", "11"}, {"defect_thickness_mm", "11.80"}, {"defect_bottom_echo_us", "4"},
	} {
		t.Run(c.key+c.value, func(t *testing.T) {
			p := clone(base)
			p.Data[c.key][0] = domain.Scalar(c.value)
			if _, _, err := Calculate(p); err == nil {
				t.Fatal("invalid input accepted")
			}
		})
	}
	for _, count := range []int{0, 60, 61} {
		p := clone(base)
		for k, rows := range p.Data {
			values := make([]domain.Scalar, count)
			for i := range values {
				values[i] = rows[0]
			}
			p.Data[k] = values
		}
		_, _, err := Calculate(p)
		if (count == 60) != (err == nil) {
			t.Errorf("count %d: %v", count, err)
		}
	}
}

func TestRetiredUltrasoundIDs(t *testing.T) {
	p := ultrasoundSample(t)
	for _, id := range []string{"solid-ultrasound", "solid-ultrasound-advanced"} {
		p.ExperimentID = id
		if _, _, err := Calculate(p); err == nil {
			t.Errorf("retired ID accepted: %s", id)
		}
	}
}
