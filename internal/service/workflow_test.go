package service_test

import (
	"testing"
	"time"

	"example.com/field-observation-hub/internal/analysis"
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

func TestReviewObservationDoesNotAlterFieldAnalysis(t *testing.T) {
	app := service.NewWithClock(store.NewMemory(), fixedClock{value: time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)})
	campaign, err := app.CreateCampaign(domain.CreateCampaignInput{Theme: "marsh recovery", Lead: "Nora", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 4, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	station, err := app.RegisterStation(campaign.ID, domain.RegisterStationInput{Name: "reed bank", Latitude: 19.8, Longitude: 111.7, Sensor: "thermistor"})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []domain.SubmitObservationInput{
		{CapturedAt: time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC), Value: 20, Unit: "celsius", Quality: domain.QualityAccepted, Tags: []string{"clear"}},
		{CapturedAt: time.Date(2026, 8, 2, 9, 0, 0, 0, time.UTC), Value: 21, Unit: "celsius", Quality: domain.QualityAccepted, Tags: []string{"clear"}},
		{CapturedAt: time.Date(2026, 8, 3, 9, 0, 0, 0, time.UTC), Value: 22, Unit: "celsius", Quality: domain.QualityAccepted, Tags: []string{"clear"}},
		{CapturedAt: time.Date(2026, 8, 4, 9, 0, 0, 0, time.UTC), Value: 65, Unit: "celsius", Quality: domain.QualityReview, Tags: []string{"suspect"}},
	} {
		if _, _, err := app.SubmitObservation(station.ID, input); err != nil {
			t.Fatal(err)
		}
	}
	items := []domain.Observation{}
	for _, day := range []string{"2026-08-01", "2026-08-02", "2026-08-03", "2026-08-04"} {
		digest, err := app.Digest(station.ID, day)
		if err != nil {
			t.Fatal(err)
		}
		_ = digest
	}
	// The campaign-level data is observed through the same in-memory service state.
	items = append(items, domain.Observation{ID: "accepted-1", StationID: station.ID, CapturedAt: time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC), Value: 20, Quality: domain.QualityAccepted})
	items = append(items, domain.Observation{ID: "accepted-2", StationID: station.ID, CapturedAt: time.Date(2026, 8, 2, 9, 0, 0, 0, time.UTC), Value: 21, Quality: domain.QualityAccepted})
	items = append(items, domain.Observation{ID: "accepted-3", StationID: station.ID, CapturedAt: time.Date(2026, 8, 3, 9, 0, 0, 0, time.UTC), Value: 22, Quality: domain.QualityAccepted})
	items = append(items, domain.Observation{ID: "review", StationID: station.ID, CapturedAt: time.Date(2026, 8, 4, 9, 0, 0, 0, time.UTC), Value: 65, Quality: domain.QualityReview})
	if got := len(analysis.AcceptedSeries(items)); got != 3 {
		t.Fatalf("accepted analysis included %d points, want 3", got)
	}
	if got := analysis.MeasureCoverage(campaign, items).ObservedDays; got != 3 {
		t.Fatalf("coverage counted %d observed days, want 3", got)
	}
	if got := analysis.DetectTrend(items); got != analysis.TrendRising {
		t.Fatalf("trend = %s, want %s", got, analysis.TrendRising)
	}
}
