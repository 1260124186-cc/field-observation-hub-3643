package digest

import "example.com/field-observation-hub/internal/domain"

func IncrementTags(digest *domain.DailyDigest, tags []string) {
	if digest.TagCounts == nil {
		digest.TagCounts = make(map[string]int)
	}
	for _, tag := range tags {
		digest.TagCounts[tag]++
	}
}
