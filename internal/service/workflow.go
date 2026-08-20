package service

import "calibration-release-hub/internal/domain"

type WorkflowView struct {
	ID            string
	Device        string
	State         string
	Evidence      int
	Average       float64
	Deviation     float64
	CanRelease    bool
	Policy        string
	DecisionState string
	EventCount    int
	ReleasedBy    string
}

func (manager *Manager) View(id string) (WorkflowView, bool) {
	calibration, ok := manager.Get(id)
	if !ok {
		return WorkflowView{}, false
	}
	summary := domain.BuildSummary(calibration)
	view := WorkflowView{ID: calibration.ID, Device: calibration.Device, State: string(calibration.State), Evidence: calibration.EvidenceCount(), Average: summary.Average, Deviation: summary.Deviation, CanRelease: summary.ReadyForReview(manager.policy.MinimumEvidence), Policy: manager.policy.PolicyName, DecisionState: summary.DecisionState()}
	view.ReleasedBy = calibration.DecisionReviewer()
	return view, true
}

func (manager *Manager) Policy() domain.Policy {
	return manager.policy
}
