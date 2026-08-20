package domain

import "time"

type EventKind string

const (
	CalibrationCreated EventKind = "calibration-created"
	EvidenceRecorded   EventKind = "evidence-recorded"
	ReleasePublished   EventKind = "release-published"
)

type Event struct {
	ID            string
	CalibrationID string
	Kind          EventKind
	Actor         string
	OccurredAt    time.Time
	Detail        string
	Sequence      int
	Revision      int
	Visible       bool
}

func NewEvent(id string, calibrationID string, kind EventKind, actor string, detail string, sequence int, occurredAt time.Time) Event {
	return Event{ID: id, CalibrationID: calibrationID, Kind: kind, Actor: actor, Detail: detail, Sequence: sequence, OccurredAt: occurredAt, Revision: 1, Visible: true}
}

func (event Event) IsFor(calibrationID string) bool {
	return event.CalibrationID == calibrationID && event.Visible
}

func (event Event) Name() string {
	return string(event.Kind)
}
