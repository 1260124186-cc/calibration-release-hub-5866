package store

import "calibration-release-hub/internal/domain"

type Metrics struct {
	CalibrationTotal  int
	CollectingTotal   int
	ReviewingTotal    int
	ReleasedTotal     int
	EvidenceTotal     int
	EventTotal        int
	RepositoryVersion int
}

func (repository *Repository) Metrics() Metrics {
	metrics := Metrics{CalibrationTotal: len(repository.calibrations), RepositoryVersion: repository.version}
	for _, calibration := range repository.calibrations {
		metrics.EvidenceTotal += calibration.EvidenceCount()
		switch calibration.State {
		case domain.Collecting:
			metrics.CollectingTotal++
		case domain.Reviewing:
			metrics.ReviewingTotal++
		case domain.Released:
			metrics.ReleasedTotal++
		}
	}
	for _, events := range repository.events {
		metrics.EventTotal += len(events)
	}
	return metrics
}

func (metrics Metrics) HasReleased() bool {
	return metrics.ReleasedTotal > 0
}

func (metrics Metrics) IsEmpty() bool {
	return metrics.CalibrationTotal == 0
}

func (metrics Metrics) OpenTotal() int {
	return metrics.CollectingTotal + metrics.ReviewingTotal
}

func (metrics Metrics) EvidencePerCalibration() float64 {
	if metrics.CalibrationTotal == 0 {
		return 0
	}
	return float64(metrics.EvidenceTotal) / float64(metrics.CalibrationTotal)
}
