package service

import (
	"context"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/store"
)

type EvidenceInput struct {
	Context       context.Context
	CalibrationID string
	Reader        string
	Value         float64
	Source        string
	Channel       string
}

func (manager *Manager) RecordEvidence(input EvidenceInput) (domain.Calibration, error) {
	var updated domain.Calibration
	ctx := manager.workflowContext(input.Context)
	err := manager.repository.WithWriteContext(ctx, func(repository *store.Repository) error {
		calibration, ok := repository.FindCalibration(input.CalibrationID)
		if !ok {
			return domain.ErrEvidenceRejected
		}
		evidence := domain.NewEvidence(manager.nextID("evidence"), calibration.ID, input.Reader, input.Value, calibration.EvidenceCount()+1, manager.now())
		if input.Source != "" {
			evidence.Source = input.Source
		}
		if input.Channel != "" {
			evidence.Channel = input.Channel
		}
		if err := manager.policy.ValidateEvidence(calibration, evidence); err != nil {
			return err
		}
		calibration.Evidence = append(calibration.Evidence, evidence)
		if calibration.EvidenceCount() >= manager.policy.MinimumEvidence {
			calibration.State = domain.Reviewing
		}
		calibration.UpdatedAt = manager.now()
		repository.SaveCalibration(calibration)
		repository.AppendEvent(domain.NewEvent(manager.nextID("event"), calibration.ID, domain.EvidenceRecorded, input.Reader, evidence.Label(), repository.NextSequence(calibration.ID), manager.now()))
		updated = calibration
		return nil
	})
	if err != nil {
		manager.trace.Rejected()
	} else {
		manager.trace.Evidence()
	}
	return updated, err
}
