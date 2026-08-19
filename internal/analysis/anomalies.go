package analysis

import (
	"math"
	"sort"

	"example.com/field-observation-hub/internal/domain"
)

type Anomaly struct {
	ObservationID string
	Value         float64
	Expected      float64
	Distance      float64
	Reason        string
}

func Baseline(items []domain.Observation) float64 {
	points := AcceptedSeries(items)
	if len(points) == 0 {
		return 0
	}
	return Median(points)
}

func Deviations(items []domain.Observation) []float64 {
	center := Baseline(items)
	points := AcceptedSeries(items)
	values := make([]float64, len(points))
	for index, point := range points {
		values[index] = math.Abs(point.Value - center)
	}
	return values
}

func MedianDeviation(items []domain.Observation) float64 {
	values := Deviations(items)
	if len(values) == 0 {
		return 0
	}
	sort.Float64s(values)
	middle := len(values) / 2
	if len(values)%2 == 0 {
		return (values[middle-1] + values[middle]) / 2
	}
	return values[middle]
}

func DetectAnomalies(items []domain.Observation, multiplier float64) []Anomaly {
	if multiplier <= 0 {
		multiplier = 3
	}
	center := Baseline(items)
	deviation := MedianDeviation(items)
	if deviation == 0 {
		deviation = StandardDeviation(AcceptedSeries(items))
	}
	if deviation == 0 {
		return []Anomaly{}
	}
	limit := deviation * multiplier
	result := make([]Anomaly, 0)
	for _, item := range items {
		if !item.CountsTowardFieldAnalysis() {
			continue
		}
		distance := math.Abs(item.Value - center)
		if distance > limit {
			result = append(result, Anomaly{ObservationID: item.ID, Value: item.Value, Expected: center, Distance: distance, Reason: "value differs from the robust campaign baseline"})
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Distance > result[j].Distance })
	return result
}

func HasAnomalies(items []domain.Observation, multiplier float64) bool {
	return len(DetectAnomalies(items, multiplier)) > 0
}

func AnomalyRate(items []domain.Observation, multiplier float64) float64 {
	if len(items) == 0 {
		return 0
	}
	return float64(len(DetectAnomalies(items, multiplier))) / float64(len(items))
}

func AnomalyMessage(anomaly Anomaly) string {
	return anomaly.ObservationID + " differs from expected measurement range"
}

func StableSeries(items []domain.Observation, multiplier float64) bool {
	return !HasAnomalies(items, multiplier) && !IsVolatile(items, MedianDeviation(items)*multiplier)
}
