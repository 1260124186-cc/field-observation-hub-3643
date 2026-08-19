package analysis

import (
	"fmt"
	"strings"
)

type UnitRule struct {
	Name    string
	Minimum float64
	Maximum float64
}

func KnownUnit(name string) (UnitRule, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "celsius":
		return UnitRule{Name: "celsius", Minimum: -80, Maximum: 80}, true
	case "ph":
		return UnitRule{Name: "ph", Minimum: 0, Maximum: 14}, true
	case "meters":
		return UnitRule{Name: "meters", Minimum: 0, Maximum: 12000}, true
	case "microsiemens":
		return UnitRule{Name: "microsiemens", Minimum: 0, Maximum: 200000}, true
	default:
		return UnitRule{}, false
	}
}

func ValidReading(unit string, value float64) error {
	rule, known := KnownUnit(unit)
	if !known {
		return fmt.Errorf("measurement unit %q is not supported", CanonicalUnit(unit))
	}
	if value < rule.Minimum || value > rule.Maximum {
		return fmt.Errorf("%s reading must be within %.2f and %.2f", rule.Name, rule.Minimum, rule.Maximum)
	}
	return nil
}

func CanonicalUnit(unit string) string { return strings.ToLower(strings.TrimSpace(unit)) }

func DisplayUnit(unit string) string {
	switch CanonicalUnit(unit) {
	case "celsius":
		return "degrees Celsius"
	case "ph":
		return "pH"
	case "meters":
		return "meters"
	case "microsiemens":
		return "microsiemens"
	default:
		return strings.TrimSpace(unit)
	}
}

func Compatible(left, right string) bool { return CanonicalUnit(left) == CanonicalUnit(right) }

func IsKnownUnit(unit string) bool {
	_, known := KnownUnit(unit)
	return known
}

func UnitNames() []string { return []string{"celsius", "ph", "meters", "microsiemens"} }
