package store

import (
	"testing"
	"time"

	"calibration-release-hub/internal/domain"
)

func TestRepositoryCopiesCalibration(t *testing.T) {
	repository := NewRepository()
	calibration := domain.NewCalibration("c-1", "device", 1, 1, time.Now())
	if err := repository.WithWrite(func(repository *Repository) error {
		repository.SaveCalibration(calibration)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	loaded, ok := repository.FindCalibration("c-1")
	if !ok || loaded.ID != "c-1" {
		t.Fatal("calibration missing")
	}
}
