package store

import "calibration-release-hub/internal/domain"

func (repository *Repository) SaveCalibration(calibration domain.Calibration) {
	repository.calibrations[calibration.ID] = calibration.Copy()
	repository.version++
}

func (repository *Repository) FindCalibration(id string) (domain.Calibration, bool) {
	calibration, ok := repository.calibrations[id]
	if !ok {
		return domain.Calibration{}, false
	}
	return calibration.Copy(), true
}

func (repository *Repository) HasReleaseDecision(id string) bool {
	calibration, ok := repository.calibrations[id]
	return ok && calibration.Decision != nil && calibration.Decision.IsPublished()
}

func (repository *Repository) ListCalibrations() []domain.Calibration {
	items := make([]domain.Calibration, 0, len(repository.calibrations))
	for _, calibration := range repository.calibrations {
		items = append(items, calibration.Copy())
	}
	return items
}

func (repository *Repository) CalibrationCount() int {
	return len(repository.calibrations)
}
