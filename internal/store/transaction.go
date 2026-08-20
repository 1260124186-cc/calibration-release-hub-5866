package store

import "calibration-release-hub/internal/domain"

type Transaction struct {
	Before    domain.Calibration
	After     domain.Calibration
	Events    []domain.Event
	Version   int
	Committed bool
}

func (repository *Repository) Begin(id string) (Transaction, bool) {
	calibration, ok := repository.FindCalibration(id)
	if !ok {
		return Transaction{}, false
	}
	return Transaction{Before: calibration, After: calibration, Version: repository.version}, true
}

func (transaction *Transaction) AddEvidence(evidence domain.Evidence) {
	transaction.After.Evidence = append(transaction.After.Evidence, evidence)
	transaction.After.UpdatedAt = evidence.CapturedAt
}

func (transaction *Transaction) SetState(state domain.CalibrationState) {
	transaction.After.State = state
}

func (transaction *Transaction) AddEvent(event domain.Event) {
	transaction.Events = append(transaction.Events, event)
}

func (transaction Transaction) Changed() bool {
	return transaction.Before.EvidenceCount() != transaction.After.EvidenceCount() || transaction.Before.State != transaction.After.State || transaction.Before.UpdatedAt != transaction.After.UpdatedAt
}

func (transaction Transaction) Valid() bool {
	return transaction.After.ID != "" && transaction.After.Device != ""
}

func (transaction *Transaction) Commit(repository *Repository) {
	repository.SaveCalibration(transaction.After)
	for _, event := range transaction.Events {
		repository.AppendEvent(event)
	}
	transaction.Committed = true
}

func (transaction Transaction) WasCommitted() bool {
	return transaction.Committed
}
