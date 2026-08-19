package analysis

import (
	"fmt"
	"sort"
	"strings"

	"example.com/field-observation-hub/internal/domain"
)

type ConsistencyIssue struct {
	ObservationID string
	Field         string
	Message       string
}

func ValidateObservation(item domain.Observation) []ConsistencyIssue {
	issues := make([]ConsistencyIssue, 0)
	if _, known := KnownUnit(item.Unit); !known {
		issues = append(issues, ConsistencyIssue{ObservationID: item.ID, Field: "unit", Message: "unit is not in the known field protocol"})
	}
	if len(item.Tags) == 0 {
		issues = append(issues, ConsistencyIssue{ObservationID: item.ID, Field: "tags", Message: "at least one field condition tag is required"})
	}
	if item.Quality == domain.QualityAccepted && strings.TrimSpace(item.Notes) == "" {
		issues = append(issues, ConsistencyIssue{ObservationID: item.ID, Field: "notes", Message: "accepted observations need a short field note"})
	}
	return issues
}

func ValidateObservations(items []domain.Observation) []ConsistencyIssue {
	issues := make([]ConsistencyIssue, 0)
	for _, item := range items {
		issues = append(issues, ValidateObservation(item)...)
	}
	sort.Slice(issues, func(i, j int) bool { return issues[i].ObservationID < issues[j].ObservationID })
	return issues
}

func GroupIssuesByField(issues []ConsistencyIssue) map[string]int {
	counts := make(map[string]int)
	for _, issue := range issues {
		counts[issue.Field]++
	}
	return counts
}

func IssueSummary(issues []ConsistencyIssue) string {
	if len(issues) == 0 {
		return "all observations follow the current field protocol"
	}
	return fmt.Sprintf("%d observation consistency issues require review", len(issues))
}

func HasIssueFor(items []ConsistencyIssue, observationID string) bool {
	for _, issue := range items {
		if issue.ObservationID == observationID {
			return true
		}
	}
	return false
}

func FilterIssues(items []ConsistencyIssue, field string) []ConsistencyIssue {
	result := make([]ConsistencyIssue, 0)
	for _, issue := range items {
		if issue.Field == field {
			result = append(result, issue)
		}
	}
	return result
}

func IssueFields(items []ConsistencyIssue) []string {
	set := make(map[string]struct{})
	for _, issue := range items {
		set[issue.Field] = struct{}{}
	}
	fields := make([]string, 0, len(set))
	for field := range set {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return fields
}
