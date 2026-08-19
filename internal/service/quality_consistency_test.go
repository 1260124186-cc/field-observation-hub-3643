package service_test

import (
	"testing"
	"time"

	"example.com/field-observation-hub/internal/domain"
	"example.com/field-observation-hub/internal/service"
	"example.com/field-observation-hub/internal/store"
)

func TestAcceptedObservationRemainsAcceptedAcrossDigestAndOverview(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "reed survey", Lead: "Zhou", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	station, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "east reed", Latitude: 30, Longitude: 120, Sensor: "water probe"})
	if err != nil {
		t.Fatal(err)
	}
	_, daily, err := app.SubmitObservation(station.ID, domain.SubmitObservationInput{CapturedAt: time.Date(2026, 8, 10, 9, 0, 0, 0, time.UTC), Value: 16.8, Unit: "celsius", Quality: domain.QualityAccepted, Tags: []string{"calm"}, Notes: "clear"})
	if err != nil {
		t.Fatal(err)
	}
	if daily.Accepted != 1 || daily.Review != 0 || daily.Average != 16.8 {
		t.Fatalf("accepted measurement was not represented correctly: %#v", daily)
	}
	overview, err := app.Overview(campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if overview.QualityCounts["accepted"] != 1 {
		t.Fatalf("unexpected overview quality counts: %#v", overview.QualityCounts)
	}
	attention, err := app.AttentionCount(campaign.ID)
	if err != nil || attention != 0 {
		t.Fatalf("unexpected attention result: %d, %v", attention, err)
	}
}
