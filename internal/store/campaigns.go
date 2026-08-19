package store

import (
	"fmt"
	"sort"

	"example.com/field-observation-hub/internal/domain"
)

func (m *Memory) SaveCampaign(campaign domain.Campaign) error {
	return m.WithWrite(func(current *Memory) error {
		if _, exists := current.campaigns[campaign.ID]; exists {
			return fmt.Errorf("campaign %s already exists", campaign.ID)
		}
		current.campaigns[campaign.ID] = campaign
		return nil
	})
}

func (m *Memory) Campaign(id string) (domain.Campaign, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	campaign, exists := m.campaigns[id]
	if !exists {
		return domain.Campaign{}, fmt.Errorf("campaign %s was not found", id)
	}
	return campaign, nil
}

func (m *Memory) Campaigns() []domain.Campaign {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := make([]domain.Campaign, 0, len(m.campaigns))
	for _, campaign := range m.campaigns {
		items = append(items, campaign)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items
}
