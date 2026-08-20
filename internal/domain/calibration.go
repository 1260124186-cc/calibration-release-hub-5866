package domain

import "time"

type CalibrationState string

const (
	Collecting CalibrationState = "collecting"
	Reviewing  CalibrationState = "reviewing"
	Released   CalibrationState = "released"
)

type Calibration struct {
	ID        string
	Device    string
	Reference float64
	Tolerance float64
	State     CalibrationState
	CreatedAt time.Time
	UpdatedAt time.Time
	Evidence  []Evidence
	Decision  *ReleaseDecision
}

func NewCalibration(id string, device string, reference float64, tolerance float64, createdAt time.Time) Calibration {
	return Calibration{ID: id, Device: device, Reference: reference, Tolerance: tolerance, State: Collecting, CreatedAt: createdAt, UpdatedAt: createdAt, Evidence: []Evidence{}}
}

func (calibration Calibration) EvidenceCount() int {
	return len(calibration.Evidence)
}

func (calibration Calibration) DecisionReviewer() string {
	if calibration.Decision == nil {
		return ""
	}
	return calibration.Decision.Reviewer
}

func (calibration Calibration) AverageReading() float64 {
	if len(calibration.Evidence) == 0 {
		return 0
	}
	total := 0.0
	for _, evidence := range calibration.Evidence {
		total += evidence.Value
	}
	return total / float64(len(calibration.Evidence))
}

func (calibration Calibration) Copy() Calibration {
	copy := calibration
	copy.Evidence = append([]Evidence(nil), calibration.Evidence...)
	if calibration.Decision != nil {
		decision := *calibration.Decision
		copy.Decision = &decision
	}
	return copy
}
