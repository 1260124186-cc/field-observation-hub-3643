package analysis

import (
	"fmt"
	"sort"
	"time"
)

type DayWindow struct {
	Day   string
	Start time.Time
	End   time.Time
}

func NewDayWindow(value time.Time) DayWindow {
	utc := value.UTC()
	start := time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
	return DayWindow{Day: start.Format("2006-01-02"), Start: start, End: start.Add(24*time.Hour - time.Nanosecond)}
}

func (w DayWindow) Contains(value time.Time) bool {
	instant := value.UTC()
	return !instant.Before(w.Start) && !instant.After(w.End)
}

func (w DayWindow) Hours() int {
	return int(w.End.Sub(w.Start).Hours()) + 1
}

func DayWindows(start, end time.Time) []DayWindow {
	first := NewDayWindow(start)
	last := NewDayWindow(end)
	if first.Start.After(last.Start) {
		return []DayWindow{}
	}
	items := make([]DayWindow, 0)
	for cursor := first.Start; !cursor.After(last.Start); cursor = cursor.AddDate(0, 0, 1) {
		items = append(items, NewDayWindow(cursor))
	}
	return items
}

func UniqueDays(values []time.Time) []string {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		set[NewDayWindow(value).Day] = struct{}{}
	}
	days := make([]string, 0, len(set))
	for day := range set {
		days = append(days, day)
	}
	sort.Strings(days)
	return days
}

func IsWorkingHour(value time.Time) bool {
	hour := value.UTC().Hour()
	return hour >= 5 && hour <= 20
}

func ValidateCaptureHour(value time.Time) error {
	if IsWorkingHour(value) {
		return nil
	}
	return fmt.Errorf("capture time must fall between 05:00 and 20:59 UTC")
}

func CaptureWindow(value time.Time) DayWindow {
	return NewDayWindow(value)
}

func HourBucket(value time.Time) string {
	return value.UTC().Format("15:00")
}

func ShiftDay(value time.Time, offset int) time.Time {
	return NewDayWindow(value).Start.AddDate(0, 0, offset)
}

func SpanContains(start, end, value time.Time) bool {
	instant := value.UTC()
	return !instant.Before(start.UTC()) && !instant.After(end.UTC())
}
