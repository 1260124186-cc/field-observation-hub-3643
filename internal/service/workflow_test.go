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

func TestDisabledStationDoesNotInflateCurrentOverview(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 8, 10, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "marsh coverage", Lead: "Ren", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	active, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "ridge", Latitude: 18.1, Longitude: 110.2, Sensor: "thermistor"})
	if err != nil {
		t.Fatal(err)
	}
	paused, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "north marsh", Latitude: 18.3, Longitude: 110.4, Sensor: "thermistor"})
	if err != nil {
		t.Fatal(err)
	}
	for _, stationID := range []string{active.ID, paused.ID} {
		if _, _, err := app.SubmitObservation(stationID, domain.SubmitObservationInput{CapturedAt: time.Date(2026, 8, 8, 9, 0, 0, 0, time.UTC), Value: 24, Unit: "celsius", Quality: domain.QualityAccepted, Tags: []string{"exposure"}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.SetStationEnabled(paused.ID, false); err != nil {
		t.Fatal(err)
	}
	overview, err := app.Overview(campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if overview.StationCount != 1 || overview.ObservationCount != 1 || overview.QualityCounts["accepted"] != 1 {
		t.Fatalf("disabled station still inflates current overview: %#v", overview)
	}
}
