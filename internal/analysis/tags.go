package analysis

import (
	"sort"
	"strings"

	"example.com/field-observation-hub/internal/domain"
)

type TagFrequency struct {
	Tag   string
	Count int
}

func TagFrequencies(items []domain.Observation) []TagFrequency {
	counts := make(map[string]int)
	for _, item := range items {
		for _, tag := range item.Tags {
			counts[tag]++
		}
	}
	result := make([]TagFrequency, 0, len(counts))
	for tag, count := range counts {
		result = append(result, TagFrequency{Tag: tag, Count: count})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Count == result[j].Count {
			return result[i].Tag < result[j].Tag
		}
		return result[i].Count > result[j].Count
	})
	return result
}

func ContainsTag(item domain.Observation, wanted string) bool {
	needle := strings.ToLower(strings.TrimSpace(wanted))
	for _, tag := range item.Tags {
		if tag == needle {
			return true
		}
	}
	return false
}

func FilterByTag(items []domain.Observation, wanted string) []domain.Observation {
	filtered := make([]domain.Observation, 0)
	for _, item := range items {
		if ContainsTag(item, wanted) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func CommonTags(items []domain.Observation, threshold int) []string {
	frequencies := TagFrequencies(items)
	tags := make([]string, 0)
	for _, frequency := range frequencies {
		if frequency.Count >= threshold {
			tags = append(tags, frequency.Tag)
		}
	}
	return tags
}

func TagCoverage(items []domain.Observation, tag string) float64 {
	if len(items) == 0 {
		return 0
	}
	return float64(len(FilterByTag(items, tag))) / float64(len(items))
}

func MergeTags(groups ...[]string) []string {
	seen := make(map[string]struct{})
	for _, group := range groups {
		for _, tag := range group {
			key := strings.ToLower(strings.TrimSpace(tag))
			if key != "" {
				seen[key] = struct{}{}
			}
		}
	}
	merged := make([]string, 0, len(seen))
	for tag := range seen {
		merged = append(merged, tag)
	}
	sort.Strings(merged)
	return merged
}
