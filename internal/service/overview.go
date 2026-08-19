package service

import (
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
	return domain.CampaignOverview{
		Campaign:         campaign,
		StationCount:     len(stations),
		ObservationCount: len(observations),
		QualityCounts:    digest.QualityMap(observations),
		Stations:         stations,
	}, nil
}

// AttentionCount 返回待复查与被拒绝观测数量，即需要审核员关注的记录数
func (s *Service) AttentionCount(campaignID string) (int, error) {
	overview, err := s.Overview(campaignID)
	if err != nil {
		return 0, err
	}
	return digest.AttentionCount(overview.QualityCounts), nil
}
