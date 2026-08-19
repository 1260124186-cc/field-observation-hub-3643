package analysis

import (
	"math"
	"sort"

	"example.com/field-observation-hub/internal/domain"
)

type StationProfile struct {
	ID          string
	Name        string
	Sensor      string
	Enabled     bool
	Coordinates string
}

func Profile(station domain.Station) StationProfile {
	return StationProfile{ID: station.ID, Name: station.Name, Sensor: station.Sensor, Enabled: station.Enabled, Coordinates: station.Coordinates()}
}

func EnabledStations(items []domain.Station) []domain.Station {
	result := make([]domain.Station, 0)
	for _, station := range items {
		if station.Enabled {
			result = append(result, station)
		}
	}
	return result
}

func DisabledStations(items []domain.Station) []domain.Station {
	result := make([]domain.Station, 0)
	for _, station := range items {
		if !station.Enabled {
			result = append(result, station)
		}
	}
	return result
}

func DistanceKm(left, right domain.Station) float64 {
	const radius = 6371.0
	lat1 := left.Latitude * math.Pi / 180
	lat2 := right.Latitude * math.Pi / 180
	deltaLat := (right.Latitude - left.Latitude) * math.Pi / 180
	deltaLon := (right.Longitude - left.Longitude) * math.Pi / 180
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	return radius * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func SortStationsByName(items []domain.Station) []domain.Station {
	copyItems := append([]domain.Station(nil), items...)
	sort.Slice(copyItems, func(i, j int) bool { return copyItems[i].Name < copyItems[j].Name })
	return copyItems
}

func SensorCounts(items []domain.Station) map[string]int {
	counts := make(map[string]int)
	for _, station := range items {
		counts[station.Sensor]++
	}
	return counts
}

func HasMatchingPlacement(items []domain.Station, candidate domain.Station) bool {
	for _, station := range items {
		if station.SamePlacement(candidate) {
			return true
		}
	}
	return false
}

func PlacementMessage(candidate domain.Station) string {
	return "a " + candidate.Sensor + " station is already registered at " + candidate.Coordinates()
}
