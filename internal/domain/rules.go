package domain

type RuleResult struct {
	Name    string
	Passed  bool
	Message string
	Weight  int
	Code    string
}

func EvaluateEvidenceCount(calibration Calibration, policy Policy) RuleResult {
	passed := calibration.EvidenceCount() >= policy.MinimumEvidence
	return RuleResult{Name: "evidence-count", Passed: passed, Message: "enough measurement evidence", Weight: 3, Code: "evidence-count"}
}

func EvaluateDeviation(calibration Calibration) RuleResult {
	set := BuildMeasurementSet(calibration)
	passed := set.IsWithinTolerance()
	return RuleResult{Name: "mean-deviation", Passed: passed, Message: "average reading is within tolerance", Weight: 5, Code: "mean-deviation"}
}

func EvaluateState(calibration Calibration) RuleResult {
	passed := calibration.State != Released
	return RuleResult{Name: "state-open", Passed: passed, Message: "calibration has not been released", Weight: 2, Code: "state-open"}
}

func EvaluateRelease(calibration Calibration, policy Policy) []RuleResult {
	return []RuleResult{EvaluateEvidenceCount(calibration, policy), EvaluateDeviation(calibration), EvaluateState(calibration)}
}

func AllRulesPass(results []RuleResult) bool {
	for _, result := range results {
		if !result.Passed {
			return false
		}
	}
	return true
}

func FailedRules(results []RuleResult) []RuleResult {
	failed := make([]RuleResult, 0)
	for _, result := range results {
		if !result.Passed {
			failed = append(failed, result)
		}
	}
	return failed
}

func RuleWeight(results []RuleResult) int {
	total := 0
	for _, result := range results {
		if result.Passed {
			total += result.Weight
		}
	}
	return total
}
