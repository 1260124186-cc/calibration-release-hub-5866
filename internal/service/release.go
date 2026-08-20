package service

import (
	"context"
	"math"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/store"
)

type ReleaseInput struct {
	CalibrationID string
	Reviewer      string
	Reason        string
	Channel       string
	Context       context.Context
}

func (manager *Manager) Release(input ReleaseInput) (domain.Calibration, error) {
	var released domain.Calibration
	err := manager.repository.WithWrite(func(repository *store.Repository) error {
		calibration, ok := repository.FindCalibration(input.CalibrationID)
		if !ok {
			return domain.ErrReleaseRejected
		}
		if err := manager.policy.ValidateRelease(calibration); err != nil {
			return err
		}
		// 请求上下文已取消时不得提交发布状态，须在状态变更前拦截，避免脏数据落盘
		if input.Context != nil {
			if err := domain.ValidateWorkflowContext(input.Context); err != nil {
				return err
			}
		}
		average := calibration.AverageReading()
		deviation := math.Abs(average - calibration.Reference)
		decision := domain.NewDecision(input.Reviewer, average, deviation, calibration.EvidenceCount(), manager.now())
		calibration.Decision = &decision
		calibration.State = domain.Released
		calibration.UpdatedAt = manager.now()
		repository.SaveCalibration(calibration)
		repository.AppendEvent(domain.NewEvent(manager.nextID("event"), calibration.ID, domain.ReleasePublished, input.Reviewer, input.Reason, repository.NextSequence(calibration.ID), manager.now()))
		released = calibration
		return nil
	})
	if err != nil {
		manager.trace.Rejected()
	} else {
		manager.trace.Released()
	}
	return released, err
}
