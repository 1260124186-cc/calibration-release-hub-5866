package service

import "calibration-release-hub/internal/domain"

func ValidateCreateInput(input CreateInput) []domain.ValidationIssue {
	return domain.ValidateCalibrationInput(input.Device, input.Reference, input.Tolerance, input.Actor)
}

func ValidateEvidenceInput(input EvidenceInput) []domain.ValidationIssue {
	issues := domain.ValidateActor(input.Reader)
	if input.CalibrationID == "" {
		issues = append(issues, domain.ValidationIssue{Field: "calibration_id", Code: "required", Message: "calibration id is required", Severity: "error"})
	}
	return issues
}

func ValidateReleaseInput(input ReleaseInput) []domain.ValidationIssue {
	issues := domain.ValidateActor(input.Reviewer)
	if input.CalibrationID == "" {
		issues = append(issues, domain.ValidationIssue{Field: "calibration_id", Code: "required", Message: "calibration id is required", Severity: "error"})
	}
	return issues
}

func (manager *Manager) CreateValidated(input CreateInput) (domain.Calibration, []domain.ValidationIssue, error) {
	issues := ValidateCreateInput(input)
	if domain.HasErrors(issues) {
		return domain.Calibration{}, issues, domain.ErrInvalidCalibration
	}
	calibration, err := manager.Create(input)
	return calibration, issues, err
}

func (manager *Manager) RecordValidated(input EvidenceInput) (domain.Calibration, []domain.ValidationIssue, error) {
	issues := ValidateEvidenceInput(input)
	if domain.HasErrors(issues) {
		return domain.Calibration{}, issues, domain.ErrEvidenceRejected
	}
	calibration, err := manager.RecordEvidence(input)
	return calibration, issues, err
}

func (manager *Manager) ReleaseValidated(input ReleaseInput) (domain.Calibration, []domain.ValidationIssue, error) {
	issues := ValidateReleaseInput(input)
	if domain.HasErrors(issues) {
		return domain.Calibration{}, issues, domain.ErrReleaseRejected
	}
	calibration, err := manager.Release(input)
	return calibration, issues, err
}
