package store

import (
	"sync"

	"example.com/field-observation-hub/internal/domain"
)

type Memory struct {
	mu           sync.RWMutex
	sequence     uint64
	campaigns    map[string]domain.Campaign
	stations     map[string]domain.Station
	observations map[string][]domain.Observation
	digests      map[string]domain.DailyDigest
}

func NewMemory() *Memory {
	return &Memory{campaigns: make(map[string]domain.Campaign), stations: make(map[string]domain.Station), observations: make(map[string][]domain.Observation), digests: make(map[string]domain.DailyDigest)}
}

func (m *Memory) NextID(prefix string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sequence++
	return domain.NewID(prefix, m.sequence)
}

func (m *Memory) WithWrite(fn func(*Memory) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fn(m)
}

func digestKey(stationID, day string) string {
	return stationID + "@" + day
}
