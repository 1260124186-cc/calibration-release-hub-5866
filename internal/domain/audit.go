package domain

import "time"

type AuditEntry struct {
	CalibrationID string
	Action        string
	Actor         string
	At            time.Time
	Message       string
	Revision      int
	Visible       bool
	Category      string
}

func AuditFromEvent(event Event) AuditEntry {
	return AuditEntry{CalibrationID: event.CalibrationID, Action: event.Name(), Actor: event.Actor, At: event.OccurredAt, Message: event.Detail, Revision: event.Revision, Visible: event.Visible, Category: "workflow"}
}

func (entry AuditEntry) IsVisible() bool {
	return entry.Visible && entry.CalibrationID != ""
}

func (entry AuditEntry) SameCalibration(id string) bool {
	return entry.CalibrationID == id
}

func (entry AuditEntry) HasActor() bool {
	return entry.Actor != ""
}

func (entry AuditEntry) Label() string {
	return entry.Action + ":" + entry.Actor
}

func BuildAudit(events []Event) []AuditEntry {
	entries := make([]AuditEntry, 0, len(events))
	for _, event := range events {
		entries = append(entries, AuditFromEvent(event))
	}
	return entries
}

func VisibleAudit(entries []AuditEntry) []AuditEntry {
	visible := make([]AuditEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsVisible() {
			visible = append(visible, entry)
		}
	}
	return visible
}
