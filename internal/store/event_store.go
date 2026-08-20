package store

import "calibration-release-hub/internal/domain"

func (repository *Repository) AppendEvent(event domain.Event) {
	repository.events[event.CalibrationID] = append(repository.events[event.CalibrationID], event)
	repository.sequence[event.CalibrationID] = event.Sequence
	repository.version++
}

func (repository *Repository) EventsFor(calibrationID string) []domain.Event {
	events := repository.events[calibrationID]
	return append([]domain.Event(nil), events...)
}

func (repository *Repository) NextSequence(calibrationID string) int {
	return repository.sequence[calibrationID] + 1
}

func (repository *Repository) EventCount(calibrationID string) int {
	return len(repository.events[calibrationID])
}
