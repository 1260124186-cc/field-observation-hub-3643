package store

import (
	"fmt"
	"sort"
	"time"

	"example.com/field-observation-hub/internal/domain"
)

func (m *Memory) SaveObservation(observation domain.Observation) error {
	return m.WithWrite(func(current *Memory) error {
		if _, exists := current.stations[observation.StationID]; !exists {
			return fmt.Errorf("station %s was not found", observation.StationID)
		}
		current.observations[observation.StationID] = append(current.observations[observation.StationID], observation)
		return nil
	})
}

func (m *Memory) ObservationsForStation(stationID string) []domain.Observation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := append([]domain.Observation(nil), m.observations[stationID]...)
	sort.Slice(items, func(i, j int) bool { return items[i].CapturedAt.Before(items[j].CapturedAt) })
	return items
}

func (m *Memory) ObservationsBefore(stationID string, capturedAt time.Time) []domain.Observation {
	items := m.ObservationsForStation(stationID)
	filtered := make([]domain.Observation, 0, len(items))
	for _, item := range items {
		if item.CapturedBefore(capturedAt) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (m *Memory) ObservationsForCampaign(campaignID string) []domain.Observation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := make([]domain.Observation, 0)
	for stationID, station := range m.stations {
		if station.CampaignID != campaignID {
			continue
		}
		items = append(items, m.observations[stationID]...)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].RecordedAt.Before(items[j].RecordedAt) })
	return items
}
