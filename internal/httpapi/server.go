package httpapi

import (
	"net/http"

	"example.com/field-observation-hub/internal/analysis"
	"example.com/field-observation-hub/internal/service"
)

type Server struct {
	service *service.Service
	mux     *http.ServeMux
}

func New(app *service.Service) *Server {
	server := &Server{service: app, mux: http.NewServeMux()}
	server.routes()
	return server
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("POST /api/campaigns", s.handleCreateCampaign)
	s.mux.HandleFunc("GET /api/campaigns", s.handleListCampaigns)
	s.mux.HandleFunc("POST /api/campaigns/{campaignID}/stations", s.handleRegisterStation)
	s.mux.HandleFunc("GET /api/campaigns/{campaignID}/overview", s.handleOverview)
	s.mux.HandleFunc("POST /api/stations/{stationID}/observations", s.handleSubmitObservation)
	s.mux.HandleFunc("GET /api/stations/{stationID}/digest", s.handleDigest)
	s.mux.HandleFunc("PATCH /api/stations/{stationID}/enabled", s.handleStationEnabled)
}

func (s *Server) handleHealth(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok", "analysis_capabilities": analysis.CapabilityCount()})
}
