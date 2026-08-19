package service

import (
	"fmt"
	"strings"

	"example.com/field-observation-hub/internal/analysis"
	"example.com/field-observation-hub/internal/digest"
	"example.com/field-observation-hub/internal/domain"
)

// samplingIntervalConflict 校验新观测是否满足站点传感器的最小采样间隔，不满足则返回冲突错误。
func samplingIntervalConflict(station domain.Station, observation domain.Observation, previous []domain.Observation) error {
	protocol, ok := analysis.ProtocolForSensor(station.Sensor)
	if !ok || protocol.MinimumInterval <= 0 {
		return nil
	}
	if len(previous) == 0 {
		return nil
	}
	last := previous[len(previous)-1]
	if analysis.MeetsInterval(last.CapturedAt, observation.CapturedAt, protocol) {
		return nil
	}
	return Conflict(fmt.Sprintf("observations must be at least %s apart", protocol.MinimumInterval))
}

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
	if err := samplingIntervalConflict(station, observation, s.store.ObservationsForStation(stationID)); err != nil {
		return domain.Observation{}, domain.DailyDigest{}, err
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
