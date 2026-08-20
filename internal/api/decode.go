package api

import (
	"encoding/json"
	"net/http"
)

type createRequest struct {
	ID        string  `json:"id"`
	Device    string  `json:"device"`
	Reference float64 `json:"reference"`
	Tolerance float64 `json:"tolerance"`
	Actor     string  `json:"actor"`
}

type evidenceRequest struct {
	Reader  string  `json:"reader"`
	Value   float64 `json:"value"`
	Source  string  `json:"source"`
	Channel string  `json:"channel"`
}

type releaseRequest struct {
	Reviewer string `json:"reviewer"`
	Reason   string `json:"reason"`
}

func decodeJSON(request *http.Request, destination any) error {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}
