package service

import (
	"testing"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/store"
)

func TestReleaseWorkflow(t *testing.T) {
	manager := NewManager(store.NewRepository(), domain.DefaultPolicy())
	calibration, err := manager.Create(CreateInput{Device: "device-a", Reference: 10, Tolerance: 1, Actor: "engineer"})
	if err != nil {
		t.Fatal(err)
	}
	for _, reader := range []string{"a", "b"} {
		if _, err := manager.RecordEvidence(EvidenceInput{CalibrationID: calibration.ID, Reader: reader, Value: 10}); err != nil {
			t.Fatal(err)
		}
	}
	released, err := manager.Release(ReleaseInput{CalibrationID: calibration.ID, Reviewer: "reviewer"})
	if err != nil || released.State != domain.Released {
		t.Fatalf("release failed: %v", err)
	}
}

func TestReleaseRejectsInsufficientEvidence(t *testing.T) {
	manager := NewManager(store.NewRepository(), domain.DefaultPolicy())
	calibration, err := manager.Create(CreateInput{Device: "device-b", Reference: 10, Tolerance: 1, Actor: "engineer"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Release(ReleaseInput{CalibrationID: calibration.ID, Reviewer: "reviewer"}); err == nil {
		t.Fatal("expected release rejection")
	}
}
