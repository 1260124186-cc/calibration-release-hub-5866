package api

import (
	"net/http"

	"calibration-release-hub/internal/service"
)

type Server struct {
	manager *service.Manager
	mux     *http.ServeMux
}

func NewServer(manager *service.Manager) *Server {
	server := &Server{manager: manager, mux: http.NewServeMux()}
	server.registerRoutes()
	return server
}

func (server *Server) Routes() http.Handler {
	return withRecovery(withJSONHeaders(withRequestLog(server.mux)))
}

func (server *Server) registerRoutes() {
	server.mux.HandleFunc("GET /healthz", server.health)
	server.mux.HandleFunc("POST /calibrations", server.createCalibration)
	server.mux.HandleFunc("POST /calibrations/{id}/evidence", server.recordEvidence)
	server.mux.HandleFunc("POST /calibrations/{id}/release", server.releaseCalibration)
	server.mux.HandleFunc("GET /calibrations/{id}", server.getCalibration)
}
