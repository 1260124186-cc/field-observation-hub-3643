package domain

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

func NewObservation(id, stationID string, input SubmitObservationInput, campaign Campaign, now time.Time) (Observation, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(stationID) == "" {
		return Observation{}, fmt.Errorf("observation and station ids are required")
	}
	captured := input.CapturedAt.UTC()
	if captured.IsZero() {
		return Observation{}, fmt.Errorf("capture time is required")
	}
	if !campaign.Includes(captured) {
		return Observation{}, fmt.Errorf("capture time is outside campaign window")
	}
	// 常规白天巡测仅接受 05:00-20:59 UTC 的现场读数，夜间数据需走单独流程
	hour := captured.Hour()
	if hour < 5 || hour >= 21 {
		return Observation{}, fmt.Errorf("capture time must be between 05:00 and 20:59 UTC")
	}
	if math.IsNaN(input.Value) || math.IsInf(input.Value, 0) {
		return Observation{}, fmt.Errorf("measurement value must be finite")
	}
	if input.Value < -1000 || input.Value > 1000000 {
		return Observation{}, fmt.Errorf("measurement value is outside permitted range")
	}
	unit := strings.TrimSpace(input.Unit)
	if unit == "" {
		return Observation{}, fmt.Errorf("measurement unit is required")
	}
	if !input.Quality.Valid() {
		return Observation{}, fmt.Errorf("quality marker is required")
	}
	tags := NormalizeTags(input.Tags)
	if len(tags) == 0 {
		return Observation{}, fmt.Errorf("at least one observation tag is required")
	}
	return Observation{ID: id, StationID: stationID, CapturedAt: captured, Value: input.Value, Unit: unit, Quality: input.Quality, Tags: tags, Notes: strings.TrimSpace(input.Notes), RecordedAt: now.UTC()}, nil
}

func NormalizeTags(input []string) []string {
	seen := make(map[string]struct{}, len(input))
	tags := make([]string, 0, len(input))
	for _, raw := range input {
		value := strings.ToLower(strings.TrimSpace(raw))
		if value == "" || len([]rune(value)) > 48 {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		tags = append(tags, value)
	}
	sort.Strings(tags)
	return tags
}

func (o Observation) Day() string {
	return o.CapturedAt.UTC().Format("2006-01-02")
}

func (o Observation) CountsTowardAverage() bool {
	return o.Quality != QualityRejected
}
