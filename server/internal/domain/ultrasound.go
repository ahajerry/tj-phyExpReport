package domain

import (
	"bytes"
	"encoding/json"
)

const UltrasoundID = "solid-ultrasound-defects"

type UltrasoundSettings struct {
	Software         string `json:"software,omitempty"`
	ComparisonLevelV Scalar `json:"comparisonLevelV,omitempty"`
	PickMethod       string `json:"pickMethod,omitempty"`
	TimeGateUs       Scalar `json:"timeGateUs,omitempty"`
	AmplitudeGateUs  Scalar `json:"amplitudeGateUs,omitempty"`
	Note             string `json:"note,omitempty"`
}

type UltrasoundEcho struct {
	Group      string `json:"group"`
	Row        int    `json:"row"`
	Kind       string `json:"kind"`
	AmplitudeV Scalar `json:"amplitudeV,omitempty"`
	Attachment *int   `json:"attachment,omitempty"`
	Note       string `json:"note,omitempty"`
}

type UltrasoundRecords struct {
	Settings map[string]UltrasoundSettings `json:"settings,omitempty"`
	Echoes   []UltrasoundEcho              `json:"echoes,omitempty"`
}

func (r *UltrasoundRecords) UnmarshalJSON(data []byte) error {
	type plain UltrasoundRecords
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode((*plain)(r))
}
