package digest

import "math"

func Measurements(values []float64) (average, minimum, maximum float64) {
	if len(values) == 0 {
		return 0, 0, 0
	}
	minimum = math.MaxFloat64
	maximum = -math.MaxFloat64
	var total float64
	for _, value := range values {
		total += value
		if value < minimum {
			minimum = value
		}
		if value > maximum {
			maximum = value
		}
	}
	return total / float64(len(values)), minimum, maximum
}
