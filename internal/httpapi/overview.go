package httpapi

import "net/http"

func (s *Server) handleOverview(writer http.ResponseWriter, request *http.Request) {
	overview, err := s.service.Overview(request.PathValue("campaignID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	attention, err := s.service.AttentionCount(request.PathValue("campaignID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"overview": overview, "attention_count": attention})
}
