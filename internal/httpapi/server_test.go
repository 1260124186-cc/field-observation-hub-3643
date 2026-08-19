package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/field-observation-hub/internal/service"
	"example.com/field-observation-hub/internal/store"
)

func TestCampaignEndpointCreatesCampaign(t *testing.T) {
	server := New(service.New(store.NewMemory()))
	request := httptest.NewRequest(http.MethodPost, "/api/campaigns", bytes.NewBufferString(`{"theme":"river survey","lead":"Ari","starts_on":"2026-08-01T00:00:00Z","ends_on":"2026-08-02T00:00:00Z"}`))
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body.String())
	}
}
