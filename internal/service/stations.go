package service

import (
	"strings"

	"example.com/field-observation-hub/internal/analysis"
	"example.com/field-observation-hub/internal/domain"
)

func (s *Service) RegisterStation(campaignID string, input domain.RegisterStationInput) (domain.Station, error) {
	if strings.TrimSpace(campaignID) == "" {
		return domain.Station{}, Invalid("campaign id is required")
	}
	if _, err := s.Campaign(campaignID); err != nil {
		return domain.Station{}, err
	}
	station, err := domain.NewStation(s.store.NextID("station"), campaignID, input, s.Now())
	if err != nil {
		return domain.Station{}, Invalid(err.Error())
	}
	if s.store.HasStationPlacement(station) {
		return domain.Station{}, Conflict(analysis.PlacementMessage(station))
	}
	if err := s.store.SaveStation(station); err != nil {
		return domain.Station{}, Conflict(err.Error())
	}
	return station, nil
}

func (s *Service) Station(id string) (domain.Station, error) {
	station, err := s.store.Station(id)
	if err != nil {
		return domain.Station{}, Missing("station", id)
	}
	return station, nil
}

func (s *Service) SetStationEnabled(id string, enabled bool) error {
	if _, err := s.Station(id); err != nil {
		return err
	}
	if err := s.store.SetStationEnabled(id, enabled); err != nil {
		return Missing("station", id)
	}
	return nil
}
