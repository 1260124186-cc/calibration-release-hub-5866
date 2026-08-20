package main

import (
	"log"
	"net/http"
	"os"

	"calibration-release-hub/internal/api"
	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/service"
	"calibration-release-hub/internal/store"
)

func main() {
	address := os.Getenv("CALIBRATION_ADDR")
	if address == "" {
		address = "127.0.0.1:18093"
	}
	repository := store.NewRepository()
	manager := service.NewManager(repository, domain.DefaultPolicy())
	if err := manager.SeedRuntimeCalibration(); err != nil {
		log.Fatal(err)
	}
	server := api.NewServer(manager)
	log.Fatal(http.ListenAndServe(address, server.Routes()))
}
