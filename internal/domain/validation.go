package domain

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

var ErrCalibrationExists = errors.New("calibration already exists")

type ValidationIssue struct {
	Field    string
	Code     string
	Message  string
	Severity string
}

func (issue ValidationIssue) Error() string {
	return fmt.Sprintf("%s: %s", issue.Field, issue.Message)
}

func ValidateDeviceName(device string) []ValidationIssue {
	issues := make([]ValidationIssue, 0)
	trimmed := strings.TrimSpace(device)
	if trimmed == "" {
		issues = append(issues, ValidationIssue{Field: "device", Code: "required", Message: "device identifier is required", Severity: "error"})
	}
	if len(trimmed) > 96 {
		issues = append(issues, ValidationIssue{Field: "device", Code: "too_long", Message: "device identifier is too long", Severity: "error"})
	}
	if strings.ContainsAny(trimmed, "\\n\\r\\t") {
		issues = append(issues, ValidationIssue{Field: "device", Code: "control_character", Message: "device identifier contains control characters", Severity: "error"})
	}
	return issues
}

func ValidateReference(reference float64) []ValidationIssue {
	issues := make([]ValidationIssue, 0)
	if math.IsNaN(reference) || math.IsInf(reference, 0) {
		issues = append(issues, ValidationIssue{Field: "reference", Code: "not_finite", Message: "reference must be finite", Severity: "error"})
	}
	if reference < -1e9 || reference > 1e9 {
		issues = append(issues, ValidationIssue{Field: "reference", Code: "out_of_range", Message: "reference is outside supported range", Severity: "error"})
	}
	return issues
}

func ValidateTolerance(tolerance float64) []ValidationIssue {
	issues := make([]ValidationIssue, 0)
	if math.IsNaN(tolerance) || math.IsInf(tolerance, 0) || tolerance <= 0 {
		issues = append(issues, ValidationIssue{Field: "tolerance", Code: "invalid", Message: "tolerance must be positive and finite", Severity: "error"})
	}
	if tolerance > 1e8 {
		issues = append(issues, ValidationIssue{Field: "tolerance", Code: "too_wide", Message: "tolerance is too wide", Severity: "warning"})
	}
	return issues
}

func ValidateActor(actor string) []ValidationIssue {
	issues := make([]ValidationIssue, 0)
	if strings.TrimSpace(actor) == "" {
		issues = append(issues, ValidationIssue{Field: "actor", Code: "required", Message: "actor is required", Severity: "error"})
	}
	return issues
}

func MergeIssues(groups ...[]ValidationIssue) []ValidationIssue {
	merged := make([]ValidationIssue, 0)
	for _, group := range groups {
		merged = append(merged, group...)
	}
	return merged
}

func HasErrors(issues []ValidationIssue) bool {
	for _, issue := range issues {
		if issue.Severity == "error" {
			return true
		}
	}
	return false
}

func IssueCodes(issues []ValidationIssue) []string {
	codes := make([]string, 0, len(issues))
	for _, issue := range issues {
		codes = append(codes, issue.Code)
	}
	return codes
}

func ValidateCalibrationInput(device string, reference float64, tolerance float64, actor string) []ValidationIssue {
	return MergeIssues(ValidateDeviceName(device), ValidateReference(reference), ValidateTolerance(tolerance), ValidateActor(actor))
}
