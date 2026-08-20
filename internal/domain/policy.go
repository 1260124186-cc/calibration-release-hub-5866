package domain

import (
	"context"
	"errors"
	"math"

	"calibration-release-hub/internal/catalog"
)

var ErrInvalidCalibration = errors.New("invalid calibration")
var ErrEvidenceRejected = errors.New("evidence rejected")
var ErrReleaseRejected = errors.New("release rejected")

func ValidateWorkflowContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

type Policy struct {
	MinimumEvidence int
	MaximumDevice   int
	MaximumReader   int
	PolicyName      string
	AllowZero       bool
	RequireVerified bool
	Version         string
	ReviewWindow    int
}

func DefaultPolicy() Policy {
	return Policy{MinimumEvidence: 2, MaximumDevice: 96, MaximumReader: 96, PolicyName: "laboratory-calibration", AllowZero: true, RequireVerified: true, Version: "v1", ReviewWindow: 12}
}

func (policy Policy) ValidateCalibration(calibration Calibration) error {
	if calibration.ID == "" || calibration.Device == "" || len(calibration.Device) > policy.MaximumDevice {
		return ErrInvalidCalibration
	}
	if calibration.Tolerance <= 0 || math.IsNaN(calibration.Reference) || math.IsInf(calibration.Reference, 0) {
		return ErrInvalidCalibration
	}
	if profile, ok := catalog.Find(calibration.Device); ok && !profile.Contains(calibration.Reference) {
		return ErrInvalidCalibration
	}
	return nil
}

func (policy Policy) ValidateEvidence(calibration Calibration, evidence Evidence) error {
	if calibration.State == Released || !evidence.IsComplete() || !evidence.IsFinite() || len(evidence.Reader) > policy.MaximumReader {
		return ErrEvidenceRejected
	}
	if policy.RequireVerified && !evidence.Verified {
		return ErrEvidenceRejected
	}
	return nil
}

func (policy Policy) ValidateRelease(calibration Calibration) error {
	if calibration.State == Released || len(calibration.Evidence) < policy.MinimumEvidence {
		return ErrReleaseRejected
	}
	if math.Abs(calibration.AverageReading()-calibration.Reference) > calibration.Tolerance {
		return ErrReleaseRejected
	}
	return nil
}
