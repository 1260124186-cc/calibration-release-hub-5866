package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/service"
	"calibration-release-hub/internal/store"
)

func TestRepositoryCanServeSequentialWorkflowCalls(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	handler := NewServer(manager).Routes()
	first := httptest.NewRequest(http.MethodPost, "/calibrations", strings.NewReader("{\"device\":\"first\",\"reference\":10,\"tolerance\":1,\"actor\":\"lab\"}"))
	firstRec := httptest.NewRecorder()
	handler.ServeHTTP(firstRec, first)
	if firstRec.Code != http.StatusCreated {
		t.Fatalf("first create failed: %d %s", firstRec.Code, firstRec.Body.String())
	}
	done := make(chan struct{})
	go func() {
		second := httptest.NewRequest(http.MethodPost, "/calibrations", strings.NewReader("{\"device\":\"second\",\"reference\":10,\"tolerance\":1,\"actor\":\"lab\"}"))
		secondRec := httptest.NewRecorder()
		handler.ServeHTTP(secondRec, second)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("second workflow call blocked after the first call")
	}
}
