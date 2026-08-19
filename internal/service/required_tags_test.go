package service_test

import (
	"strings"
	"testing"
	"time"

	"example.com/field-observation-hub/internal/domain"
	"example.com/field-observation-hub/internal/service"
	"example.com/field-observation-hub/internal/store"
)

func TestThermistorRequiresExposureTag(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "ridge heat review", Lead: "Yu", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 8, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	station, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "sunny ridge", Latitude: 25.2, Longitude: 117.8, Sensor: "thermistor"})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = app.SubmitObservation(station.ID, domain.SubmitObservationInput{CapturedAt: time.Date(2026, 8, 5, 11, 0, 0, 0, time.UTC), Value: 28.2, Unit: "celsius", Quality: domain.QualityAccepted, Tags: []string{"morning"}, Notes: "dry grass"})
	if err == nil || !strings.Contains(err.Error(), "require tags: exposure") {
		t.Fatalf("expected required-tag rejection, got %v", err)
	}
}
