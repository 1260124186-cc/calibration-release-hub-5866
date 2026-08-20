package store

import "calibration-release-hub/internal/domain"

type History struct {
	CalibrationID string
	Events        []domain.Event
	Entries       []domain.AuditEntry
	Latest        domain.Event
	Count         int
}

func (repository *Repository) HistoryFor(id string) History {
	events := repository.EventsFor(id)
	entries := domain.VisibleAudit(domain.BuildAudit(events))
	history := History{CalibrationID: id, Events: events, Entries: entries, Count: len(events)}
	if len(events) > 0 {
		history.Latest = events[len(events)-1]
	}
	return history
}

func (history History) HasCreation() bool {
	for _, event := range history.Events {
		if event.Kind == domain.CalibrationCreated {
			return true
		}
	}
	return false
}

func (history History) HasRelease() bool {
	for _, event := range history.Events {
		if event.Kind == domain.ReleasePublished {
			return true
		}
	}
	return false
}

func (history History) Actors() []string {
	actors := make([]string, 0, len(history.Events))
	for _, event := range history.Events {
		actors = append(actors, event.Actor)
	}
	return actors
}

func (history History) IsConsistent() bool {
	return history.Count == len(history.Events) && history.Count == len(history.Entries)
}

func (history History) SequenceComplete() bool {
	for index, event := range history.Events {
		if event.Sequence != index+1 {
			return false
		}
	}
	return true
}
