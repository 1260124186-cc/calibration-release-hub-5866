package api

import (
	"encoding/json"
	"net/http"
)

type errorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
	Retry bool   `json:"retry"`
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, err error) {
	envelope := classifyError(err.Error())
	writeJSON(writer, status, errorResponse{Error: envelope.Message, Code: envelope.Code, Retry: envelope.Retry})
}

func requestID(request *http.Request) string {
	if id := request.Header.Get("X-Request-ID"); id != "" {
		return id
	}
	return "local-request"
}
