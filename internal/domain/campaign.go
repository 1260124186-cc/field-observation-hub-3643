package domain

import (
	"fmt"
	"strings"
	"time"
)

func NewCampaign(id string, input CreateCampaignInput, now time.Time) (Campaign, error) {
	if strings.TrimSpace(id) == "" {
		return Campaign{}, fmt.Errorf("campaign id is required")
	}
	theme := strings.TrimSpace(input.Theme)
	if len([]rune(theme)) < 3 {
		return Campaign{}, fmt.Errorf("campaign theme must contain at least three characters")
	}
	lead := strings.TrimSpace(input.Lead)
	if lead == "" {
		return Campaign{}, fmt.Errorf("campaign lead is required")
	}
	starts := input.StartsOn.UTC()
	ends := input.EndsOn.UTC()
	if starts.IsZero() || ends.IsZero() {
		return Campaign{}, fmt.Errorf("campaign dates are required")
	}
	if starts.After(ends) {
		return Campaign{}, fmt.Errorf("campaign start must not be after end")
	}
	if ends.Sub(starts) > 366*24*time.Hour {
		return Campaign{}, fmt.Errorf("campaign window must not exceed one year")
	}
	return Campaign{ID: id, Theme: theme, Lead: lead, StartsOn: startOfDay(starts), EndsOn: endOfDay(ends), CreatedAt: now.UTC()}, nil
}

func (c Campaign) Includes(moment time.Time) bool {
	utc := moment.UTC()
	return !utc.Before(c.StartsOn) && !utc.After(c.EndsOn)
}

func startOfDay(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func endOfDay(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), time.UTC)
}
