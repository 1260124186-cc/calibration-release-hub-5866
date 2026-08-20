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

func TestDuplicateCalibrationIsReportedAsConflict(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	handler := NewServer(manager).Routes()
	body := `{"id":"duplicate-task","device":"duplicate-device","reference":10,"tolerance":1,"actor":"setup"}`
	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodPost, "/calibrations", strings.NewReader(body)))
	if first.Code != http.StatusCreated {
		t.Fatalf("first create failed: %d %s", first.Code, first.Body.String())
	}
	second := httptest.NewRecorder()
	handler.ServeHTTP(second, httptest.NewRequest(http.MethodPost, "/calibrations", strings.NewReader(body)))
	if second.Code != http.StatusConflict {
		t.Fatalf("duplicate create should be conflict, got %d: %s", second.Code, second.Body.String())
	}
	if !strings.Contains(second.Body.String(), `"code":"already_exists"`) {
		t.Fatalf("duplicate error lost its conflict code: %s", second.Body.String())
	}
}
