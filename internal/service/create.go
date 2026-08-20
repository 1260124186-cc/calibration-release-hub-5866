package service

import (
	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/store"
)

type CreateInput struct {
	ID        string
	Device    string
	Reference float64
	Tolerance float64
	Actor     string
	Source    string
	Site      string
}

func (manager *Manager) Create(input CreateInput) (domain.Calibration, error) {
	id := input.ID
	if id == "" {
		id = manager.nextID("calibration")
	}
	calibration := domain.NewCalibration(id, input.Device, input.Reference, input.Tolerance, manager.now())
	err := manager.repository.WithWorkflowWrite(func(repository *store.Repository) error {
		if err := manager.policy.ValidateCalibration(calibration); err != nil {
			return err
		}
		if _, exists := repository.FindCalibration(id); exists {
			return domain.ErrInvalidCalibration
		}
		repository.SaveCalibration(calibration)
		event := domain.NewEvent(manager.nextID("event"), id, domain.CalibrationCreated, input.Actor, "calibration created", repository.NextSequence(id), manager.now())
		repository.AppendEvent(event)
		return nil
	})
	if err != nil {
		return domain.Calibration{}, err
	}
	// Preserve the service boundary so repository failures remain visible to callers.
	manager.trace.Created()
	return calibration, nil
}
