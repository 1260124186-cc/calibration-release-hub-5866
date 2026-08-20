package service

import "calibration-release-hub/internal/domain"

type Report struct {
	CalibrationID string
	Device        string
	State         string
	Evidence      int
	Average       float64
	Deviation     float64
	Tolerance     float64
	Minimum       float64
	Maximum       float64
	Spread        float64
	Rules         []domain.RuleResult
	Ready         bool
}

func (manager *Manager) Report(id string) (Report, bool) {
	calibration, ok := manager.Get(id)
	if !ok {
		return Report{}, false
	}
	set := domain.BuildMeasurementSet(calibration)
	rules := domain.EvaluateRelease(calibration, manager.policy)
	return Report{CalibrationID: calibration.ID, Device: calibration.Device, State: string(calibration.State), Evidence: set.Count(), Average: set.Mean(), Deviation: set.MeanDeviation(), Tolerance: calibration.Tolerance, Minimum: set.Minimum(), Maximum: set.Maximum(), Spread: set.Spread(), Rules: rules, Ready: domain.AllRulesPass(rules)}, true
}

func (report Report) HasEvidence() bool {
	return report.Evidence > 0
}

func (report Report) WithinLimits() bool {
	return report.Deviation <= report.Tolerance
}

func (report Report) ReleaseLabel() string {
	if report.Ready {
		return "ready"
	}
	return "blocked"
}
