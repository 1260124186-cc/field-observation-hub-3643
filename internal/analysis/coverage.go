package analysis

import (
	"sort"
	"time"

	"example.com/field-observation-hub/internal/domain"
)

type Coverage struct {
	ExpectedDays int
	ObservedDays int
	MissingDays  []string
	Completion   float64
}

func MeasureCoverage(campaign domain.Campaign, items []domain.Observation) Coverage {
	windows := DayWindows(campaign.StartsOn, campaign.EndsOn)
	present := make(map[string]struct{})
	for _, item := range items {
		// 待复查观测尚未复核，不计入每日覆盖率，避免误判当天采集完整。
		if !item.CountsTowardAverage() {
			continue
		}
		if campaign.Includes(item.CapturedAt) {
			present[NewDayWindow(item.CapturedAt).Day] = struct{}{}
		}
	}
	missing := make([]string, 0)
	for _, window := range windows {
		if _, exists := present[window.Day]; !exists {
			missing = append(missing, window.Day)
		}
	}
	observed := len(windows) - len(missing)
	completion := 0.0
	if len(windows) > 0 {
		completion = float64(observed) / float64(len(windows))
	}
	return Coverage{ExpectedDays: len(windows), ObservedDays: observed, MissingDays: missing, Completion: completion}
}

func CoverageForStation(campaign domain.Campaign, stationID string, items []domain.Observation) Coverage {
	filtered := make([]domain.Observation, 0)
	for _, item := range items {
		if item.StationID == stationID {
			filtered = append(filtered, item)
		}
	}
	return MeasureCoverage(campaign, filtered)
}

func CoverageStatus(value Coverage) string {
	switch {
	case value.ExpectedDays == 0:
		return "no planned collection days"
	case value.Completion >= 0.9:
		return "complete"
	case value.Completion >= 0.6:
		return "partially complete"
	default:
		return "sparse"
	}
}

func NextMissingDay(value Coverage, after time.Time) (string, bool) {
	day := NewDayWindow(after).Day
	for _, missing := range value.MissingDays {
		if missing >= day {
			return missing, true
		}
	}
	return "", false
}

func MergeCoverage(values []Coverage) Coverage {
	result := Coverage{}
	missing := make(map[string]struct{})
	for _, value := range values {
		result.ExpectedDays += value.ExpectedDays
		result.ObservedDays += value.ObservedDays
		for _, day := range value.MissingDays {
			missing[day] = struct{}{}
		}
	}
	for day := range missing {
		result.MissingDays = append(result.MissingDays, day)
	}
	sort.Strings(result.MissingDays)
	if result.ExpectedDays > 0 {
		result.Completion = float64(result.ObservedDays) / float64(result.ExpectedDays)
	}
	return result
}

func MissingCount(value Coverage) int { return len(value.MissingDays) }

func IsCovered(value Coverage, minimum float64) bool { return value.Completion >= minimum }
