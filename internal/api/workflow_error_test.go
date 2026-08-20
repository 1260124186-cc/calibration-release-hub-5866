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

func TestInvalidCalibrationIsReturnedAsClientError(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	req := httptest.NewRequest(http.MethodPost, "/calibrations", strings.NewReader("{\"device\":\"bad\",\"reference\":10,\"tolerance\":0,\"actor\":\"lab\"}"))
	rec := httptest.NewRecorder()
	NewServer(manager).Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid tolerance, got %d: %s", rec.Code, rec.Body.String())
	}
}
