package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/service"
	"calibration-release-hub/internal/store"
)

func TestConcurrentEvidenceSubmissionKeepsAllReadings(t *testing.T) {
	manager := service.NewManager(store.NewRepository(), domain.DefaultPolicy())
	created, err := manager.Create(service.CreateInput{ID: "parallel", Device: "parallel-device", Reference: 10, Tolerance: 1, Actor: "setup"})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewServer(manager).Routes()
	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			body := fmt.Sprintf("{\"reader\":\"reader-%d\",\"value\":10}", index)
			req := httptest.NewRequest(http.MethodPost, "/calibrations/"+created.ID+"/evidence", strings.NewReader(body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				errs <- fmt.Errorf("worker %d returned %d: %s", index, rec.Code, rec.Body.String())
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	got, ok := manager.Get(created.ID)
	if !ok {
		t.Fatal("calibration disappeared")
	}
	if got.EvidenceCount() != workers {
		t.Fatalf("expected %d evidence records, got %d", workers, got.EvidenceCount())
	}
}
