package domain

import (
	"testing"
	"time"
)

func TestCalibrationReport(t *testing.T) {
	calibration := NewCalibration("report", "device", 10, 1, time.Now())
	calibration.Evidence = append(calibration.Evidence, NewEvidence("a", "report", "reader", 10, 1, time.Now()), NewEvidence("b", "report", "reader", 10, 2, time.Now()))
	report := NewReport(calibration, DefaultPolicy(), time.Now())
	if !report.Generated() || report.MeasurementCount() != 2 || report.DecisionState() != "needs-review" {
		t.Fatal("unexpected report state")
	}
}
