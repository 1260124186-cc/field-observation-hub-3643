package analysis

import "example.com/field-observation-hub/internal/domain"

type Trend string

const (
	TrendFlat         Trend = "flat"
	TrendRising       Trend = "rising"
	TrendFalling      Trend = "falling"
	TrendInsufficient Trend = "insufficient"
)

func DetectTrend(items []domain.Observation) Trend {
	points := AcceptedSeries(items)
	if len(points) < 3 {
		return TrendInsufficient
	}
	first := points[0].Value
	last := points[len(points)-1].Value
	delta := last - first
	if delta > 0.001 {
		return TrendRising
	}
	if delta < -0.001 {
		return TrendFalling
	}
	return TrendFlat
}

func TrendDescription(trend Trend) string {
	switch trend {
	case TrendRising:
		return "accepted measurements are increasing"
	case TrendFalling:
		return "accepted measurements are decreasing"
	case TrendFlat:
		return "accepted measurements are stable"
	default:
		return "more accepted measurements are needed"
	}
}

func ConsecutiveIncrease(items []domain.Observation) int {
	points := AcceptedSeries(items)
	streak := 0
	for index := 1; index < len(points); index++ {
		if points[index].Value > points[index-1].Value {
			streak++
		} else {
			streak = 0
		}
	}
	return streak
}

func ChangePercent(items []domain.Observation) float64 {
	points := AcceptedSeries(items)
	if len(points) < 2 || points[0].Value == 0 {
		return 0
	}
	return (points[len(points)-1].Value - points[0].Value) / points[0].Value * 100
}

func IsVolatile(items []domain.Observation, threshold float64) bool {
	return StandardDeviation(AcceptedSeries(items)) > threshold
}
