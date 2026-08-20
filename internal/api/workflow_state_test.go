package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/service"
	"calibration-release-hub/internal/store"
)

func TestReleasedCalibrationKeepsDecisionInSubsequentReads(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	created, err := manager.Create(service.CreateInput{ID: "state-copy", Device: "state-copy-device", Reference: 10, Tolerance: 1, Actor: "setup"})
	if err != nil {
		t.Fatal(err)
	}
	for _, reader := range []string{"a", "b"} {
		if _, err := manager.RecordEvidence(service.EvidenceInput{CalibrationID: created.ID, Reader: reader, Value: 10}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := manager.Release(service.ReleaseInput{CalibrationID: created.ID, Reviewer: "reviewer"}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/calibrations/"+created.ID, strings.NewReader(""))
	rec := httptest.NewRecorder()
	NewServer(manager).Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"released_by":"reviewer"`) {
		t.Fatalf("release metadata disappeared from read response: %s", rec.Body.String())
	}
}
