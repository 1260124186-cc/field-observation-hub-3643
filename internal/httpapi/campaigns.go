package httpapi

import (
	"net/http"
	"time"

	"example.com/field-observation-hub/internal/domain"
)

type campaignRequest struct {
	Theme    string `json:"theme"`
	Lead     string `json:"lead"`
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
}

func (s *Server) handleCreateCampaign(writer http.ResponseWriter, request *http.Request) {
	var payload campaignRequest
	if err := readJSON(request, &payload); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid campaign payload"})
		return
	}
	starts, err := time.Parse(time.RFC3339, payload.StartsOn)
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "starts_on must use RFC3339"})
		return
	}
	ends, err := time.Parse(time.RFC3339, payload.EndsOn)
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "ends_on must use RFC3339"})
		return
	}
	campaign, err := s.service.CreateCampaign(domain.CreateCampaignInput{Theme: payload.Theme, Lead: payload.Lead, StartsOn: starts, EndsOn: ends})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, campaign)
}

func (s *Server) handleListCampaigns(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"campaigns": s.service.ListCampaigns()})
}
