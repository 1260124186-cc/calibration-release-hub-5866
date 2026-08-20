package service

import (
	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/store"
)

func (manager *Manager) Get(id string) (domain.Calibration, bool) {
	var calibration domain.Calibration
	var exists bool
	manager.repository.WithRead(func(repository *store.Repository) {
		calibration, exists = repository.FindCalibration(id)
	})
	return calibration, exists
}

func (manager *Manager) Summary(id string) (domain.Summary, bool) {
	calibration, exists := manager.Get(id)
	if !exists {
		return domain.Summary{}, false
	}
	return domain.BuildSummary(calibration), true
}

func (manager *Manager) Snapshot() store.Snapshot {
	var snapshot store.Snapshot
	manager.repository.WithRead(func(repository *store.Repository) {
		snapshot = repository.Snapshot()
	})
	return snapshot
}
