package analysis

import (
	"sort"
	"strings"
	"time"

	"example.com/field-observation-hub/internal/domain"
)

type NoteToken struct {
	Token string
	Count int
}

type NoteSummary struct {
	ObservationCount int
	WithNotes        int
	EmptyNotes       int
	CommonTokens     []NoteToken
	LatestCapture    time.Time
}

func SummarizeNotes(items []domain.Observation) NoteSummary {
	summary := NoteSummary{ObservationCount: len(items)}
	counts := make(map[string]int)
	for _, item := range items {
		if item.CapturedAt.After(summary.LatestCapture) {
			summary.LatestCapture = item.CapturedAt
		}
		note := strings.TrimSpace(item.Notes)
		if note == "" {
			summary.EmptyNotes++
			continue
		}
		summary.WithNotes++
		for _, token := range NoteWords(note) {
			counts[token]++
		}
	}
	summary.CommonTokens = RankedTokens(counts)
	return summary
}

func NoteWords(note string) []string {
	fields := strings.FieldsFunc(strings.ToLower(note), func(r rune) bool {
		return r == ' ' || r == ',' || r == '.' || r == ';' || r == ':' || r == '/' || r == '\n' || r == '\t'
	})
	words := make([]string, 0, len(fields))
	for _, field := range fields {
		clean := strings.Trim(field, "()[]{}!?\"")
		if len([]rune(clean)) >= 3 {
			words = append(words, clean)
		}
	}
	return words
}

func RankedTokens(counts map[string]int) []NoteToken {
	tokens := make([]NoteToken, 0, len(counts))
	for token, count := range counts {
		tokens = append(tokens, NoteToken{Token: token, Count: count})
	}
	sort.Slice(tokens, func(i, j int) bool {
		if tokens[i].Count == tokens[j].Count {
			return tokens[i].Token < tokens[j].Token
		}
		return tokens[i].Count > tokens[j].Count
	})
	if len(tokens) > 12 {
		return tokens[:12]
	}
	return tokens
}

func NoteCompleteness(summary NoteSummary) float64 {
	if summary.ObservationCount == 0 {
		return 0
	}
	return float64(summary.WithNotes) / float64(summary.ObservationCount)
}

func NotesNeedAttention(summary NoteSummary, minimum float64) bool {
	return NoteCompleteness(summary) < minimum
}

func HasToken(summary NoteSummary, wanted string) bool {
	needle := strings.ToLower(strings.TrimSpace(wanted))
	for _, token := range summary.CommonTokens {
		if token.Token == needle {
			return true
		}
	}
	return false
}

func RecentNotes(items []domain.Observation, since time.Time) []domain.Observation {
	result := make([]domain.Observation, 0)
	for _, item := range items {
		if !item.CapturedAt.Before(since) && strings.TrimSpace(item.Notes) != "" {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CapturedAt.After(result[j].CapturedAt) })
	return result
}

func NoteLengthDistribution(items []domain.Observation) map[string]int {
	distribution := map[string]int{"empty": 0, "short": 0, "medium": 0, "long": 0}
	for _, item := range items {
		length := len([]rune(strings.TrimSpace(item.Notes)))
		switch {
		case length == 0:
			distribution["empty"]++
		case length <= 40:
			distribution["short"]++
		case length <= 120:
			distribution["medium"]++
		default:
			distribution["long"]++
		}
	}
	return distribution
}

func SuggestedNotePrompt(item domain.Observation) string {
	return "Describe the surrounding condition for " + item.ID + " near " + item.CapturedAt.UTC().Format(time.RFC3339)
}

func NoteDays(items []domain.Observation) []string {
	values := make([]time.Time, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item.Notes) != "" {
			values = append(values, item.CapturedAt)
		}
	}
	return UniqueDays(values)
}

func NoteVocabulary(items []domain.Observation) map[string][]string {
	byDay := make(map[string]map[string]struct{})
	for _, item := range items {
		if strings.TrimSpace(item.Notes) == "" {
			continue
		}
		day := NewDayWindow(item.CapturedAt).Day
		if byDay[day] == nil {
			byDay[day] = make(map[string]struct{})
		}
		for _, token := range NoteWords(item.Notes) {
			byDay[day][token] = struct{}{}
		}
	}
	result := make(map[string][]string, len(byDay))
	for day, tokens := range byDay {
		words := make([]string, 0, len(tokens))
		for token := range tokens {
			words = append(words, token)
		}
		sort.Strings(words)
		result[day] = words
	}
	return result
}

func VocabularySize(items []domain.Observation) int {
	seen := make(map[string]struct{})
	for _, item := range items {
		for _, token := range NoteWords(item.Notes) {
			seen[token] = struct{}{}
		}
	}
	return len(seen)
}

func HasNotes(items []domain.Observation) bool {
	return SummarizeNotes(items).WithNotes > 0
}
