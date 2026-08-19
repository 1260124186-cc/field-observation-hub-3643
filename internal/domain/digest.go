package domain

import "time"

func NewDailyDigest(stationID, day string, now time.Time) DailyDigest {
	return DailyDigest{StationID: stationID, Day: day, TagCounts: make(map[string]int), UpdatedAt: now.UTC()}
}

func (d DailyDigest) Clone() DailyDigest {
	copyCounts := make(map[string]int, len(d.TagCounts))
	for tag, count := range d.TagCounts {
		copyCounts[tag] = count
	}
	d.TagCounts = copyCounts
	return d
}
