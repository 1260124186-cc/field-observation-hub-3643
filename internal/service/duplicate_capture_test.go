package service_test

import (
	"strings"
	"testing"
	"time"

	"example.com/field-observation-hub/internal/domain"
	"example.com/field-observation-hub/internal/service"
	"example.com/field-observation-hub/internal/store"
)

func TestStationRejectsDuplicateCaptureTimestamp(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "estuary salinity watch", Lead: "Fei", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	station, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "tidal pool", Latitude: 23.4, Longitude: 116.5, Sensor: "water probe"})
	if err != nil {
		t.Fatal(err)
	}
	input := domain.SubmitObservationInput{CapturedAt: time.Date(2026, 8, 7, 9, 0, 0, 0, time.UTC), Value: 1240, Unit: "microsiemens", Quality: domain.QualityAccepted, Tags: []string{"weather"}, Notes: "outgoing tide"}
	if _, _, err = app.SubmitObservation(station.ID, input); err != nil {
		t.Fatal(err)
	}
	if _, _, err = app.SubmitObservation(station.ID, input); err == nil || !strings.Contains(err.Error(), "already has a reading") {
		t.Fatalf("expected duplicate rejection, got %v", err)
	}
}
