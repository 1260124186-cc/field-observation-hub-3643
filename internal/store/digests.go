package store

import "example.com/field-observation-hub/internal/domain"

func (m *Memory) SaveDigest(digest domain.DailyDigest) error {
	return m.WithWrite(func(current *Memory) error {
		current.digests[digestKey(digest.StationID, digest.Day)] = digest.Clone()
		return nil
	})
}

func (m *Memory) Digest(stationID, day string) (domain.DailyDigest, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	digest, exists := m.digests[digestKey(stationID, day)]
	if !exists {
		return domain.DailyDigest{}, false
	}
	return digest.Clone(), true
}
