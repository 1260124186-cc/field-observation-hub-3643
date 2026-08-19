package service_test

import (
	"strings"
	"testing"
	"time"

	"example.com/field-observation-hub/internal/domain"
	"example.com/field-observation-hub/internal/service"
	"example.com/field-observation-hub/internal/store"
)

func TestObservationRejectsNighttimeCapture(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 6, 12, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "night marsh survey", Lead: "Bo", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 8, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	station, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "east transect", Latitude: 22.7, Longitude: 114.4, Sensor: "water probe"})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = app.SubmitObservation(station.ID, domain.SubmitObservationInput{CapturedAt: time.Date(2026, 8, 6, 2, 30, 0, 0, time.UTC), Value: 18.1, Unit: "celsius", Quality: domain.QualityAccepted, Tags: []string{"weather"}, Notes: "night sample"})
	if err == nil || !strings.Contains(err.Error(), "between 05:00 and 20:59 UTC") {
		t.Fatalf("expected capture-hour rejection, got %v", err)
	}
}
