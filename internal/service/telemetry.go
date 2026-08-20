package service

import "calibration-release-hub/internal/telemetry"

type Instrumentation struct {
	Metrics *telemetry.Metrics
	Events  *telemetry.EventLog
	Labels  telemetry.Labels
}

func NewInstrumentation() *Instrumentation {
	return &Instrumentation{Metrics: telemetry.NewMetrics(), Events: telemetry.NewEventLog(512), Labels: telemetry.NewLabels()}
}

func (instrumentation *Instrumentation) Created() {
	instrumentation.Metrics.RecordCreated()
	instrumentation.Events.Append(telemetry.Event{Name: "calibration.created", Success: true})
}

func (instrumentation *Instrumentation) Evidence() {
	instrumentation.Metrics.RecordEvidence()
	instrumentation.Events.Append(telemetry.Event{Name: "calibration.evidence", Success: true})
}

func (instrumentation *Instrumentation) Released() {
	instrumentation.Metrics.RecordReleased()
	instrumentation.Events.Append(telemetry.Event{Name: "calibration.released", Success: true})
}

func (instrumentation *Instrumentation) Rejected() {
	instrumentation.Metrics.RecordRejected()
	instrumentation.Events.Append(telemetry.Event{Name: "calibration.rejected", Success: false})
}

func (instrumentation *Instrumentation) Export() telemetry.Export {
	return telemetry.BuildExport(instrumentation.Metrics, instrumentation.Labels, instrumentation.Events)
}

func (instrumentation *Instrumentation) Summary() string {
	return telemetry.SummaryLine(instrumentation.Export())
}
