package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/service"
	"calibration-release-hub/internal/store"
)

func TestCanceledEvidenceRequestDoesNotCommitState(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	created, err := manager.Create(service.CreateInput{ID: "cancelled", Device: "cancelled-device", Reference: 10, Tolerance: 1, Actor: "setup"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodPost, "/calibrations/"+created.ID+"/evidence", strings.NewReader("{\"reader\":\"r1\",\"value\":10}")).WithContext(ctx)
	rec := httptest.NewRecorder()
	NewServer(manager).Routes().ServeHTTP(rec, req)
	got, ok := manager.Get(created.ID)
	if !ok {
		t.Fatal("calibration missing")
	}
	if got.EvidenceCount() != 0 {
		t.Fatalf("canceled request committed %d evidence records", got.EvidenceCount())
	}
}
