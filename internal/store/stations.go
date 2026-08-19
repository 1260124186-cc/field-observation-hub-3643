package store

import (
	"fmt"
	"sort"

	"example.com/field-observation-hub/internal/analysis"
	"example.com/field-observation-hub/internal/domain"
)

func (m *Memory) SaveStation(station domain.Station) error {
	return m.WithWrite(func(current *Memory) error {
		if _, exists := current.campaigns[station.CampaignID]; !exists {
			return fmt.Errorf("campaign %s was not found", station.CampaignID)
		}
		if _, exists := current.stations[station.ID]; exists {
			return fmt.Errorf("station %s already exists", station.ID)
		}
		current.stations[station.ID] = station
		return nil
	})
}

func (m *Memory) Station(id string) (domain.Station, error) {
	if err := domain.ValidateID("station", id); err != nil {
		return domain.Station{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	station, exists := m.stations[id]
	if !exists {
		return domain.Station{}, fmt.Errorf("station %s was not found", id)
	}
	return station, nil
}

func (m *Memory) StationsForCampaign(campaignID string) []domain.Station {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := make([]domain.Station, 0)
	for _, station := range m.stations {
		if station.CampaignID == campaignID {
			items = append(items, station)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items
}

func (m *Memory) HasStationPlacement(candidate domain.Station) bool {
	return analysis.HasMatchingPlacement(m.StationsForCampaign(candidate.CampaignID), candidate)
}

func (m *Memory) SetStationEnabled(id string, enabled bool) error {
	return m.WithWrite(func(current *Memory) error {
		station, exists := current.stations[id]
		if !exists {
			return fmt.Errorf("station %s was not found", id)
		}
		station.Enabled = enabled
		current.stations[id] = station
		return nil
	})
}
