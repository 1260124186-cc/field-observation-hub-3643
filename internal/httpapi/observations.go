package httpapi

import (
	"net/http"
	"time"

	"example.com/field-observation-hub/internal/domain"
)

type observationRequest struct {
	CapturedAt string   `json:"captured_at"`
	Value      float64  `json:"value"`
	Unit       string   `json:"unit"`
	Quality    string   `json:"quality"`
	Tags       []string `json:"tags"`
	Notes      string   `json:"notes"`
}

func (s *Server) handleSubmitObservation(writer http.ResponseWriter, request *http.Request) {
	var payload observationRequest
	if err := readJSON(request, &payload); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid observation payload"})
		return
	}
	captured, err := time.Parse(time.RFC3339, payload.CapturedAt)
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "captured_at must use RFC3339"})
		return
	}
	quality, err := domain.ParseQuality(payload.Quality)
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	observation, daily, err := s.service.SubmitObservation(request.PathValue("stationID"), domain.SubmitObservationInput{CapturedAt: captured, Value: payload.Value, Unit: payload.Unit, Quality: quality, Tags: payload.Tags, Notes: payload.Notes})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"observation": observation, "digest": daily})
}

func (s *Server) handleDigest(writer http.ResponseWriter, request *http.Request) {
	digest, err := s.service.Digest(request.PathValue("stationID"), request.URL.Query().Get("day"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, digest)
}
