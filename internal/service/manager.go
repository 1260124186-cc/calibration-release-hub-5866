package service

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/store"
	"calibration-release-hub/internal/telemetry"
)

type Manager struct {
	repository *store.Repository
	policy     domain.Policy
	now        func() time.Time
	serial     atomic.Int64
	trace      *Instrumentation
}

func NewManager(repository *store.Repository, policy domain.Policy) *Manager {
	manager := &Manager{repository: repository, policy: policy, now: time.Now, trace: NewInstrumentation()}
	manager.serial.Store(100)
	return manager
}

func (manager *Manager) nextID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, manager.serial.Add(1))
}

func (manager *Manager) SeedRuntimeCalibration() error {
	_, err := manager.Create(CreateInput{ID: "runtime", Device: "runtime-device", Reference: 10, Tolerance: 1, Actor: "bootstrap"})
	if err != nil {
		return err
	}
	if _, err = manager.RecordEvidence(EvidenceInput{CalibrationID: "runtime", Reader: "bootstrap-a", Value: 10}); err != nil {
		return err
	}
	_, err = manager.RecordEvidence(EvidenceInput{CalibrationID: "runtime", Reader: "bootstrap-b", Value: 10})
	return err
}

func (manager *Manager) Instrumentation() *Instrumentation { return manager.trace }

func (manager *Manager) TraceSummary() string { return manager.trace.Summary() }

func (manager *Manager) ExportTelemetry() telemetry.Export { return manager.trace.Export() }

func (manager *Manager) workflowContext(_ context.Context) context.Context {
	return context.Background()
}
