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

func TestCanceledReleaseRequestDoesNotPublish(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	created, err := manager.Create(service.CreateInput{ID: "cancel-release", Device: "cancel-release-device", Reference: 10, Tolerance: 1, Actor: "setup"})
	if err != nil {
		t.Fatal(err)
	}
	for _, reader := range []string{"a", "b"} {
		if _, err := manager.RecordEvidence(service.EvidenceInput{CalibrationID: created.ID, Reader: reader, Value: 10}); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodPost, "/calibrations/"+created.ID+"/release", strings.NewReader(`{"reviewer":"reviewer","reason":"approved"}`)).WithContext(ctx)
	rec := httptest.NewRecorder()
	NewServer(manager).Routes().ServeHTTP(rec, req)
	got, ok := manager.Get(created.ID)
	if !ok {
		t.Fatal("calibration missing")
	}
	if got.State == domain.Released || got.Decision != nil {
		t.Fatalf("canceled request published calibration: state=%s decision=%v response=%d", got.State, got.Decision, rec.Code)
	}
}
