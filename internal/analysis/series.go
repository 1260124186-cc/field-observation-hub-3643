package analysis

import (
	"math"
	"sort"
	"time"

	"example.com/field-observation-hub/internal/domain"
)

type SeriesPoint struct {
	At    time.Time
	Value float64
}

func AcceptedSeries(items []domain.Observation) []SeriesPoint {
	points := make([]SeriesPoint, 0, len(items))
	for _, item := range items {
		if item.CountsTowardFieldAnalysis() {
			points = append(points, SeriesPoint{At: item.CapturedAt.UTC(), Value: item.Value})
		}
	}
	sort.Slice(points, func(i, j int) bool { return points[i].At.Before(points[j].At) })
	return points
}

func Values(points []SeriesPoint) []float64 {
	values := make([]float64, len(points))
	for index, point := range points {
		values[index] = point.Value
	}
	return values
}

func Mean(points []SeriesPoint) float64 {
	if len(points) == 0 {
		return 0
	}
	var total float64
	for _, point := range points {
		total += point.Value
	}
	return total / float64(len(points))
}

func Median(points []SeriesPoint) float64 {
	values := Values(points)
	if len(values) == 0 {
		return 0
	}
	sort.Float64s(values)
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}
	return (values[middle-1] + values[middle]) / 2
}

func StandardDeviation(points []SeriesPoint) float64 {
	if len(points) < 2 {
		return 0
	}
	average := Mean(points)
	var squared float64
	for _, point := range points {
		delta := point.Value - average
		squared += delta * delta
	}
	return math.Sqrt(squared / float64(len(points)))
}

func Range(points []SeriesPoint) (float64, float64) {
	if len(points) == 0 {
		return 0, 0
	}
	minimum, maximum := points[0].Value, points[0].Value
	for _, point := range points[1:] {
		if point.Value < minimum {
			minimum = point.Value
		}
		if point.Value > maximum {
			maximum = point.Value
		}
	}
	return minimum, maximum
}

func HasGap(points []SeriesPoint, limit time.Duration) bool {
	if len(points) < 2 {
		return false
	}
	for index := 1; index < len(points); index++ {
		if points[index].At.Sub(points[index-1].At) > limit {
			return true
		}
	}
	return false
}

func Latest(points []SeriesPoint) (SeriesPoint, bool) {
	if len(points) == 0 {
		return SeriesPoint{}, false
	}
	return points[len(points)-1], true
}
