package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"calibration-release-hub/internal/domain"
	"calibration-release-hub/internal/service"
	"calibration-release-hub/internal/store"
)

func TestReleaseWithoutReviewerIsRejectedBeforePublishing(t *testing.T) {
	server := NewServer(service.NewManager(store.NewRepository(), domain.DefaultPolicy()))
	create := doReleaseValidationRequest(server, http.MethodPost, "/calibrations", `{"device":"reviewer-validation","reference":10,"tolerance":1,"actor":"operator"}`)
	if create.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", create.Code, create.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	for _, reader := range []string{"reader-a", "reader-b"} {
		response := doReleaseValidationRequest(server, http.MethodPost, "/calibrations/"+created.ID+"/evidence", `{"reader":"`+reader+`","value":10}`)
		if response.Code != http.StatusOK {
			t.Fatalf("evidence failed: %d %s", response.Code, response.Body.String())
		}
	}

	release := doReleaseValidationRequest(server, http.MethodPost, "/calibrations/"+created.ID+"/release", `{"reviewer":"","reason":"missing reviewer"}`)
	if release.Code == http.StatusOK {
		t.Fatalf("release without reviewer was accepted: %s", release.Body.String())
	}
	view := doReleaseValidationRequest(server, http.MethodGet, "/calibrations/"+created.ID, "")
	if view.Code != http.StatusOK || strings.Contains(view.Body.String(), `"state":"released"`) {
		t.Fatalf("invalid release changed calibration state: %d %s", view.Code, view.Body.String())
	}
}

func doReleaseValidationRequest(server *Server, method string, path string, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	server.Routes().ServeHTTP(recorder, request)
	return recorder
}
