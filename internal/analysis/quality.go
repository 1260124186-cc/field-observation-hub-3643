package analysis

import "example.com/field-observation-hub/internal/domain"

type QualitySummary struct {
	Accepted int
	Review   int
	Rejected int
}

func SummarizeQuality(items []domain.Observation) QualitySummary {
	summary := QualitySummary{}
	for _, item := range items {
		switch item.Quality {
		case domain.QualityAccepted:
			summary.Accepted++
		case domain.QualityReview:
			summary.Review++
		case domain.QualityRejected:
			summary.Rejected++
		}
	}
	return summary
}

func (s QualitySummary) Total() int { return s.Accepted + s.Review + s.Rejected }

func (s QualitySummary) Attention() int { return s.Review + s.Rejected }

func (s QualitySummary) AcceptanceRate() float64 {
	if s.Total() == 0 {
		return 0
	}
	return float64(s.Accepted) / float64(s.Total())
}

func (s QualitySummary) AsMap() map[string]int {
	return map[string]int{"accepted": s.Accepted, "review": s.Review, "rejected": s.Rejected}
}

func QualityMessage(quality domain.Quality) string {
	switch quality {
	case domain.QualityAccepted:
		return "measurement is ready for analysis"
	case domain.QualityReview:
		return "measurement requires reviewer attention"
	case domain.QualityRejected:
		return "measurement is retained but excluded from averages"
	default:
		return "measurement has an unknown quality state"
	}
}

func IsActionable(quality domain.Quality) bool {
	return quality == domain.QualityReview || quality == domain.QualityRejected
}
