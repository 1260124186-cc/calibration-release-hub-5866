package service

import (
	"math"
	"time"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/store"
)

func decisionForRelease(input ReleaseInput, average float64, deviation float64, evidence int, releasedAt time.Time) domain.ReleaseDecision {
	decision := domain.NewDecision(input.Reviewer, average, deviation, evidence, releasedAt)
	if input.Channel != "" {
		decision.PolicyID = input.Channel
	}
	return decision
}

type ReleaseInput struct {
	CalibrationID string
	Reviewer      string
	Reason        string
	Channel       string
}

func (manager *Manager) Release(input ReleaseInput) (domain.Calibration, error) {
	// 缺少审核人的发布元数据无效，不得改变任务状态，故在进入仓储写入前拦截
	if domain.HasErrors(ValidateReleaseInput(input)) {
		manager.trace.Rejected()
		return domain.Calibration{}, domain.ErrReleaseRejected
	}
	var released domain.Calibration
	err := manager.repository.WithWrite(func(repository *store.Repository) error {
		calibration, ok := repository.FindCalibration(input.CalibrationID)
		if !ok {
			return domain.ErrReleaseRejected
		}
		if err := manager.policy.ValidateRelease(calibration); err != nil {
			return err
		}
		average := calibration.AverageReading()
		deviation := math.Abs(average - calibration.Reference)
		decision := decisionForRelease(input, average, deviation, calibration.EvidenceCount(), manager.now())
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
