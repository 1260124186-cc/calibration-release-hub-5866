package api

import (
	"errors"
	"net/http"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/service"
)

func (server *Server) health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"status": "healthy", "calibrations": server.manager.Snapshot().OpenTotal})
}

func (server *Server) createCalibration(writer http.ResponseWriter, request *http.Request) {
	var payload createRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	calibration, err := server.manager.Create(service.CreateInput{Device: payload.Device, Reference: payload.Reference, Tolerance: payload.Tolerance, Actor: payload.Actor})
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"id": calibration.ID, "state": calibration.State, "request": requestID(request)})
}

func (server *Server) recordEvidence(writer http.ResponseWriter, request *http.Request) {
	var payload evidenceRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	calibration, err := server.manager.RecordEvidence(service.EvidenceInput{CalibrationID: request.PathValue("id"), Reader: payload.Reader, Value: payload.Value, Source: payload.Source, Channel: payload.Channel})
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"id": calibration.ID, "state": calibration.State, "evidence": calibration.EvidenceCount()})
}

func (server *Server) releaseCalibration(writer http.ResponseWriter, request *http.Request) {
	var payload releaseRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	calibration, err := server.manager.Release(service.ReleaseInput{CalibrationID: request.PathValue("id"), Reviewer: payload.Reviewer, Reason: payload.Reason})
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"id": calibration.ID, "state": calibration.State, "released": calibration.Decision != nil})
}

func (server *Server) getCalibration(writer http.ResponseWriter, request *http.Request) {
	view, ok := server.manager.View(request.PathValue("id"))
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("calibration not found"))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"id":          view.ID,
		"device":      view.Device,
		"state":       view.State,
		"evidence":    view.Evidence,
		"average":     view.Average,
		"deviation":   view.Deviation,
		"can_release": view.CanRelease,
		"policy":      view.Policy,
		"released_by": view.ReleasedBy,
	})
}

func isDomainError(err error) bool {
	return errors.Is(err, domain.ErrInvalidCalibration) || errors.Is(err, domain.ErrEvidenceRejected) || errors.Is(err, domain.ErrReleaseRejected)
}
