package telemetry

import (
	"context"
	"testing"
)

func TestMetricsAndTrace(t *testing.T) {
	metrics := NewMetrics()
	metrics.RecordCreated()
	metrics.RecordEvidence()
	if metrics.Total() != 2 {
		t.Fatal("unexpected metric total")
	}
	ctx, span := Start(context.Background(), "workflow")
	if FromContext(ctx) != span {
		t.Fatal("span was not stored")
	}
	span.Finish(true, "ok")
	if !span.Finished() || span.Label() != "workflow:ok" {
		t.Fatal("span did not finish")
	}
}
