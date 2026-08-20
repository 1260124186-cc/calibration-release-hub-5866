package service

import (
	"sort"

	"calibration-release-hub/internal/domain"
)

type BatchResult struct {
	Requested int
	Accepted  int
	Rejected  int
	Items     []domain.Calibration
	Errors    []error
}

func (manager *Manager) RecordBatch(inputs []EvidenceInput) BatchResult {
	result := BatchResult{Requested: len(inputs), Items: make([]domain.Calibration, 0, len(inputs)), Errors: make([]error, 0)}
	for _, input := range inputs {
		calibration, err := manager.RecordEvidence(input)
		if err != nil {
			result.Rejected++
			result.Errors = append(result.Errors, err)
			continue
		}
		result.Accepted++
		result.Items = append(result.Items, calibration)
	}
	return result
}

func (manager *Manager) SortByEvidence(items []domain.Calibration) []domain.Calibration {
	sorted := append([]domain.Calibration(nil), items...)
	sort.SliceStable(sorted, func(left int, right int) bool {
		return sorted[left].EvidenceCount() > sorted[right].EvidenceCount()
	})
	return sorted
}

func (manager *Manager) ReadyReports(ids []string) []Report {
	reports := make([]Report, 0, len(ids))
	for _, id := range ids {
		if report, ok := manager.Report(id); ok && report.Ready {
			reports = append(reports, report)
		}
	}
	return reports
}

func (result BatchResult) Successful() bool {
	return result.Rejected == 0
}

func (result BatchResult) CompletionRatio() float64 {
	if result.Requested == 0 {
		return 1
	}
	return float64(result.Accepted) / float64(result.Requested)
}
