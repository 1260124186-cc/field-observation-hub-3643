package analysis

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/field-observation-hub/internal/domain"
)

type SamplingProtocol struct {
	Sensor          string
	MinimumInterval time.Duration
	RequiredTags    []string
	AllowedUnits    []string
}

func DefaultProtocols() []SamplingProtocol {
	return []SamplingProtocol{
		{Sensor: "water probe", MinimumInterval: 30 * time.Minute, RequiredTags: []string{"weather"}, AllowedUnits: []string{"celsius", "ph", "microsiemens"}},
		{Sensor: "thermistor", MinimumInterval: 15 * time.Minute, RequiredTags: []string{"exposure"}, AllowedUnits: []string{"celsius"}},
		{Sensor: "depth gauge", MinimumInterval: time.Hour, RequiredTags: []string{"tide"}, AllowedUnits: []string{"meters"}},
	}
}

func ProtocolForSensor(sensor string) (SamplingProtocol, bool) {
	wanted := strings.ToLower(strings.TrimSpace(sensor))
	for _, protocol := range DefaultProtocols() {
		if protocol.Sensor == wanted {
			return protocol, true
		}
	}
	return SamplingProtocol{}, false
}

func SupportsUnit(protocol SamplingProtocol, unit string) bool {
	wanted := CanonicalUnit(unit)
	for _, allowed := range protocol.AllowedUnits {
		if CanonicalUnit(allowed) == wanted {
			return true
		}
	}
	return false
}

func MissingRequiredTags(protocol SamplingProtocol, tags []string) []string {
	present := make(map[string]struct{})
	for _, tag := range tags {
		present[strings.ToLower(strings.TrimSpace(tag))] = struct{}{}
	}
	missing := make([]string, 0)
	for _, required := range protocol.RequiredTags {
		if _, found := present[required]; !found {
			missing = append(missing, required)
		}
	}
	sort.Strings(missing)
	return missing
}

func MeetsInterval(previous, current time.Time, protocol SamplingProtocol) bool {
	if previous.IsZero() || protocol.MinimumInterval <= 0 {
		return true
	}
	return current.Sub(previous) >= protocol.MinimumInterval
}

func PreviousCapture(items []domain.Observation, before time.Time) (domain.Observation, bool) {
	var latest domain.Observation
	for _, item := range items {
		if !item.CapturedAt.Before(before) {
			continue
		}
		if latest.CapturedAt.IsZero() || item.CapturedAt.After(latest.CapturedAt) {
			latest = item
		}
	}
	return latest, !latest.CapturedAt.IsZero()
}

func IntervalError(previous, current time.Time, protocol SamplingProtocol) error {
	if MeetsInterval(previous, current, protocol) {
		return nil
	}
	return fmt.Errorf("%s readings must be at least %s apart", protocol.Sensor, protocol.MinimumInterval)
}

func ProtocolDescription(protocol SamplingProtocol) string {
	return protocol.Sensor + " accepts " + strings.Join(protocol.AllowedUnits, ", ")
}

func ProtocolSensors() []string {
	protocols := DefaultProtocols()
	sensors := make([]string, 0, len(protocols))
	for _, protocol := range protocols {
		sensors = append(sensors, protocol.Sensor)
	}
	sort.Strings(sensors)
	return sensors
}
