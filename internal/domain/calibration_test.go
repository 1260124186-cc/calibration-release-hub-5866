package domain

import (
	"testing"
	"time"
)

func TestCalibrationSummaryAndRules(t *testing.T) {
	calibration := NewCalibration("c-1", "device", 10, 1, time.Now())
	calibration.Evidence = append(calibration.Evidence, NewEvidence("e-1", "c-1", "a", 10, 1, time.Now()), NewEvidence("e-2", "c-1", "b", 10.5, 2, time.Now()))
	if !BuildSummary(calibration).ReadyForReview(2) {
		t.Fatal("expected calibration to be ready")
	}
	if !AllRulesPass(EvaluateRelease(calibration, DefaultPolicy())) {
		t.Fatal("expected release rules to pass")
	}
}

func TestValidationRejectsMissingActor(t *testing.T) {
	if !HasErrors(ValidateActor("")) {
		t.Fatal("expected actor validation error")
	}
}
