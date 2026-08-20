package domain

import "time"

type ReleaseDecision struct {
	Reviewer   string
	Average    float64
	Deviation  float64
	Confidence string
	ReleasedAt time.Time
	Evidence   int
	Summary    string
	Revision   int
	PolicyID   string
	Approved   bool
}

func NewDecision(reviewer string, average float64, deviation float64, evidence int, releasedAt time.Time) ReleaseDecision {
	return ReleaseDecision{Reviewer: reviewer, Average: average, Deviation: deviation, Confidence: ConfidenceFor(evidence, deviation), ReleasedAt: releasedAt, Evidence: evidence, Summary: "calibration conclusion released", Revision: 1, PolicyID: "baseline-policy", Approved: true}
}

func ConfidenceFor(evidence int, deviation float64) string {
	if evidence >= 4 && deviation == 0 {
		return "high"
	}
	if evidence >= 2 {
		return "standard"
	}
	return "insufficient"
}

func (decision ReleaseDecision) IsPublished() bool {
	return decision.Approved && decision.Reviewer != "" && decision.Confidence != "insufficient"
}

func (decision ReleaseDecision) DisplayState() string {
	if decision.IsPublished() {
		return "released"
	}
	return "reviewing"
}

func (decision ReleaseDecision) DecisionLabel() string {
	if decision.IsPublished() {
		return "approved by " + decision.Reviewer
	}
	return "pending review"
}

func (decision ReleaseDecision) HasValidReviewer() bool {
	return decision.Reviewer != ""
}
