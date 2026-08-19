package domain

import (
	"testing"
	"time"
)

func TestNormalizeTagsIsStableAndUnique(t *testing.T) {
	got := NormalizeTags([]string{" Reed ", "reed", "SUN", ""})
	if len(got) != 2 || got[0] != "reed" || got[1] != "sun" {
		t.Fatalf("unexpected tags: %#v", got)
	}
}

func TestNewObservationRejectsOutsideCampaignWindow(t *testing.T) {
	campaign, err := NewCampaign("campaign-1", CreateCampaignInput{Theme: "delta scan", Lead: "Mei", StartsOn: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, 8, 2, 0, 0, 0, 0, time.UTC)}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewObservation("observation-2", "station-3", SubmitObservationInput{CapturedAt: time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC), Value: 1, Unit: "m", Quality: QualityAccepted, Tags: []string{"shore"}}, campaign, time.Now())
	if err == nil {
		t.Fatal("expected time window validation error")
	}
}
