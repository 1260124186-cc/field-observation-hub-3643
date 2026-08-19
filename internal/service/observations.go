package service

import (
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
	if protocol, known := analysis.ProtocolForSensor(station.Sensor); known {
		previous, found := analysis.PreviousCapture(s.store.ObservationsBefore(stationID, input.CapturedAt), input.CapturedAt)
		if found {
			if err := analysis.IntervalError(previous.CapturedAt, input.CapturedAt, protocol); err != nil {
				return domain.Observation{}, domain.DailyDigest{}, Invalid(err.Error())
			}
		}
	}
	observation, err := domain.NewObservation(s.store.NextID("observation"), stationID, input, campaign, s.Now())
	if err != nil {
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
