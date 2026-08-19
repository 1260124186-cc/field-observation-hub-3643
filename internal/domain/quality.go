package domain

import "fmt"

type Quality string

const (
	QualityAccepted Quality = "accepted"
	QualityReview   Quality = "review"
	QualityRejected Quality = "rejected"
)

func (q Quality) Valid() bool {
	switch q {
	case QualityAccepted, QualityReview, QualityRejected:
		return true
	default:
		return false
	}
}

func (q Quality) String() string {
	return string(q)
}

func ParseQuality(raw string) (Quality, error) {
	quality := Quality(raw)
	if !quality.Valid() {
		return "", fmt.Errorf("unsupported quality %q", raw)
	}
	return quality, nil
}

func QualityCounts() map[string]int {
	return map[string]int{
		QualityAccepted.String(): 0,
		QualityReview.String():   0,
		QualityRejected.String(): 0,
	}
}
