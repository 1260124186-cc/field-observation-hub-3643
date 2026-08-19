package httpapi

import (
	"net/http"

	"example.com/field-observation-hub/internal/domain"
)

type stationRequest struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Sensor    string  `json:"sensor"`
}

type enabledRequest struct {
	Enabled bool `json:"enabled"`
}

func (s *Server) handleRegisterStation(writer http.ResponseWriter, request *http.Request) {
	var payload stationRequest
	if err := readJSON(request, &payload); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid station payload"})
		return
	}
	station, err := s.service.RegisterStation(request.PathValue("campaignID"), domain.RegisterStationInput{Name: payload.Name, Latitude: payload.Latitude, Longitude: payload.Longitude, Sensor: payload.Sensor})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, station)
}

func (s *Server) handleStationEnabled(writer http.ResponseWriter, request *http.Request) {
	var payload enabledRequest
	if err := readJSON(request, &payload); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid enabled payload"})
		return
	}
	if err := s.service.SetStationEnabled(request.PathValue("stationID"), payload.Enabled); err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"station_id": request.PathValue("stationID"), "enabled": payload.Enabled})
}
