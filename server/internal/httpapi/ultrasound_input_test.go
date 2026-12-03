package httpapi

import (
	"encoding/json"
	"phyexp/server/internal/domain"
	"testing"
)

func TestUltrasoundAttachmentsAndAbsentOptionalGroup(t *testing.T) {
	catalog, err := readCatalog()
	if err != nil {
		t.Fatal(err)
	}
	samples := webSamples(t)
	for _, entry := range catalog {
		flat := flatReadings(samples[entry.ID])
		switch entry.ID {
		case domain.UltrasoundID:
			flat["defect_bottom_echo_us"] = []any{nil}
			flat["ultrasoundRecords"] = map[string]any{"settings": map[string]any{"steel": map[string]string{"software": "MATLAB", "comparisonLevelV": "0.10", "pickMethod": "F"}}, "echoes": []any{map[string]any{"group": "defect", "row": 1, "kind": "defect", "attachment": 1, "amplitudeV": "0.800"}}}
			raw, _ := json.Marshal(flat)
			p, err := entry.flatPayload(raw, nil)
			if err != nil {
				t.Fatal(err)
			}
			if p.UltrasoundRecords.Echoes[0].AmplitudeV != "0.800" || p.Data["defect_bottom_echo_us"][0] != "" {
				t.Fatal("raw readings or records lost")
			}
			if err := validateReport(p, 0); err == nil {
				t.Fatal("unattached waveform accepted")
			}
			if err := validateReport(p, 1); err != nil {
				t.Fatal(err)
			}
			p.UltrasoundRecords.Echoes[0].Kind = "bottom"
			if err := validateReport(p, 1); err == nil {
				t.Fatal("unrecognized echo accepted")
			}
		case "surface-tension":
			for _, field := range entry.Measurements {
				if field.MinCount == 0 {
					delete(flat, field.ID)
					break
				}
			}
			raw, _ := json.Marshal(flat)
			if _, err := entry.flatPayload(raw, nil); err == nil {
				t.Fatal("missing zero-row column accepted")
			}
		}
	}
}
