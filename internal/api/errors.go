package api

import "errors"

var errRecovered = errors.New("request handling failed")

type errorEnvelope struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Retry   bool   `json:"retry"`
}

func classifyError(message string) errorEnvelope {
	if message == "calibration not found" {
		return errorEnvelope{Code: "not_found", Message: message, Retry: false}
	}
	if message == "calibration already exists" {
		return errorEnvelope{Code: "invalid_request", Message: message, Retry: false}
	}
	return errorEnvelope{Code: "workflow_rejected", Message: message, Retry: false}
}
