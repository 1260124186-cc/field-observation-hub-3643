package service_test

import (
	"testing"
	"time"

	"example.com/field-observation-hub/internal/domain"
	"example.com/field-observation-hub/internal/service"
	"example.com/field-observation-hub/internal/store"
)

type fixedClock struct{ value time.Time }

func (f fixedClock) Now() time.Time { return f.value }

func TestObservationUpdatesDigestAndOverview(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 3, 10, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "coastal marsh", Lead: "Kai", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	station, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "north inlet", Latitude: 20.1, Longitude: 112.4, Sensor: "thermistor"})
	if err != nil {
		t.Fatal(err)
	}
	_, digest, err := app.SubmitObservation(station.ID, domain.SubmitObservationInput{CapturedAt: time.Date(2026, 8, 3, 9, 0, 0, 0, time.UTC), Value: 22.5, Unit: "celsius", Quality: domain.QualityAccepted, Tags: []string{"Morning", "Clear"}})
	if err != nil {
		t.Fatal(err)
	}
	if digest.Total != 1 || digest.Average != 22.5 || digest.TagCounts["morning"] != 1 {
		t.Fatalf("unexpected digest %#v", digest)
	}
	overview, err := app.Overview(campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if overview.StationCount != 1 || overview.ObservationCount != 1 {
		t.Fatalf("unexpected overview %#v", overview)
	}
}

func TestUnknownMeasurementUnitIsRejected(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 7, 10, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "delta conditions", Lead: "Yun", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	station, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "sandbar", Latitude: 17.5, Longitude: 109.6, Sensor: "water probe"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := app.SubmitObservation(station.ID, domain.SubmitObservationInput{CapturedAt: time.Date(2026, 8, 7, 9, 0, 0, 0, time.UTC), Value: 31, Unit: "turbidity-index", Quality: domain.QualityAccepted, Tags: []string{"weather"}}); err == nil {
		t.Fatal("expected unknown measurement unit to be rejected")
	}
}
