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

func TestEvidenceCountDoesNotDuplicateAcrossReads(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	created, err := manager.Create(service.CreateInput{ID: "single", Device: "single-device", Reference: 10, Tolerance: 1, Actor: "setup"})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewServer(manager).Routes()
	req := httptest.NewRequest(http.MethodPost, "/calibrations/"+created.ID+"/evidence", strings.NewReader("{\"reader\":\"r1\",\"value\":10}"))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("record failed: %d %s", rec.Code, rec.Body.String())
	}
	got, ok := manager.Get(created.ID)
	if !ok {
		t.Fatal("calibration missing")
	}
	if got.EvidenceCount() != 1 {
		t.Fatalf("expected one reading after one submission, got %d", got.EvidenceCount())
	}
}
