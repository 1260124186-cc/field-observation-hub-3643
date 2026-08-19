package digest

import "example.com/field-observation-hub/internal/domain"

func IncrementQuality(digest *domain.DailyDigest, quality domain.Quality) {
	switch quality {
	case domain.QualityAccepted:
		digest.Accepted++
	case domain.QualityReview:
		digest.Review++
	case domain.QualityRejected:
		digest.Rejected++
	}
}

func QualityMap(observations []domain.Observation) map[string]int {
	counts := domain.QualityCounts()
	for _, observation := range observations {
		counts[observation.Quality.String()]++
	}
	return counts
}

func ForStationIDs(observations []domain.Observation, stationIDs map[string]struct{}) []domain.Observation {
	filtered := make([]domain.Observation, 0, len(observations))
	for _, observation := range observations {
		if _, found := stationIDs[observation.StationID]; found {
			filtered = append(filtered, observation)
		}
	}
	return filtered
}

func AttentionCount(counts map[string]int) int {
	return counts[domain.QualityReview.String()] + counts[domain.QualityRejected.String()]
}
