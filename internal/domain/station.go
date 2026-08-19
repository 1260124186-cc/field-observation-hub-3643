package domain

import (
	"fmt"
	"math"
	"strings"
	"time"
)

func NewStation(id, campaignID string, input RegisterStationInput, now time.Time) (Station, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(campaignID) == "" {
		return Station{}, fmt.Errorf("station and campaign ids are required")
	}
	name := strings.TrimSpace(input.Name)
	if len([]rune(name)) < 2 {
		return Station{}, fmt.Errorf("station name must contain at least two characters")
	}
	if math.IsNaN(input.Latitude) || input.Latitude < -90 || input.Latitude > 90 {
		return Station{}, fmt.Errorf("latitude must be between -90 and 90")
	}
	if math.IsNaN(input.Longitude) || input.Longitude < -180 || input.Longitude > 180 {
		return Station{}, fmt.Errorf("longitude must be between -180 and 180")
	}
	sensor := strings.TrimSpace(input.Sensor)
	if sensor == "" {
		return Station{}, fmt.Errorf("sensor description is required")
	}
	return Station{ID: id, CampaignID: campaignID, Name: name, Latitude: input.Latitude, Longitude: input.Longitude, Sensor: sensor, Enabled: true, RegisteredAt: now.UTC()}, nil
}

func (s Station) CanAcceptObservations() error {
	if !s.Enabled {
		return fmt.Errorf("station %s is disabled", s.ID)
	}
	return nil
}

func (s Station) Coordinates() string {
	return fmt.Sprintf("%.5f,%.5f", s.Latitude, s.Longitude)
}

func (s Station) SamePlacement(other Station) bool {
	return s.CampaignID == other.CampaignID && s.Sensor == other.Sensor && math.Abs(s.Latitude-other.Latitude) < 0.00001 && math.Abs(s.Longitude-other.Longitude) < 0.00001
}

func (s Station) PlacementKey() string {
	return s.CampaignID + "@" + s.Sensor + "@" + s.Coordinates()
}
