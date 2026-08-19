package digest

import (
	"time"

	"example.com/field-observation-hub/internal/domain"
)

func Build(stationID, day string, observations []domain.Observation, now time.Time) domain.DailyDigest {
	digest := domain.NewDailyDigest(stationID, day, now)
	values := make([]float64, 0, len(observations))
	for _, observation := range observations {
		if observation.StationID != stationID || observation.Day() != day {
			continue
		}
		digest.Total++
		IncrementQuality(&digest, observation.Quality)
		IncrementTags(&digest, observation.Tags)
		if observation.CountsTowardAverage() {
			values = append(values, observation.Value)
		}
	}
	digest.Average, digest.Minimum, digest.Maximum = Measurements(values)
	digest.UpdatedAt = now.UTC()
	return digest
}
