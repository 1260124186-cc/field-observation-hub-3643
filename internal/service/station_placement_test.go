package service_test

import (
	"strings"
	"testing"
	"time"

	"example.com/field-observation-hub/internal/domain"
	"example.com/field-observation-hub/internal/service"
	"example.com/field-observation-hub/internal/store"
)

func TestCampaignRejectsDuplicateSensorPlacement(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 8, 12, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "lagoon site mapping", Lead: "Qin", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	input := domain.RegisterStationInput{Name: "lagoon edge", Latitude: 21.123456, Longitude: 113.654321, Sensor: "depth gauge"}
	if _, err = app.RegisterStation(campaign.ID, input); err != nil {
		t.Fatal(err)
	}
	input.Name = "lagoon edge backup"
	input.Latitude = 21.123459
	input.Longitude = 113.654319
	if _, err = app.RegisterStation(campaign.ID, input); err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("expected duplicate-placement rejection, got %v", err)
	}
}
