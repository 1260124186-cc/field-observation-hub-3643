package domain

import (
	"fmt"
	"time"
)

func ParseDay(raw string) (time.Time, error) {
	day, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("day must use YYYY-MM-DD: %w", err)
	}
	return day.UTC(), nil
}

func DayKey(value time.Time) string {
	return value.UTC().Format("2006-01-02")
}
