package store

import "calibration-release-hub/internal/domain"

type Snapshot struct {
	Version      int
	Calibrations []domain.Calibration
	EventTotal   int
	OpenTotal    int
	Released     int
}

func (repository *Repository) Snapshot() Snapshot {
	snapshot := Snapshot{Version: repository.version, Calibrations: repository.ListCalibrations()}
	for _, calibration := range snapshot.Calibrations {
		snapshot.EventTotal += repository.EventCount(calibration.ID)
		if calibration.State == domain.Released {
			snapshot.Released++
		} else {
			snapshot.OpenTotal++
		}
	}
	return snapshot
}

func (snapshot Snapshot) HasCalibration(id string) bool {
	for _, calibration := range snapshot.Calibrations {
		if calibration.ID == id {
			return true
		}
	}
	return false
}
