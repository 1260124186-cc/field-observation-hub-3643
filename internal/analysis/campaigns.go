package analysis

import (
	"time"

	"example.com/field-observation-hub/internal/domain"
)

type CampaignProgress struct {
	TotalDays     int
	ElapsedDays   int
	RemainingDays int
	Active        bool
}

func Progress(campaign domain.Campaign, now time.Time) CampaignProgress {
	start := NewDayWindow(campaign.StartsOn).Start
	end := NewDayWindow(campaign.EndsOn).Start
	total := int(end.Sub(start).Hours()/24) + 1
	day := NewDayWindow(now).Start
	if day.Before(start) {
		return CampaignProgress{TotalDays: total, RemainingDays: total}
	}
	if day.After(end) {
		return CampaignProgress{TotalDays: total, ElapsedDays: total}
	}
	elapsed := int(day.Sub(start).Hours()/24) + 1
	return CampaignProgress{TotalDays: total, ElapsedDays: elapsed, RemainingDays: total - elapsed, Active: true}
}

func CanCapture(campaign domain.Campaign, instant time.Time) bool { return campaign.Includes(instant) }

func WindowLabel(campaign domain.Campaign) string {
	return campaign.StartsOn.Format("2006-01-02") + " to " + campaign.EndsOn.Format("2006-01-02")
}

func CampaignLead(campaign domain.Campaign) string { return campaign.Lead }

func IsFinished(campaign domain.Campaign, now time.Time) bool {
	return NewDayWindow(now).Start.After(NewDayWindow(campaign.EndsOn).Start)
}

func IsUpcoming(campaign domain.Campaign, now time.Time) bool {
	return NewDayWindow(now).Start.Before(NewDayWindow(campaign.StartsOn).Start)
}
