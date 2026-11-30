package render

import (
	"encoding/json"
	"fmt"
	"os"
	"phyexp/server/internal/domain"
	"phyexp/server/internal/experiments"
	"testing"
)

func TestPNDynamicPlots(t *testing.T) {
	b, err := os.ReadFile("../../testdata/chapter9-reference.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name    string
		Payload domain.Payload
	}
	if err = json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if c.Payload.ExperimentID != "pn-junction" {
			continue
		}
		f, p, err := experiments.Calculate(c.Payload)
		if err != nil {
			t.Fatal(err)
		}
		b, err := DataJSON(f, p, nil)
		if err != nil {
			t.Fatal(err)
		}
		var data templateData
		if err = json.Unmarshal(b, &data); err != nil {
			t.Fatal(err)
		}
		for i := range p.Data["led_temperature_c"] {
			if len(data.Plots[fmt.Sprintf("pn_led_iv_%02d_points", i+1)]) != 9 {
				t.Fatal("missing calibration IV curve")
			}
		}
		if len(data.Plots["pn_led_quadratic_curve"]) != 101 || len(data.Plots["pn_light_exp_curve"]) != 101 {
			t.Fatal("missing model curve")
		}
		if len(p.Data["led15_mv"]) > 0 && len(data.Plots["pn_led15_points"]) != len(p.Data["led15_mv"]) {
			t.Fatal("optional curve missing")
		}
	}
}
