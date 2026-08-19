package service

import (
	"strings"

	"example.com/field-observation-hub/internal/domain"
)

func (s *Service) CreateCampaign(input domain.CreateCampaignInput) (domain.Campaign, error) {
	if strings.TrimSpace(input.Theme) == "" {
		return domain.Campaign{}, Invalid("campaign theme is required")
	}
	campaign, err := domain.NewCampaign(s.store.NextID("campaign"), input, s.Now())
	if err != nil {
		return domain.Campaign{}, Invalid(err.Error())
	}
	if err := s.store.SaveCampaign(campaign); err != nil {
		return domain.Campaign{}, Conflict(err.Error())
	}
	return campaign, nil
}

func (s *Service) Campaign(id string) (domain.Campaign, error) {
	campaign, err := s.store.Campaign(id)
	if err != nil {
		return domain.Campaign{}, Missing("campaign", id)
	}
	return campaign, nil
}

func (s *Service) ListCampaigns() []domain.Campaign {
	return s.store.Campaigns()
}
