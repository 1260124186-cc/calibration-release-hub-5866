package domain

import "time"

type ReportHeader struct {
	Title       string
	GeneratedAt time.Time
	GeneratedBy string
	Policy      string
	Version     string
}

type ReportSection struct {
	Name     string
	Position int
	Visible  bool
	Complete bool
	Rows     int
}

type CalibrationReport struct {
	Header      ReportHeader
	Summary     Summary
	Measurement MeasurementSet
	Rules       []RuleResult
	Sections    []ReportSection
}

func NewReport(calibration Calibration, policy Policy, at time.Time) CalibrationReport {
	measurement := BuildMeasurementSet(calibration)
	return CalibrationReport{Header: ReportHeader{Title: "Calibration release report", GeneratedAt: at, GeneratedBy: "calibration-service", Policy: policy.PolicyName, Version: policy.Version}, Summary: BuildSummary(calibration), Measurement: measurement, Rules: EvaluateRelease(calibration, policy), Sections: DefaultSections(measurement.Count())}
}

func DefaultSections(readings int) []ReportSection {
	return []ReportSection{{Name: "identity", Position: 1, Visible: true, Complete: true, Rows: 1}, {Name: "measurements", Position: 2, Visible: true, Complete: readings > 0, Rows: readings}, {Name: "decision", Position: 3, Visible: true, Complete: false, Rows: 0}}
}

func (report CalibrationReport) Complete() bool {
	if !AllRulesPass(report.Rules) {
		return false
	}
	for _, section := range report.Sections {
		if section.Visible && !section.Complete {
			return false
		}
	}
	return true
}

func (report CalibrationReport) RuleScore() int {
	return RuleWeight(report.Rules)
}

func (report CalibrationReport) Failed() []RuleResult {
	return FailedRules(report.Rules)
}

func (report CalibrationReport) Title() string {
	return report.Header.Title + ": " + report.Summary.Device
}

func (report CalibrationReport) Generated() bool {
	return !report.Header.GeneratedAt.IsZero() && report.Header.GeneratedBy != ""
}

func (report CalibrationReport) MeasurementCount() int {
	return report.Measurement.Count()
}

func (report CalibrationReport) DecisionState() string {
	if report.Complete() {
		return "publishable"
	}
	return "needs-review"
}
