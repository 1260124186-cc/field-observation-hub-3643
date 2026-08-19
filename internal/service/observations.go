package service

import (
	"fmt"
	"strings"

	"example.com/field-observation-hub/internal/analysis"
	"example.com/field-observation-hub/internal/digest"
	"example.com/field-observation-hub/internal/domain"
)

func (s *Service) SubmitObservation(stationID string, input domain.SubmitObservationInput) (domain.Observation, domain.DailyDigest, error) {
	if strings.TrimSpace(stationID) == "" {
		return domain.Observation{}, domain.DailyDigest{}, Invalid("station id is required")
	}
	if err := analysis.ValidReading(input.Unit, input.Value); err != nil {
		return domain.Observation{}, domain.DailyDigest{}, Invalid(err.Error())
	}
	station, err := s.Station(stationID)
	if err != nil {
		return domain.Observation{}, domain.DailyDigest{}, err
	}
	if err := station.CanAcceptObservations(); err != nil {
		return domain.Observation{}, domain.DailyDigest{}, Conflict(err.Error())
	}
	campaign, err := s.Campaign(station.CampaignID)
	if err != nil {
		return domain.Observation{}, domain.DailyDigest{}, err
	}
	observation, err := domain.NewObservation(s.store.NextID("observation"), stationID, input, campaign, s.Now())
	if err != nil {
		return domain.Observation{}, domain.DailyDigest{}, Invalid(err.Error())
	}
	if err := validateRequiredTags(station.Sensor, observation.Tags); err != nil {
		return domain.Observation{}, domain.DailyDigest{}, Invalid(err.Error())
	}
	if err := s.store.SaveObservation(observation); err != nil {
		return domain.Observation{}, domain.DailyDigest{}, Conflict(err.Error())
	}
	items := s.store.ObservationsForStation(stationID)
	daily := digest.Build(stationID, observation.Day(), items, s.Now())
	if err := s.store.SaveDigest(daily); err != nil {
		return domain.Observation{}, domain.DailyDigest{}, Conflict(err.Error())
	}
	return observation, daily, nil
}

func (s *Service) Digest(stationID, rawDay string) (domain.DailyDigest, error) {
	if _, err := s.Station(stationID); err != nil {
		return domain.DailyDigest{}, err
	}
	day, err := domain.ParseDay(rawDay)
	if err != nil {
		return domain.DailyDigest{}, Invalid(err.Error())
	}
	if digest, exists := s.store.Digest(stationID, domain.DayKey(day)); exists {
		return digest, nil
	}
	return domain.NewDailyDigest(stationID, domain.DayKey(day), s.Now()), nil
}

// validateRequiredTags 按站点传感器对应的采样协议校验必填现场标签。
// 缺少关键现场条件（如 thermistor 的 exposure）的读数不应入库。
func validateRequiredTags(sensor string, tags []string) error {
	protocol, ok := analysis.ProtocolForSensor(sensor)
	if !ok {
		return nil
	}
	missing := analysis.MissingRequiredTags(protocol, tags)
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("require tags: %s", strings.Join(missing, ", "))
}
