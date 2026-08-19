package service_test

import (
	"strings"
	"testing"
	"time"

	"example.com/field-observation-hub/internal/domain"
	"example.com/field-observation-hub/internal/service"
	"example.com/field-observation-hub/internal/store"
)

func TestThermistorRejectsObservationInsideSamplingInterval(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 3, 10, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "marsh temperature sweep", Lead: "Lin", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 4, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	station, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "reed channel", Latitude: 24.1, Longitude: 118.2, Sensor: "thermistor"})
	if err != nil {
		t.Fatal(err)
	}
	input := domain.SubmitObservationInput{CapturedAt: time.Date(2026, 8, 3, 9, 0, 0, 0, time.UTC), Value: 21.4, Unit: "celsius", Quality: domain.QualityAccepted, Tags: []string{"exposure"}, Notes: "overcast"}
	if _, _, err = app.SubmitObservation(station.ID, input); err != nil {
		t.Fatal(err)
	}
	input.CapturedAt = input.CapturedAt.Add(5 * time.Minute)
	if _, _, err = app.SubmitObservation(station.ID, input); err == nil || !strings.Contains(err.Error(), "at least 15m0s apart") {
		t.Fatalf("expected interval rejection, got %v", err)
	}
}
