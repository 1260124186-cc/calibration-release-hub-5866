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

func TestCreateCalibrationEndpoint(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	server := NewServer(manager)
	request := httptest.NewRequest(http.MethodPost, "/calibrations", strings.NewReader(`{"device":"api-device","reference":10,"tolerance":1}`))
	recorder := httptest.NewRecorder()
	server.Routes().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), "collecting") {
		t.Fatalf("unexpected response %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestHealthEndpoint(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	server := NewServer(manager)
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()
	server.Routes().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "healthy") {
		t.Fatalf("unexpected health response: %s", recorder.Body.String())
	}
}
