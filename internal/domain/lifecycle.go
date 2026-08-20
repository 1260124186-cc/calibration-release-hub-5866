package domain

import "time"

type LifecycleRecord struct {
	State    CalibrationState
	At       time.Time
	Actor    string
	Reason   string
	Sequence int
	Accepted bool
}

func NewLifecycle(state CalibrationState, actor string, reason string, sequence int, at time.Time) LifecycleRecord {
	return LifecycleRecord{State: state, Actor: actor, Reason: reason, Sequence: sequence, At: at, Accepted: true}
}

func (record LifecycleRecord) IsTerminal() bool {
	return record.State == Released
}

func (record LifecycleRecord) HasReason() bool {
	return record.Reason != ""
}

func (record LifecycleRecord) ActorLabel() string {
	if record.Actor == "" {
		return "unknown"
	}
	return record.Actor
}

func BuildLifecycle(calibration Calibration, events []Event) []LifecycleRecord {
	records := make([]LifecycleRecord, 0, len(events)+1)
	for _, event := range events {
		state := Collecting
		if event.Kind == EvidenceRecorded && event.Sequence >= 2 {
			state = Reviewing
		}
		if event.Kind == ReleasePublished {
			state = Released
		}
		records = append(records, NewLifecycle(state, event.Actor, event.Detail, event.Sequence, event.OccurredAt))
	}
	if len(records) == 0 {
		records = append(records, NewLifecycle(calibration.State, "system", "current state", 0, calibration.UpdatedAt))
	}
	return records
}

func LastLifecycle(records []LifecycleRecord) LifecycleRecord {
	if len(records) == 0 {
		return LifecycleRecord{}
	}
	return records[len(records)-1]
}

func LifecycleStates(records []LifecycleRecord) []CalibrationState {
	states := make([]CalibrationState, 0, len(records))
	for _, record := range records {
		states = append(states, record.State)
	}
	return states
}
