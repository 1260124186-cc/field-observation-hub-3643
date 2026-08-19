package service

import (
	"example.com/field-observation-hub/internal/analysis"
	"example.com/field-observation-hub/internal/digest"
	"example.com/field-observation-hub/internal/domain"
)

func (s *Service) Overview(campaignID string) (domain.CampaignOverview, error) {
	campaign, err := s.Campaign(campaignID)
	if err != nil {
		return domain.CampaignOverview{}, err
	}
	stations := s.store.StationsForCampaign(campaignID)
	observations := s.store.ObservationsForCampaign(campaignID)
	enabledStations := analysis.EnabledStations(stations)
	observations = digest.ForStationIDs(observations, analysis.StationIDSet(enabledStations))
	return domain.CampaignOverview{
		Campaign:         campaign,
		StationCount:     len(enabledStations),
		ObservationCount: len(observations),
		QualityCounts:    digest.QualityMap(observations),
		Stations:         enabledStations,
	}, nil
}

func (s *Service) AttentionCount(campaignID string) (int, error) {
	overview, err := s.Overview(campaignID)
	if err != nil {
		return 0, err
	}
	return digest.AttentionCount(overview.QualityCounts), nil
}
