package domain

import "time"

type Evidence struct {
	ID          string
	Calibration string
	Reader      string
	Value       float64
	CapturedAt  time.Time
	Sequence    int
	Source      string
	Unit        string
	Channel     string
	Verified    bool
}

func NewEvidence(id string, calibration string, reader string, value float64, sequence int, capturedAt time.Time) Evidence {
	return Evidence{ID: id, Calibration: calibration, Reader: reader, Value: value, Sequence: sequence, CapturedAt: capturedAt, Source: "instrument", Unit: "unit", Channel: "primary", Verified: true}
}

func (evidence Evidence) IsComplete() bool {
	return evidence.ID != "" && evidence.Calibration != "" && evidence.Reader != "" && evidence.Unit != ""
}

func (evidence Evidence) IsFinite() bool {
	return evidence.Value == evidence.Value && evidence.Value < 1e12 && evidence.Value > -1e12
}

func (evidence Evidence) Label() string {
	return evidence.Reader + ":" + evidence.Channel
}
