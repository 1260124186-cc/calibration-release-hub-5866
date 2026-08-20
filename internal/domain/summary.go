package domain

type Summary struct {
	CalibrationID string
	Device        string
	State         CalibrationState
	EvidenceCount int
	Average       float64
	Reference     float64
	Tolerance     float64
	Deviation     float64
	Published     bool
}

func BuildSummary(calibration Calibration) Summary {
	average := calibration.AverageReading()
	deviation := average - calibration.Reference
	return Summary{CalibrationID: calibration.ID, Device: calibration.Device, State: calibration.State, EvidenceCount: calibration.EvidenceCount(), Average: average, Reference: calibration.Reference, Tolerance: calibration.Tolerance, Deviation: deviation, Published: calibration.Decision != nil && calibration.Decision.IsPublished()}
}

func (summary Summary) DecisionState() string {
	if summary.Published {
		return "released"
	}
	return string(summary.State)
}

func (summary Summary) WithinTolerance() bool {
	if summary.Deviation < 0 {
		return -summary.Deviation <= summary.Tolerance
	}
	return summary.Deviation <= summary.Tolerance
}

func (summary Summary) ReadyForReview(minimum int) bool {
	return summary.EvidenceCount >= minimum && summary.WithinTolerance()
}
