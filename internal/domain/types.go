package domain

import "time"

type Campaign struct {
	ID        string    `json:"id"`
	Theme     string    `json:"theme"`
	Lead      string    `json:"lead"`
	StartsOn  time.Time `json:"starts_on"`
	EndsOn    time.Time `json:"ends_on"`
	CreatedAt time.Time `json:"created_at"`
}

type Station struct {
	ID           string    `json:"id"`
	CampaignID   string    `json:"campaign_id"`
	Name         string    `json:"name"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	Sensor       string    `json:"sensor"`
	Enabled      bool      `json:"enabled"`
	RegisteredAt time.Time `json:"registered_at"`
}

type Observation struct {
	ID         string    `json:"id"`
	StationID  string    `json:"station_id"`
	CapturedAt time.Time `json:"captured_at"`
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	Quality    Quality   `json:"quality"`
	Tags       []string  `json:"tags"`
	Notes      string    `json:"notes"`
	RecordedAt time.Time `json:"recorded_at"`
}

type DailyDigest struct {
	StationID string         `json:"station_id"`
	Day       string         `json:"day"`
	Total     int            `json:"total"`
	Accepted  int            `json:"accepted"`
	Review    int            `json:"review"`
	Rejected  int            `json:"rejected"`
	Average   float64        `json:"average"`
	Minimum   float64        `json:"minimum"`
	Maximum   float64        `json:"maximum"`
	TagCounts map[string]int `json:"tag_counts"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type CampaignOverview struct {
	Campaign         Campaign       `json:"campaign"`
	StationCount     int            `json:"station_count"`
	ObservationCount int            `json:"observation_count"`
	QualityCounts    map[string]int `json:"quality_counts"`
	Stations         []Station      `json:"stations"`
}

type CreateCampaignInput struct {
	Theme    string    `json:"theme"`
	Lead     string    `json:"lead"`
	StartsOn time.Time `json:"starts_on"`
	EndsOn   time.Time `json:"ends_on"`
}

type RegisterStationInput struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Sensor    string  `json:"sensor"`
}

type SubmitObservationInput struct {
	CapturedAt time.Time `json:"captured_at"`
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	Quality    Quality   `json:"quality"`
	Tags       []string  `json:"tags"`
	Notes      string    `json:"notes"`
}
